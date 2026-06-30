package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

var apiHTTPClient = &http.Client{
	Timeout: 5 * time.Second,
}

func getAPI(path string) (*http.Response, error) {
	resp, err := apiHTTPClient.Get(api + path)
	if err != nil {
		return nil, fmt.Errorf("request API %s: %w", path, err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		resp.Body.Close()
		return nil, fmt.Errorf("request API %s: unexpected status %s", path, resp.Status)
	}

	return resp, nil
}

func fetchModels() ([]Model, error) {
	resp, err := getAPI("/models")
	if err != nil {
		return nil, err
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
	resp, err := getAPI("/manufacturers")
	if err != nil {
		return nil, err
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
	resp, err := getAPI("/categories")
	if err != nil {
		return nil, err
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
	resp, err := getAPI("/models/" + id)
	if err != nil {
		return car, err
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

	type modelsRes struct {
		data []Model
		err  error
	}

	type manusRes struct {
		data []Manufacturer
		err  error
	}

	type catsRes struct {
		data []Category
		err  error
	}

	modelsChan := make(chan modelsRes, 1)
	manusChan := make(chan manusRes, 1)
	catsChan := make(chan catsRes, 1)

	go func() {
		d, e := fetchModels()
		modelsChan <- modelsRes{data: d, err: e}
	}()

	go func() {
		d, e := fetchManufacturers()
		manusChan <- manusRes{data: d, err: e}
	}()

	go func() {
		d, e := fetchCategories()
		catsChan <- catsRes{data: d, err: e}
	}()

	mRes := <-modelsChan
	manRes := <-manusChan
	cRes := <-catsChan

	if mRes.err != nil || manRes.err != nil || cRes.err != nil {
		return fmt.Errorf("failed to warm cache: modelsErr=%v, manusErr=%v, catsErr=%v", mRes.err, manRes.err, cRes.err)
	}

	//Lock and update everything in the global cache at once

	/*"I am about to change this data. Block everyone else.
	If anyone tries to read the cache (.RLock()) or write to the cache (.Lock()),
	make them wait in line until I am completely finished."*/
	globalCache.mu.Lock()
	defer globalCache.mu.Unlock()

	globalCache.Models = mRes.data

	for _, m := range manRes.data {
		globalCache.Manufacturers[m.ID] = m
	}

	for _, c := range cRes.data {
		globalCache.Categories[c.ID] = c
	}

	globalCache.LastUpdated = time.Now()
	log.Println("Cache fully hydrated!")
	return nil
}
