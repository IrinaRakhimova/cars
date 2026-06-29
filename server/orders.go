package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var ordersFilePath = "orders.json"

var ordersFileMu sync.Mutex

func saveRentalRequest(path string, request rentalRequest) error {
	ordersFileMu.Lock()
	defer ordersFileMu.Unlock()

	requests, err := readRentalRequests(path)
	if err != nil {
		return err
	}
	requests = append(requests, request)

	data, err := json.MarshalIndent(requests, "", "  ")
	if err != nil {
		return fmt.Errorf("encode rental requests: %w", err)
	}
	data = append(data, '\n')

	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create orders directory: %w", err)
	}

	temporaryFile, err := os.CreateTemp(directory, ".orders-*.json")
	if err != nil {
		return fmt.Errorf("create temporary orders file: %w", err)
	}
	temporaryPath := temporaryFile.Name()
	defer os.Remove(temporaryPath)

	if err := temporaryFile.Chmod(0o600); err != nil {
		temporaryFile.Close()
		return fmt.Errorf("secure temporary orders file: %w", err)
	}
	if _, err := temporaryFile.Write(data); err != nil {
		temporaryFile.Close()
		return fmt.Errorf("write rental requests: %w", err)
	}
	if err := temporaryFile.Sync(); err != nil {
		temporaryFile.Close()
		return fmt.Errorf("sync rental requests: %w", err)
	}
	if err := temporaryFile.Close(); err != nil {
		return fmt.Errorf("close temporary orders file: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace orders file: %w", err)
	}

	return nil
}

func readRentalRequests(path string) ([]rentalRequest, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []rentalRequest{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read rental requests: %w", err)
	}

	var requests []rentalRequest
	if err := json.Unmarshal(data, &requests); err != nil {
		return nil, fmt.Errorf("decode rental requests: %w", err)
	}
	return requests, nil
}
