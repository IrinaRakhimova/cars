package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/alicebob/miniredis/v2"
)

func TestSharedCatalogue(t *testing.T) {
	r := miniredis.RunT(t)
	var requests atomic.Int32
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/models":
			requests.Add(1)
			fmt.Fprint(w, `[{"id":1,"name":"Corolla"}]`)
		case "/manufacturers", "/categories":
			fmt.Fprint(w, "[]")
		default:
			http.NotFound(w, req)
		}
	}))
	defer backend.Close()
	oldAPI, oldRedis, oldLocal := api, catalogueRedis, globalCache
	defer func() { api, catalogueRedis, globalCache = oldAPI, oldRedis, oldLocal }()
	api = backend.URL
	globalCache = &CarCache{CacheTTL: catalogueTTL}
	connect := func() {
		c, err := openRedis("redis://" + r.Addr())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		catalogueRedis = c
	}
	connect()
	if err := fetchAllAndWarmUpCache(); err != nil {
		t.Fatal(err)
	}
	key := catalogueKey("/models")
	if r.TTL(key) != catalogueTTL || len(r.Keys()) != 3 {
		t.Fatalf("unexpected cache: %v", r.Keys())
	}

	// Simulate an independent MCP client after the web process populated Redis.
	connect()
	check := func(want int32) {
		t.Helper()
		matches, err := searchFleet(searchInput{Name: "roll"})
		if err != nil || len(matches.Cars) != 1 || requests.Load() != want {
			t.Fatalf("search result %v, error %v, API reads %d, want %d", matches, err, requests.Load(), want)
		}
	}
	check(1)
	r.FastForward(catalogueTTL)
	check(2)
	if err := r.Set(key, "broken"); err != nil {
		t.Fatal(err)
	}
	check(3)
	check(3)
	if _, err := fetchCarById("99"); err == nil || r.Exists(catalogueKey("/models/99")) {
		t.Fatal("failed requests must not be cached")
	}
	r.Close()
	check(4)
	catalogueRedis = nil
	check(5)
}
