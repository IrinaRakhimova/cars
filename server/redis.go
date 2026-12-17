package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

const catalogueTTL = 5 * time.Minute

var catalogueRedis *redis.Client

func openRedis(url string) (*redis.Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	// A cache outage should not hold up the API request.
	opts.MaxRetries = -1
	opts.DialerRetries = 1
	opts.DialTimeout = 200 * time.Millisecond
	opts.ReadTimeout = 200 * time.Millisecond
	opts.WriteTimeout = 200 * time.Millisecond
	opts.PoolTimeout = 200 * time.Millisecond
	return redis.NewClient(opts), nil
}

func catalogueKey(path string) string {
	// Separate fleets when two deployments share a Redis database.
	return fmt.Sprintf("cars:v1:%x:%s", sha256.Sum256([]byte(api)), path)
}

// Only public catalogue endpoints use this helper. The API remains authoritative.
func cachedCatalogue[T any](path string) (T, error) {
	var zero T
	ctx := context.Background()
	cache := catalogueRedis
	key := catalogueKey(path)
	if cache != nil {
		raw, err := cache.Get(ctx, key).Bytes()
		switch {
		case err == nil:
			var hit *T
			if json.Unmarshal(raw, &hit) == nil && hit != nil {
				log.Printf("Redis hit %s", path)
				return *hit, nil
			}
			log.Printf("Redis invalid JSON for %s, refreshing", path)
		case err == redis.Nil:
			log.Printf("Redis miss %s", path)
		default:
			log.Printf("Redis unavailable for %s, using API", path)
			cache = nil
		}
	}
	resp, err := getAPI(path)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	var value *T
	if err := json.NewDecoder(resp.Body).Decode(&value); err != nil {
		return zero, fmt.Errorf("decode API %s: %w", path, err)
	}
	if value == nil {
		return zero, fmt.Errorf("empty API response for %s", path)
	}
	if cache != nil {
		raw, err := json.Marshal(value)
		if err != nil || cache.Set(ctx, key, raw, catalogueTTL).Err() != nil {
			log.Printf("Redis write failed for %s", path)
		}
	}
	return *value, nil
}
