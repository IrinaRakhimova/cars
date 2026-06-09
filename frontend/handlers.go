package main

import (
	"net/http"
	"log"
	"html/template"
	"strings"
)


func homeHandler(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseGlob("templates/*.html")
	
	if err != nil {
		return
	}

	carData, _ := fetchCarModels()
	

	err = t.ExecuteTemplate(w, "base", carData)
	if err != nil {
		log.Println(err)
	}
}

func carHandler(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseGlob("templates/*.html")
	
	if err != nil {
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 || pathParts[2] == "" {
		http.NotFound(w, r)
		return
	}

	carID := pathParts[2]


	car, _ := fetchCarById(carID)
	

	err = t.ExecuteTemplate(w, "base", car)
	if err != nil {
		log.Println(err)
	}
}
