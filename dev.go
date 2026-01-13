package main

import (
	handler "buildstatus/api"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/api/projects", handler.Handler)

	log.Println("Server starting at http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
