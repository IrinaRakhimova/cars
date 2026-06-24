package main 

import (
	"fmt"
	"net/http"
	"log"
)

const port = ":8080"
const api = "http://localhost:3000/api"

func main() {
	http.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
	http.HandleFunc("GET /{$}", homePageHandler)
	http.HandleFunc("GET /models", carModelsPageHandler)
	http.HandleFunc("GET /models/{id}", carPageHandler)
	
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		renderNotFound(w)
	})

	fmt.Println("Server is running at http://localhost" + port )
	err := http.ListenAndServe(port, nil)

	if err != nil {
		log.Fatal(err)
	}
}
