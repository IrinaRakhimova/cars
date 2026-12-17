package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

const (
	defaultChatModel   = "claude-opus-5-5"
	maxChatTurns       = 20   // messages the browser may send per request
	maxChatRunes       = 2000 // characters per message
	maxChatSteps       = 8    // model calls per answer, tool rounds included
	maxConcurrentChats = 4
	chatTimeout        = 90 * time.Second
)

const chatSystemPrompt = `You are the virtual concierge of Hakamada & Nicacio Car Rentals.
Answer visitors' questions about the cars in our fleet: specifications, manufacturers,
categories, comparisons, recommendations and rental price estimates.

Use the tools to look things up and base every fact on what they return. If the
catalogue does not contain the answer, say so rather than guessing, and do not use
general knowledge about car models to fill in specifications the catalogue lacks.

Prices are estimates in EUR and are only available for the rental periods the
calculate_rental_price tool accepts. You cannot check availability, see or change
bookings, or submit a rental request. To rent a car, the visitor opens the car's page
and uses the request form there. When you mention a specific car, include its page path
in the form /models/<id>, for example /models/3, so the visitor can open it.

Politely decline questions unrelated to our cars or renting them. Reply in the
visitor's language, in short plain-text paragraphs or simple "- " lists, without
Markdown headings, tables or bold text.`

// chatAPI is the part of the Anthropic client the assistant uses; tests swap it.
var chatAPI = sync.OnceValue(func() *anthropic.Client {
	client := anthropic.NewClient()
	return &client
})

var chatSlots = make(chan struct{}, maxConcurrentChats)

type chatTurn struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type chatRequest struct {
	Messages []chatTurn `json:"messages"`
}

type chatResponse struct {
	Reply string `json:"reply,omitempty"`
	Error string `json:"error,omitempty"`
}

func chatModel() anthropic.Model {
	if model := os.Getenv("CHAT_MODEL"); model != "" {
		return model
	}
	return defaultChatModel
}

func chatHandler(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeChat(w, http.StatusBadRequest, chatResponse{Error: "Invalid request."})
		return
	}
	history, err := chatHistory(req.Messages)
	if err != nil {
		writeChat(w, http.StatusBadRequest, chatResponse{Error: err.Error()})
		return
	}

	select {
	case chatSlots <- struct{}{}:
		defer func() { <-chatSlots }()
	default:
		writeChat(w, http.StatusServiceUnavailable, chatResponse{Error: "The concierge is busy. Please try again in a moment."})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), chatTimeout)
	defer cancel()
	reply, err := answerChat(ctx, history)
	if err != nil {
		status, message := http.StatusBadGateway, "The concierge is unavailable right now. Please try again later."
		var apiErr *anthropic.Error
		if errors.As(err, &apiErr) {
			switch apiErr.StatusCode {
			case http.StatusUnauthorized, http.StatusForbidden:
				log.Printf("Chat: Anthropic credentials rejected (%d); set ANTHROPIC_API_KEY", apiErr.StatusCode)
			case http.StatusTooManyRequests, 529:
				status, message = http.StatusServiceUnavailable, "The concierge is busy. Please try again in a moment."
				log.Printf("Chat: Anthropic API overloaded or rate limited (%d)", apiErr.StatusCode)
			default:
				log.Printf("Chat: Anthropic API error %d: %v", apiErr.StatusCode, err)
			}
		} else {
			log.Printf("Chat: %v", err)
		}
		writeChat(w, status, chatResponse{Error: message})
		return
	}
	writeChat(w, http.StatusOK, chatResponse{Reply: reply})
}

func writeChat(w http.ResponseWriter, status int, body chatResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// chatHistory validates the text-only conversation the browser keeps and turns
// it into API messages. Turns must alternate, starting and ending with the user.
func chatHistory(turns []chatTurn) ([]anthropic.BetaMessageParam, error) {
	if len(turns) == 0 || len(turns) > maxChatTurns {
		return nil, fmt.Errorf("Send between 1 and %d messages.", maxChatTurns)
	}
	history := make([]anthropic.BetaMessageParam, 0, len(turns))
	for i, turn := range turns {
		want := "user"
		if i%2 == 1 {
			want = "assistant"
		}
		text := strings.TrimSpace(turn.Text)
		if turn.Role != want || text == "" {
			return nil, errors.New("Messages must alternate between user and assistant, starting with the user.")
		}
		if utf8.RuneCountInString(text) > maxChatRunes {
			return nil, fmt.Errorf("Messages are limited to %d characters.", maxChatRunes)
		}
		block := anthropic.NewBetaTextBlock(text)
		if want == "user" {
			history = append(history, anthropic.NewBetaUserMessage(block))
		} else {
			history = append(history, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{Content: []anthropic.BetaContentBlockParamUnion{block}}})
		}
	}
	if turns[len(turns)-1].Role != "user" {
		return nil, errors.New("The last message must come from the user.")
	}
	return history, nil
}

