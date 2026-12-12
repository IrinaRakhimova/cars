package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func homePageHandler(w http.ResponseWriter, r *http.Request) {
	if globalCache.IsStale() {
		if err := fetchAllAndWarmUpCache(); err != nil {
			log.Println("Could not refresh cars for recommendations:", err)
		}
	}

	recommendations, hasVisitHistory := recommendCars(
		globalCache.Get(),
		visitedCarIDs(r),
		3,
	)
	pageData := homePageData{
		Recommendations: recommendations,
		HasVisitHistory: hasVisitHistory,
		ComparedCars:    comparedCarSet(r),
	}
	renderPage(w, r, "home", http.StatusOK, pageData)
}

func carModelsPageHandler(w http.ResponseWriter, r *http.Request) {
	if globalCache.IsStale() {
		if err := fetchAllAndWarmUpCache(); err != nil {
			log.Println("Cache warming failed:", err)
			renderServerError(w, r)
			return
		}
	}

	models := globalCache.Get()

	years := []string{}
	engines := []string{}

	seenYears := make(map[string]bool)
	seenEngines := make(map[string]bool)

	for _, car := range models {
		yearStr := strconv.Itoa(car.Year)

		if !seenYears[yearStr] {
			seenYears[yearStr] = true
			years = append(years, yearStr)
		}

		if !seenEngines[car.Specifications.Engine] {
			seenEngines[car.Specifications.Engine] = true
			engines = append(engines, car.Specifications.Engine)
		}
	}

	query := r.URL.Query().Get("search")
	yearStr := r.URL.Query().Get("year")
	year, _ := strconv.Atoi(yearStr)
	engine := r.URL.Query().Get("engine")

	carModelsData := globalCache.Search(query, year, engine)

	carModelsPageData := carModelsPageData{
		Cars:          carModelsData,
		ComparedCars:  comparedCarSet(r),
		SearchQuery:   query,
		YearOptions:   years,
		EngineOptions: engines,
		YearFilter:    yearStr,
		EngineFilter:  engine,
	}

	renderPage(w, r, "fleet", http.StatusOK, carModelsPageData)
}

func carPageHandler(w http.ResponseWriter, r *http.Request) {
	carIDStr := r.PathValue("id")
	carID, err := strconv.Atoi(carIDStr)
	if err != nil {
		http.Error(w, "Invalid Car ID format", http.StatusBadRequest)
		return
	}

	carData, err := findCarByID(carID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Car Not Found", http.StatusNotFound)
		return
	}

	manData, err := findManufacturerByID(carData.ManufacturerId)
	if err != nil {
		log.Println("Warning: Manufacturer not found:", err)
	}

	pageData := buildCarPageData(carData, r.URL.Query().Get("days"))
	pageData.Manufacturer = manData
	pageData.IsCompared = comparedCarSet(r)[carData.ID]

	rememberVisitedCar(w, r, carData.ID)
	renderPage(w, r, "details", http.StatusOK, pageData)
}

func rentalRequestPageHandler(w http.ResponseWriter, r *http.Request) {
	car, ok := requestCar(w, r)
	if !ok {
		return
	}

	days := validRentalDays(r.URL.Query().Get("days"))
	pageData := buildRentalRequestPageData(car, days)
	renderPage(w, r, "request", http.StatusOK, pageData)
}

func rentalRequestSubmitHandler(w http.ResponseWriter, r *http.Request) {
	car, ok := requestCar(w, r)
	if !ok {
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return
	}

	days := validRentalDays(r.FormValue("days"))
	pageData := buildRentalRequestPageData(car, days)
	pageData.CustomerName = strings.TrimSpace(r.FormValue("customer_name"))
	pageData.CustomerPhone = strings.TrimSpace(r.FormValue("customer_phone"))

	pageData.Error = validateRentalRequest(pageData.CustomerName, pageData.CustomerPhone)
	if pageData.Error != "" {
		renderPage(w, r, "request", http.StatusUnprocessableEntity, pageData)
		return
	}

	request := rentalRequest{
		CustomerName:   pageData.CustomerName,
		CustomerPhone:  pageData.CustomerPhone,
		CarID:          car.ID,
		CarName:        car.Name,
		RentalDays:     days,
		EstimatedTotal: pageData.EstimatedTotal,
		SubmittedAt:    time.Now().UTC(),
	}
	if err := saveRentalRequest(ordersFilePath, request); err != nil {
		log.Printf("Failed to store rental request: %v", err)
		renderServerError(w, r)
		return
	}

	pageData.Submitted = true
	renderPage(w, r, "request", http.StatusOK, pageData)
}

func requestCar(w http.ResponseWriter, r *http.Request) (Model, bool) {
	carID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid Car ID format", http.StatusBadRequest)
		return Model{}, false
	}

	car, err := findCarByID(carID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Car Not Found", http.StatusNotFound)
		return Model{}, false
	}

	return car, true
}

func findCarByID(carID int) (Model, error) {
	for _, car := range globalCache.Get() {
		if car.ID == carID {
			return car, nil
		}
	}

	log.Printf("Car ID %d not found in cache. Falling back to API...", carID)
	car, err := fetchCarById(strconv.Itoa(carID))
	if err != nil {
		return Model{}, err
	}
	if car.ID != carID {
		return Model{}, fmt.Errorf("car ID %d not found", carID)
	}

	return car, nil
}

func findManufacturerByID(manID int) (Manufacturer, error) {
	if man, found := globalCache.GetManufacturer(manID); found {
		return man, nil
	}

	log.Printf("Manufacturer ID %d not found in cache. Falling back to API...", manID)
	manus, err := fetchManufacturers()
	if err != nil {
		return Manufacturer{}, err
	}

	for _, m := range manus {
		if m.ID == manID {
			return m, nil
		}
	}

	return Manufacturer{}, fmt.Errorf("manufacturer ID %d not found", manID)
}

func buildRentalRequestPageData(car Model, days int) rentalRequestPageData {
	return rentalRequestPageData{
		Car:            car,
		Days:           days,
		PeriodLabel:    rentalPeriodLabel(days),
		EstimatedTotal: rentalEstimate(car, days),
	}
}

func validateRentalRequest(name, phone string) string {
	if name == "" {
		return "Please enter your name."
	}
	if len(name) > 100 {
		return "Name must be 100 characters or fewer."
	}
	if phone == "" {
		return "Please enter your phone number."
	}
	if len(phone) > 30 {
		return "Phone number must be 30 characters or fewer."
	}

	digits := 0
	for _, character := range phone {
		if unicode.IsDigit(character) {
			digits++
			continue
		}
		if !strings.ContainsRune("+ -()", character) {
			return "Please enter a valid phone number."
		}
	}
	if digits < 7 {
		return "Phone number must contain at least 7 digits."
	}

	return ""
}

var shell = template.Must(template.ParseFiles("templates/base.html"))

func renderPage(w http.ResponseWriter, r *http.Request, page string, status int, data any) {
	payload := struct {
		Page  string
		Count int
		Data  any
	}{page, len(comparedCarIDs(r)), data}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Add("Vary", "Accept")
	if clientWantsJSON(r) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			log.Println("Encoding page:", err)
		}
		return
	}
	var buf bytes.Buffer
	if err := shell.Execute(&buf, payload); err != nil {
		log.Println("Rendering page:", err)
		http.Error(w, "Internal Server Error", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func renderServerError(w http.ResponseWriter, r *http.Request) {
	renderPage(w, r, "error", http.StatusInternalServerError, nil)
}

func renderNotFound(w http.ResponseWriter, r *http.Request) {
	renderPage(w, r, "missing", http.StatusNotFound, nil)
}
