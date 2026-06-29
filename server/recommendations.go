package main

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	maxVisitedCars      = 10
	recommendationCount = 4
)

func visitedCarIDs(r *http.Request) []int {
	cookie, err := r.Cookie("visited_car_ids")
	if err != nil {
		return nil
	}

	return parseVisitedCarIDs(cookie.Value)
}

func parseVisitedCarIDs(value string) []int {
	return parseCarIDList(value, maxVisitedCars)
}

func parseCarIDList(value string, maximum int) []int {
	if maximum <= 0 {
		return nil
	}
	ids := make([]int, 0, maximum)
	seen := make(map[int]bool)
	for _, part := range strings.Split(value, "-") {
		id, err := strconv.Atoi(part)
		if err != nil || id <= 0 || seen[id] {
			continue
		}

		ids = append(ids, id)
		seen[id] = true
		if len(ids) == maximum {
			break
		}
	}

	return ids
}

func rememberVisitedCar(w http.ResponseWriter, r *http.Request, carID int) {
	ids := []int{carID}
	for _, visitedID := range visitedCarIDs(r) {
		if visitedID != carID {
			ids = append(ids, visitedID)
		}
		if len(ids) == maxVisitedCars {
			break
		}
	}

	parts := make([]string, len(ids))
	for index, id := range ids {
		parts[index] = strconv.Itoa(id)
	}

	expires := time.Now().Add(90 * 24 * time.Hour)
	http.SetCookie(w, &http.Cookie{
		Name:     "visited_car_ids",
		Value:    strings.Join(parts, "-"),
		Path:     "/",
		Expires:  expires,
		MaxAge:   90 * 24 * 60 * 60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func recommendCars(models []Model, visitedIDs []int, limit int) ([]Model, bool) {
	if limit <= 0 || len(models) == 0 {
		return nil, false
	}

	modelsByID := make(map[int]Model, len(models))
	for _, model := range models {
		modelsByID[model.ID] = model
	}

	visited := make(map[int]bool)
	visitedModels := make([]Model, 0, len(visitedIDs))
	for _, id := range visitedIDs {
		model, exists := modelsByID[id]
		if !exists || visited[id] {
			continue
		}
		visited[id] = true
		visitedModels = append(visitedModels, model)
	}

	type scoredModel struct {
		model Model
		score int
	}

	scored := make([]scoredModel, 0, len(models))
	for _, candidate := range models {
		if visited[candidate.ID] {
			continue
		}

		score := 0
		for index, viewed := range visitedModels {
			weight := len(visitedModels) - index
			if candidate.CategoryId == viewed.CategoryId {
				score += 3 * weight
			}
			if candidate.ManufacturerId == viewed.ManufacturerId {
				score += 2 * weight
			}
		}
		scored = append(scored, scoredModel{model: candidate, score: score})
	}

	// If every car has been visited, allow the most recent cars back into the list.
	if len(scored) == 0 {
		for _, model := range models {
			scored = append(scored, scoredModel{model: model})
		}
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}
		if scored[i].model.Year != scored[j].model.Year {
			return scored[i].model.Year > scored[j].model.Year
		}
		return scored[i].model.ID < scored[j].model.ID
	})

	if limit > len(scored) {
		limit = len(scored)
	}
	recommendations := make([]Model, limit)
	for index := 0; index < limit; index++ {
		recommendations[index] = scored[index].model
	}

	return recommendations, len(visitedModels) > 0
}
