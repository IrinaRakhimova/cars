package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func homePageHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplates(w, "index.html", http.StatusOK, nil)
}

func carModelsPageHandler(w http.ResponseWriter, r *http.Request) {
	if globalCache.IsStale() {
		if err := fetchAllAndWarmUpCache(); err != nil {
			log.Println("Cache warming failed:", err)
			renderServerError(w)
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
		SearchQuery:   query,
		YearOptions:   years,
		EngineOptions: engines,
		YearFilter:    yearStr,
		EngineFilter:  engine,
	}

	renderTemplates(w, "carModels.html", http.StatusOK, carModelsPageData)
}

func carPageHandler(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 || pathParts[2] == "" {
		http.NotFound(w, r)
		return
	}

	carIDStr := pathParts[2]

	carID, err := strconv.Atoi(carIDStr)
	if err != nil {
		http.Error(w, "Invalid Car ID format", http.StatusBadRequest)
		return
	}

	models := globalCache.Get()

	var carData Model
	found := false

	for _, car := range models {
		if car.ID == carID {
			carData = car
			found = true
			break
		}
	}

	if !found {
		log.Printf("Car ID %s not found in cache. Falling back to API...", carIDStr)

		var err error
		carData, err = fetchCarById(carIDStr)
		if err != nil {
			log.Println(err)
			http.Error(w, "Car Not Found", http.StatusNotFound)
			return
		}
	}

	pageData := buildCarPageData(carData, r.URL.Query().Get("days"))
	renderTemplates(w, "car.html", http.StatusOK, pageData)
}

var templates = map[string]*template.Template{
	"carModels.html": template.Must(template.ParseFiles(
		"templates/base.html",
		"templates/carModels.html",
	)),
	"car.html": template.Must(template.ParseFiles(
		"templates/base.html",
		"templates/car.html",
	)),
	"index.html": template.Must(template.ParseFiles(
		"templates/base.html",
		"templates/index.html",
	)),
	"serverError.html": template.Must(template.ParseFiles(
		"templates/base.html",
		"templates/serverError.html",
	)),
	"notFound.html": template.Must(template.ParseFiles(
		"templates/base.html",
		"templates/notFound.html",
	)),
}

func renderTemplates(w http.ResponseWriter, page string, statusCode int, data any) {
	tmpl, ok := templates[page]
	if !ok {
		log.Printf("Template error: '%s' not found in templates map", page)
		renderServerError(w)
		return
	}

	var buf bytes.Buffer

	err := tmpl.ExecuteTemplate(&buf, "base", data)

	if err != nil {
		log.Println("TEMPLATE RENDERING ERROR:", err)

		//Infinite Loop Safety Check
		if page == "serverError.html" {
			http.Error(w, "Internal Server Error (Critical Layout Error)", http.StatusInternalServerError)
			return
		}

		renderServerError(w)
		return
	}

	w.WriteHeader(statusCode)
	buf.WriteTo(w)
}

func renderServerError(w http.ResponseWriter) {
	renderTemplates(w, "serverError.html", http.StatusInternalServerError, nil)
}

func renderNotFound(w http.ResponseWriter) {
	renderTemplates(w, "notFound.html", http.StatusNotFound, nil)
}
