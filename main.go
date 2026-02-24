package main

import (
	"assignment1/handler"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	start := time.Now()

	port := os.Getenv("PORT")
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, start)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Service running on port:", port)
	log.Fatal(server.ListenAndServe())
}