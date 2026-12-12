package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	maxComparedCars = 3
)

func comparedCarIDs(r *http.Request) []int {
	cookie, err := r.Cookie("compare_car_ids")
	if err != nil {
		return nil
	}
	return parseCarIDList(cookie.Value, maxComparedCars)
}

func comparedCarSet(r *http.Request) map[int]bool {
	compared := make(map[int]bool)
	for _, id := range comparedCarIDs(r) {
		compared[id] = true
	}
	return compared
}

func setComparedCarIDs(w http.ResponseWriter, ids []int) {
	parts := make([]string, len(ids))
	for index, id := range ids {
		parts[index] = strconv.Itoa(id)
	}

	cookie := &http.Cookie{
		Name:     "compare_car_ids",
		Value:    strings.Join(parts, "-"),
		Path:     "/",
		Expires:  time.Now().Add(90 * 24 * time.Hour),
		MaxAge:   90 * 24 * 60 * 60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	if len(ids) == 0 {
		cookie.Expires = time.Unix(1, 0)
		cookie.MaxAge = -1
	}
	http.SetCookie(w, cookie)
}

func addComparedCar(ids []int, carID int) ([]int, bool) {
	for _, id := range ids {
		if id == carID {
			return ids, true
		}
	}
	if len(ids) >= maxComparedCars {
		return ids, false
	}
	return append(ids, carID), true
}

func removeComparedCar(ids []int, carID int) []int {
	remaining := make([]int, 0, len(ids))
	for _, id := range ids {
		if id != carID {
			remaining = append(remaining, id)
		}
	}
	return remaining
}

func carsForComparison(models []Model, ids []int) []Model {
	modelsByID := make(map[int]Model, len(models))
	for _, model := range models {
		modelsByID[model.ID] = model
	}

	cars := make([]Model, 0, len(ids))
	for _, id := range ids {
		if model, exists := modelsByID[id]; exists {
			cars = append(cars, model)
		}
	}
	return cars
}

func comparePageHandler(w http.ResponseWriter, r *http.Request) {
	if globalCache.IsStale() {
		if err := fetchAllAndWarmUpCache(); err != nil {
			log.Println("Could not refresh cars for comparison:", err)
		}
	}

	pageData := comparePageData{
		Cars:         carsForComparison(globalCache.Get(), comparedCarIDs(r)),
		MaximumCars:  maxComparedCars,
		LimitReached: r.URL.Query().Get("limit") == "1",
	}
	renderPage(w, r, "compare", http.StatusOK, pageData)
}

func addToCompareHandler(w http.ResponseWriter, r *http.Request) {
	carID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid Car ID format", http.StatusBadRequest)
		return
	}
	if _, err := findCarByID(carID); err != nil {
		http.Error(w, "Car Not Found", http.StatusNotFound)
		return
	}

	ids, accepted := addComparedCar(comparedCarIDs(r), carID)
	if !accepted {
		if clientWantsJSON(r) {
			writeCompareJSON(w, http.StatusConflict, len(ids), "Comparison list is full")
			return
		}
		http.Redirect(w, r, "/compare?limit=1", http.StatusSeeOther)
		return
	}
	setComparedCarIDs(w, ids)
	if clientWantsJSON(r) {
		writeCompareJSON(w, http.StatusOK, len(ids), "")
		return
	}
	http.Redirect(w, r, safeReturnURL(r, "/compare"), http.StatusSeeOther)
}

func removeFromCompareHandler(w http.ResponseWriter, r *http.Request) {
	carID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid Car ID format", http.StatusBadRequest)
		return
	}

	ids := removeComparedCar(comparedCarIDs(r), carID)
	setComparedCarIDs(w, ids)
	if clientWantsJSON(r) {
		writeCompareJSON(w, http.StatusOK, len(ids), "")
		return
	}
	http.Redirect(w, r, safeReturnURL(r, "/compare"), http.StatusSeeOther)
}

func compareCountHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]int{
		"count": len(comparedCarIDs(r)),
		"max":   maxComparedCars,
	}); err != nil {
		log.Println("Could not encode comparison count:", err)
	}
}

func clientWantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

func writeCompareJSON(w http.ResponseWriter, statusCode, count int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(map[string]any{
		"count": count,
		"max":   maxComparedCars,
		"error": message,
	}); err != nil {
		log.Println("Could not encode comparison response:", err)
	}
}

func safeReturnURL(r *http.Request, fallback string) string {
	referer := r.Referer()
	parsed, err := url.Parse(referer)
	if err != nil || parsed.Path == "" || !strings.HasPrefix(parsed.Path, "/") || strings.HasPrefix(parsed.Path, "//") {
		return fallback
	}
	if parsed.Host != "" && parsed.Host != r.Host {
		return fallback
	}
	return parsed.RequestURI()
}
