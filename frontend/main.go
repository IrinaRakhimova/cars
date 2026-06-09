package main 

import (
	"fmt"
	"net/http"
	"log"
	"html/template"
	"encoding/json"
	
)

type Model struct {
	ID int `json:"id"`
    Name string `json:"name"`
    ManufacturerId int `json:"manufacturerId"`
    CategoryId int `json:"categoryId"`
    Year int `json:"year"`
    Specifications Specifications `json:"specifications"`
    Image string `json:"image"`
}

type Specifications struct {
	Engine string `json:"specifications.engine"`
    Horsepower int `json:"specifications.horsepower"`
    Transmission string `json:"specifications.transmission"`
    Drivetrain string `json:"specifications.drivetrain"`
}

const port = ":8080"
const api = "http://localhost:3000/api"

func main() {
	http.HandleFunc("/", home)

	fmt.Println("Server is running at http://localhost" + port )

	err := http.ListenAndServe(port, nil)

	if err != nil {
		log.Fatal(err)
	}

}

func home(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("templates/index.html")
	
	if err != nil {
		return
	}

	carData, _ := fetchCarModels()
	

	err = t.Execute(w, carData)
	if err != nil {
		log.Println(err)
	}
}

func fetchCarModels() ([]Model, error) {
	resp, err := http.Get(api + "/models")
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}
	// Ensure the response body is closed when the function finishes
	defer resp.Body.Close()

	var models []Model

	err = json.NewDecoder(resp.Body).Decode(&models)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	return models, nil

}