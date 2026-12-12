package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
)

var api = "http://localhost:3000/api"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if endpoint := os.Getenv("API_URL"); endpoint != "" {
		api = endpoint
	}
	if dir := os.Getenv("RAILWAY_VOLUME_MOUNT_PATH"); dir != "" {
		ordersFilePath = filepath.Join(dir, "orders.json")
	}
	mux := http.NewServeMux()
	mux.Handle("GET /api/images/", http.StripPrefix("/api/images/", http.FileServer(http.Dir("../api/img"))))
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

	log.Printf("Listening on port %s", port)
	err := http.ListenAndServe(":"+port, Recovery(mux))

	if err != nil {
		log.Fatal(err)
	}
}
