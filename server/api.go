package main

import (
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
	return cachedCatalogue[[]Model]("/models")
}

func fetchManufacturers() ([]Manufacturer, error) {
	return cachedCatalogue[[]Manufacturer]("/manufacturers")
}

func fetchCategories() ([]Category, error) {
	return cachedCatalogue[[]Category]("/categories")
}

func fetchCarById(id string) (Model, error) {
	return cachedCatalogue[Model]("/models/" + id)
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

	globalCache.Update(mRes.data, manRes.data, cRes.data)
	return nil
}
