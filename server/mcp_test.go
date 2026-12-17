package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestFleetTools(t *testing.T) {
	const car = `{"id":1,"name":"Corolla","categoryId":2,"year":2023,"specifications":{"horsepower":139}}`
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/models":
			fmt.Fprintf(w, `[%s,{"id":2,"name":"Civic","categoryId":2}]`, car)
		case "/models/1":
			fmt.Fprint(w, car)
		case "/categories":
			fmt.Fprint(w, `[{"id":2,"name":"Sedan"}]`)
		case "/manufacturers":
			fmt.Fprint(w, `[{"id":1,"name":"Toyota"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer backend.Close()
	previous := api
	api = backend.URL
	defer func() { api = previous }()
	ctx := t.Context()
	a, b := mcp.NewInMemoryTransports()
	ss, err := newMCPServer().Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	for _, tc := range []struct {
		name string
		args map[string]any
		want string
		fail bool
	}{
		{"list_cars", nil, "Corolla", false},
		{"list_manufacturers", nil, "Toyota", false},
		{"list_categories", nil, "Sedan", false},
		{"get_car", map[string]any{"id": 1}, "Corolla", false},
		{"search_cars", map[string]any{"name": "ROLL", "year": 2023, "minHorsepower": 139}, "Corolla", false},
		{"search_cars", map[string]any{"minHorsepower": 140}, `"cars":[]`, false},
		{"compare_cars", map[string]any{"ids": []int{2, 1}}, "Civic", false},
		{"recommend_cars", map[string]any{"visitedCarIds": []int{1}}, "Civic", false},
		{"calculate_rental_price", map[string]any{"carId": 1, "days": 7}, "EUR 560.00", false},
		{"calculate_rental_price", map[string]any{"carId": 1, "days": 5}, "supported rental days", true},
		{"compare_cars", map[string]any{"ids": []int{1, 1}}, "repeated", true},
		{"get_car", map[string]any{"id": 99}, "404", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.args == nil {
				tc.args = map[string]any{}
			}
			res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			got := res.Content[0].(*mcp.TextContent).Text
			if res.IsError != tc.fail || !strings.Contains(got, tc.want) {
				t.Fatalf("unexpected result %s", got)
			}
		})
	}
}
