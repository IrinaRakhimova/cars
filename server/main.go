package main

import (
	"context"
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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
	useMCP := flag.Bool("mcp", false, "serve MCP over stdin and stdout")
	flag.Parse()
	if url := os.Getenv("REDIS_URL"); url != "" {
		client, err := openRedis(url)
		if err != nil {
			log.Fatal("Invalid REDIS_URL configuration")
		}
		catalogueRedis = client
		defer client.Close()
		// Keep the website's in-process snapshot short when sharing Redis.
		globalCache.CacheTTL = 15 * time.Second
	}
	if *useMCP {
		if err := newMCPServer().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatal(err)
		}
		return
	}
	if dir := os.Getenv("RAILWAY_VOLUME_MOUNT_PATH"); dir != "" {
		ordersFilePath = filepath.Join(dir, "orders.json")
	}
	shell = template.Must(template.ParseFiles("templates/base.html"))
	mux := http.NewServeMux()
	mux.Handle("GET /api/images/", http.StripPrefix("/api/images/", http.FileServer(http.Dir("../api/img"))))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
	mux.HandleFunc("POST /api/chat", chatHandler)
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
