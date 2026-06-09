package main

import (
	"net/http"
	"log"
	"html/template"
)


func home(w http.ResponseWriter, r *http.Request) {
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
