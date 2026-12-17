package main

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// catalogueTool is one read-only catalogue operation. The MCP server and the
// website's chat assistant are both built from the same list, so the two
// always expose identical names, descriptions and input schemas.
type catalogueTool struct {
	name, description string
	addTo             func(*mcp.Server)
	schema            func() (*jsonschema.Schema, error)
	call              func(json.RawMessage) (any, error)
}

func readTool[I, O any](name, description string, run func(I) (O, error)) catalogueTool {
	return catalogueTool{
		name:        name,
		description: description,
		addTo: func(s *mcp.Server) {
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
				func(_ context.Context, _ *mcp.CallToolRequest, in I) (*mcp.CallToolResult, O, error) {
					out, err := run(in)
					return nil, out, err
				})
		},
		schema: func() (*jsonschema.Schema, error) { return jsonschema.For[I](nil) },
		call: func(raw json.RawMessage) (any, error) {
			var in I
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &in); err != nil {
					return nil, fmt.Errorf("invalid input: %w", err)
				}
			}
			return run(in)
		},
	}
}

type carList struct {
	Cars []Model `json:"cars"`
}
type searchInput struct {
	Name           string `json:"name,omitempty"`
	Engine         string `json:"engine,omitempty"`
	Year           *int   `json:"year,omitempty"`
	MinHorsepower  *int   `json:"minHorsepower,omitempty"`
	CategoryID     *int   `json:"categoryId,omitempty"`
	ManufacturerID *int   `json:"manufacturerId,omitempty"`
}
type priceInput struct {
	CarID int `json:"carId"`
	Days  int `json:"days"`
}
type estimate struct {
	Car            string `json:"car"`
	Days           int    `json:"days"`
	EstimatedTotal string `json:"estimatedTotal"`
}
type idInput struct {
	ID int `json:"id"`
}
type idsInput struct {
	IDs []int `json:"ids"`
}
type visitedInput struct {
	IDs []int `json:"visitedCarIds"`
}

func catalogueTools() []catalogueTool {
	return []catalogueTool{
		readTool("list_cars", "List the fleet with specifications. Catalogue entries do not imply availability.", func(struct{}) (carList, error) {
			cars, err := fetchModels()
			return carList{cars}, err
		}),
		readTool("list_categories", "List category names and IDs.", func(struct{}) (map[string][]Category, error) {
			items, err := fetchCategories()
			return map[string][]Category{"categories": items}, err
		}),
		readTool("list_manufacturers", "List manufacturers and their IDs.", func(struct{}) (map[string][]Manufacturer, error) {
			items, err := fetchManufacturers()
			return map[string][]Manufacturer{"manufacturers": items}, err
		}),
		readTool("get_car", "Look up one model by ID.", func(in idInput) (Model, error) {
			return lookupModel(in.ID)
		}),
		readTool("search_cars", "Match all supplied filters. Name and engine use case-insensitive substring matching.", searchFleet),
		readTool("calculate_rental_price", fmt.Sprintf("Estimate a rental in EUR for one of these day counts %v. Creates no booking.", allowedRentalDays), quoteRental),
		readTool("compare_cars", "Return specifications for two or three distinct model IDs in input order.", compareModels),
		readTool("recommend_cars", "Recommend up to three models using up to ten distinct visited IDs, newest first. Use [] for no history.", recommendModels),
	}
}

func newMCPServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "car-rental", Version: "1.0.0"}, nil)
	for _, tool := range catalogueTools() {
		tool.addTo(s)
	}
	return s
}

func compareModels(in idsInput) (carList, error) {
	if len(in.IDs) < 2 || len(in.IDs) > maxComparedCars {
		return carList{}, fmt.Errorf("provide 2 to %d model IDs", maxComparedCars)
	}
	_, selected, err := selectModels(in.IDs)
	return carList{selected}, err
}

func recommendModels(in visitedInput) (carList, error) {
	if len(in.IDs) > 10 {
		return carList{}, fmt.Errorf("provide at most ten IDs")
	}
	cars, _, err := selectModels(in.IDs)
	if err != nil {
		return carList{}, err
	}
	recommended, _ := recommendCars(cars, in.IDs, 3)
	return carList{recommended}, nil
}

func lookupModel(id int) (Model, error) {
	if id <= 0 {
		return Model{}, fmt.Errorf("model ID must be positive")
	}
	return fetchCarById(strconv.Itoa(id))
}

func quoteRental(in priceInput) (estimate, error) {
	if !slices.Contains(allowedRentalDays, in.Days) {
		return estimate{}, fmt.Errorf("supported rental days are %v", allowedRentalDays)
	}
	car, err := lookupModel(in.CarID)
	if err != nil {
		return estimate{}, err
	}
	return estimate{car.Name, in.Days, rentalEstimate(car, in.Days)}, nil
}

func selectModels(ids []int) (fleet, selected []Model, err error) {
	fleet, err = fetchModels()
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[int]Model, len(fleet))
	for _, car := range fleet {
		byID[car.ID] = car
	}
	for _, id := range ids {
		car, ok := byID[id]
		if !ok {
			return nil, nil, fmt.Errorf("unknown or repeated model ID %d", id)
		}
		selected = append(selected, car)
		delete(byID, id)
	}
	return fleet, selected, nil
}

func searchFleet(in searchInput) (carList, error) {
	if in.MinHorsepower != nil && *in.MinHorsepower < 0 {
		return carList{}, fmt.Errorf("minimum horsepower cannot be negative")
	}
	cars, err := fetchModels()
	if err != nil {
		return carList{}, err
	}
	name := strings.ToLower(strings.TrimSpace(in.Name))
	engine := strings.ToLower(strings.TrimSpace(in.Engine))
	matches := []Model{}
	for _, car := range cars {
		if !strings.Contains(strings.ToLower(car.Name), name) ||
			!strings.Contains(strings.ToLower(car.Specifications.Engine), engine) ||
			in.Year != nil && car.Year != *in.Year ||
			in.MinHorsepower != nil && car.Specifications.Horsepower < *in.MinHorsepower ||
			in.CategoryID != nil && car.CategoryId != *in.CategoryID ||
			in.ManufacturerID != nil && car.ManufacturerId != *in.ManufacturerID {
			continue
		}
		matches = append(matches, car)
	}
	return carList{matches}, nil
}
