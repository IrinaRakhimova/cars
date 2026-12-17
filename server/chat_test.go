package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestChatRunsCatalogueTools(t *testing.T) {
	catalogue := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `[{"id":1,"name":"Corolla","year":2023},{"id":2,"name":"Civic","year":2022}]`)
	}))
	defer catalogue.Close()
	previousAPI := api
	api = catalogue.URL
	defer func() { api = previousAPI }()

	var calls int
	var toolResult string
	claude := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body struct {
			Tools    []struct{ Name string } `json:"tools"`
			Messages []struct {
				Role    string            `json:"role"`
				Content []json.RawMessage `json:"content"`
			} `json:"messages"`
		}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("request body: %v", err)
		}
		if len(body.Tools) != len(catalogueTools()) {
			t.Errorf("sent %d tools", len(body.Tools))
		}
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			fmt.Fprint(w, `{"id":"msg_1","type":"message","role":"assistant","model":"m","stop_reason":"tool_use",
				"content":[{"type":"tool_use","id":"toolu_1","name":"search_cars","input":{"name":"corolla"}}],
				"usage":{"input_tokens":1,"output_tokens":1}}`)
			return
		}
		last := body.Messages[len(body.Messages)-1]
		toolResult = string(last.Content[0])
		fmt.Fprint(w, `{"id":"msg_2","type":"message","role":"assistant","model":"m","stop_reason":"end_turn",
			"content":[{"type":"text","text":"The Corolla is at /models/1."}],
			"usage":{"input_tokens":1,"output_tokens":1}}`)
	}))
	defer claude.Close()
	previousClient := chatAPI
	chatAPI = func() *anthropic.Client {
		client := anthropic.NewClient(option.WithBaseURL(claude.URL), option.WithAPIKey("test"))
		return &client
	}
	defer func() { chatAPI = previousClient }()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/chat", strings.NewReader(`{"messages":[{"role":"user","text":"Do you have a Corolla?"}]}`))
	chatHandler(rec, req)

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/models/1") {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if calls != 2 {
		t.Fatalf("expected 2 model calls, got %d", calls)
	}
	if !strings.Contains(toolResult, "Corolla") || strings.Contains(toolResult, "Civic") {
		t.Fatalf("unexpected tool result %s", toolResult)
	}
}

func TestChatHistoryValidation(t *testing.T) {
	for _, tc := range []struct {
		turns []chatTurn
		ok    bool
	}{
		{[]chatTurn{{"user", "hi"}}, true},
		{[]chatTurn{{"user", "hi"}, {"assistant", "hello"}, {"user", "cars?"}}, true},
		{nil, false},
		{[]chatTurn{{"assistant", "hi"}}, false},
		{[]chatTurn{{"user", "hi"}, {"assistant", "hello"}}, false},
		{[]chatTurn{{"user", "  "}}, false},
		{[]chatTurn{{"user", strings.Repeat("a", maxChatRunes+1)}}, false},
	} {
		if _, err := chatHistory(tc.turns); (err == nil) != tc.ok {
			t.Errorf("%v: err = %v", tc.turns, err)
		}
	}
}
