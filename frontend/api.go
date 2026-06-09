package main

import (
	"fmt"
	"net/http"
	"encoding/json"	
)

func fetchCarModels() ([]Model, error) {
	resp, err := http.Get(api + "/models")
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}
	// Ensure the response body is closed when the function finishes
	defer resp.Body.Close()

	var models []Model

	err = json.NewDecoder(resp.Body).Decode(&models)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	return models, nil

}