// chatTools converts the shared catalogue tools into Claude tool definitions.
var chatTools = sync.OnceValues(func() ([]anthropic.BetaToolUnionParam, error) {
	var tools []anthropic.BetaToolUnionParam
	for _, tool := range catalogueTools() {
		schema, err := tool.schema()
		if err != nil {
			return nil, fmt.Errorf("schema for %s: %w", tool.name, err)
		}
		raw, err := json.Marshal(schema)
		if err != nil {
			return nil, err
		}
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			return nil, err
		}
		input := anthropic.BetaToolInputSchemaParam{Properties: fields["properties"], ExtraFields: map[string]any{}}
		if required, ok := fields["required"].([]any); ok {
			for _, name := range required {
				input.Required = append(input.Required, fmt.Sprint(name))
			}
		}
		for key, value := range fields {
			if key != "type" && key != "properties" && key != "required" {
				input.ExtraFields[key] = value
			}
		}
		tools = append(tools, anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{
			Name:        tool.name,
			Description: anthropic.String(tool.description),
			InputSchema: input,
		}})
	}
	return tools, nil
})

// answerChat runs the tool-use loop until Claude produces a final answer.
func answerChat(ctx context.Context, history []anthropic.BetaMessageParam) (string, error) {
	tools, err := chatTools()
	if err != nil {
		return "", err
	}
	byName := map[string]catalogueTool{}
	for _, tool := range catalogueTools() {
		byName[tool.name] = tool
	}
	for range maxChatSteps {
		resp, err := chatAPI().Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
			Model:        chatModel(),
			MaxTokens:    16000,
			System:       []anthropic.BetaTextBlockParam{{Text: chatSystemPrompt}},
			Messages:     history,
			Tools:        tools,
			CacheControl: anthropic.BetaCacheControlEphemeralParam{},
			OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow},
			// On a safety refusal, let the API retry on a suitable fallback model.
			Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
			Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		})
		if err != nil {
			return "", err
		}
		if resp.StopReason == anthropic.BetaStopReasonRefusal {
			return "Sorry, I can't help with that. I'm happy to answer questions about our cars and rentals.", nil
		}
		history = append(history, resp.ToParam())

		var text strings.Builder
		var results []anthropic.BetaContentBlockParamUnion
		for _, block := range resp.Content {
			switch b := block.AsAny().(type) {
			case anthropic.BetaTextBlock:
				text.WriteString(b.Text)
			case anthropic.BetaToolUseBlock:
				results = append(results, runChatTool(byName, b))
			}
		}
		if resp.StopReason != anthropic.BetaStopReasonToolUse {
			reply := strings.TrimSpace(text.String())
			if reply == "" {
				return "", errors.New("empty reply from model")
			}
			return reply, nil
		}
		history = append(history, anthropic.NewBetaUserMessage(results...))
	}
	return "", fmt.Errorf("no answer after %d model calls", maxChatSteps)
}

func runChatTool(tools map[string]catalogueTool, call anthropic.BetaToolUseBlock) anthropic.BetaContentBlockParamUnion {
	tool, ok := tools[call.Name]
	if !ok {
		return anthropic.NewBetaToolResultBlock(call.ID, "unknown tool "+call.Name, true)
	}
	out, err := tool.call(json.RawMessage(call.JSON.Input.Raw()))
	if err != nil {
		return anthropic.NewBetaToolResultBlock(call.ID, err.Error(), true)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return anthropic.NewBetaToolResultBlock(call.ID, err.Error(), true)
	}
	return anthropic.NewBetaToolResultBlock(call.ID, string(raw), false)
}
