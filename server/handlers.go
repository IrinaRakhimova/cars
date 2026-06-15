package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
	"bytes"
)

func homePageHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplates(w, "index.html", http.StatusOK, nil)
}

func carModelsPageHandler(w http.ResponseWriter, r *http.Request) {
	carModelsData, err := fetchCarModels()
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	renderTemplates(w, "carModels.html", http.StatusOK, carModelsData)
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

	renderTemplates(w, "car.html", http.StatusOK, carData)	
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
}

func renderTemplates(w http.ResponseWriter, page string, statusCode int, data any) {
	tmpl, ok := templates[page]
	if !ok {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer

	err := tmpl.ExecuteTemplate(&buf, "base", data)

	if err != nil {
		log.Println("TEMPLATE RENDERING ERROR:", err) 
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
	}
	
	w.WriteHeader(statusCode)
	buf.WriteTo(w)
}