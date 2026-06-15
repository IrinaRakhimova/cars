package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
)

func carModelsPageHandler(w http.ResponseWriter, r *http.Request) {
	carModelsData, err := fetchCarModels()
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		ContentData: carModelsData,
	}

	renderTemplates(w, "carModels.html", http.StatusOK, data)
}

func carPageHandler(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 || pathParts[2] == "" {
		http.NotFound(w, r)
		return
	}

	carID := pathParts[2]

	carData, err := fetchCarById(carID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		ContentData: carData,
	}

	renderTemplates(w, "car.html", http.StatusOK, data)	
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
}

func renderTemplates(w http.ResponseWriter, page string, statusCode int, data PageData) {
	tmpl, ok := templates[page]
	if !ok {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(statusCode)

	err := tmpl.ExecuteTemplate(w, "base", data)

	if err != nil {
		log.Println(err)
	}
}