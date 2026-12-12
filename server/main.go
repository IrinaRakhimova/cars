package main

import (
	"fmt"
	"log"
	"net/http"
)

const port = ":8080"
const api = "http://localhost:3000/api"

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
	mux.HandleFunc("GET /{$}", homePageHandler)
	mux.HandleFunc("GET /models", carModelsPageHandler)
	mux.HandleFunc("GET /models/{id}", carPageHandler)
	mux.HandleFunc("GET /models/{id}/request", rentalRequestPageHandler)
	mux.HandleFunc("POST /models/{id}/request", rentalRequestSubmitHandler)
	mux.HandleFunc("GET /compare", comparePageHandler)
	mux.HandleFunc("GET /compare/count", compareCountHandler)
	mux.HandleFunc("POST /compare/{id}", addToCompareHandler)
	mux.HandleFunc("POST /compare/{id}/remove", removeFromCompareHandler)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		renderNotFound(w, r)
	})

	fmt.Println("Server is running at http://localhost" + port)
	err := http.ListenAndServe(port, Recovery(mux))

	if err != nil {
		log.Fatal(err)
	}
}
