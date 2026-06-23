package main

import (
	"sync"
	"time"
)

type CarCache struct {
	mu sync.RWMutex
	Models []Model
	Manufacturers map[int]Manufacturer
	Categories map[int]Category
	LastUpdated time.Time
	CacheTTL time.Duration
}

var globalCache = &CarCache{
	Manufacturers: make(map[int]Manufacturer),
	Categories: make(map[int]Category),
	CacheTTL: 5 * time.Minute,
}



