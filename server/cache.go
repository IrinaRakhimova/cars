package main

import (
	"strings"
	"sync"
	"time"
)

type CarCache struct {
	mu            sync.RWMutex
	Models        []Model
	Manufacturers map[int]Manufacturer
	Categories    map[int]Category
	LastUpdated   time.Time
	CacheTTL      time.Duration
}

var globalCache = &CarCache{
	Manufacturers: make(map[int]Manufacturer),
	Categories:    make(map[int]Category),
	CacheTTL:      5 * time.Minute,
}

func (c *CarCache) IsStale() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return time.Since(c.LastUpdated) > c.CacheTTL || len(c.Models) == 0
}

func (c *CarCache) Get() []Model {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Models
}

func (c *CarCache) GetManufacturer(id int) (Manufacturer, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    man, found := c.Manufacturers[id]
    return man, found
}

func (c *CarCache) Update(freshModels []Model, freshManus []Manufacturer, freshCats []Category) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Models = freshModels

	c.Manufacturers = make(map[int]Manufacturer)
	for _, m := range freshManus {
		c.Manufacturers[m.ID] = m
	}

	c.Categories = make(map[int]Category)
	for _, cat := range freshCats {
		c.Categories[cat.ID] = cat
	}

	c.LastUpdated = time.Now()
}

func (c *CarCache) Search(query string, year int, engine string) []Model {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if query == "" && year == 0 && engine == "" {
		return c.Models
	}

	query = strings.ToLower(query)
	engine = strings.ToLower(engine)

	var filtered []Model

	for _, car := range c.Models {
		nameMatch := query == "" || strings.Contains(strings.ToLower(car.Name), query)
		yearMatch := year == 0 || car.Year == year
		engineMatch := engine == "" || strings.Contains(strings.ToLower(car.Specifications.Engine), engine)
		if nameMatch && yearMatch && engineMatch {
			filtered = append(filtered, car)
		}
	}

	return filtered
}
