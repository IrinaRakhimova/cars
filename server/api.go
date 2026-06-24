package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)



func fetchModels() ([]Model, error) {
	resp, err := http.Get(api + "/models")
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}
	defer resp.Body.Close()

	var models []Model

	err = json.NewDecoder(resp.Body).Decode(&models)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	return models, nil
}

func fetchManufacturers() ([]Manufacturer, error) {
	resp, err := http.Get(api + "/manufacturers")
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}
	defer resp.Body.Close()

	var manufacturers []Manufacturer

	err = json.NewDecoder(resp.Body).Decode(&manufacturers)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	return manufacturers, nil
}

func fetchCategories() ([]Category, error) {
	resp, err := http.Get(api + "/categories")
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}
	defer resp.Body.Close()

	var categories []Category

	err = json.NewDecoder(resp.Body).Decode(&categories)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	return categories, nil
}

func fetchCarById(id string) (Model, error) {
	var car Model
	resp, err := http.Get(api + "/models/" + id)
	if err != nil {
		return car, fmt.Errorf("failed to call API: %w", err)
	}

	defer resp.Body.Close()

	var model Model

	err = json.NewDecoder(resp.Body).Decode(&model)
	if err != nil {
		return car, fmt.Errorf("failed to call API: %w", err)
	}

	return model, nil
}

func fetchAllAndWarmUpCache() error {
	log.Println("Warming up the cache...")

	var wg sync.WaitGroup
	var errModels, errManus, errCats error

	var freshModels []Model
	var freshManus []Manufacturer
	var freshCats []Category

	wg.Add(3)

	go func() {
		defer wg.Done()
		freshModels, errModels = fetchModels()
	}()

	go func() {
		defer wg.Done()
		freshManus, errManus = fetchManufacturers()
	}()

	go func() {
		defer wg.Done()
		freshCats, errCats = fetchCategories()
	}()

	wg.Wait()

	if errModels != nil || errManus != nil || errCats != nil {
		return fmt.Errorf("failed to warm cache: modelsErr=%v, manusErr=%v, catsErr=%v", errModels, errManus, errCats)
	}

	//Lock and update everything in the global cache at once
	
	/*"I am about to change this data. Block everyone else. 
	If anyone tries to read the cache (.RLock()) or write to the cache (.Lock()), 
	make them wait in line until I am completely finished."*/
	globalCache.mu.Lock()
	defer globalCache.mu.Unlock()

	globalCache.Models = freshModels

	for _, m := range freshManus {
		globalCache.Manufacturers[m.ID] = m
	}

	for _, c := range freshCats {
		globalCache.Categories[c.ID] = c
	}

	globalCache.LastUpdated = time.Now()
	log.Println("Cache fully hydrated!")
	return nil
}