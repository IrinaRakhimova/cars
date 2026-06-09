package main 

import (
	"fmt"
	"net/http"
	"log"
)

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
