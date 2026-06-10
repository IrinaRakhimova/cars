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
		TemplateName: "carModels.html",
		ContentData: carModelsData,
	}

	renderTemplates(w, "base.html", http.StatusOK, data)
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
		TemplateName: "car.html",
		ContentData: carData,
	}

	renderTemplates(w, "base.html", http.StatusOK, data)	
}

var templates = template.Must(template.ParseGlob("templates/*.html"))

func renderTemplates(w http.ResponseWriter, tmpl string, statusCode int, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)

	err := templates.ExecuteTemplate(w, tmpl, data)
	if err != nil {
		log.Printf("Error executing template %s: %v\n", tmpl, err)
	}
}