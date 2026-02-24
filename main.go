package main 
import (
	"assignment1/handler"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	// Record the service start time (used for uptime/status endpoints)
	start := time.Now()

	// Read the PORT environment variable (used in cloud platforms like Render/Heroku)
	port := os.Getenv("PORT")

	// If PORT is not set, fall back to default port 8080
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	// Create a new HTTP request multiplexer (router)
	mux := http.NewServeMux()

	// Register application routes and pass the service start time
	handler.RegisterRoutes(mux, start)

	// Configure the HTTP server
	server := &http.Server{
		Addr:              ":" + port,        // Server address and port
		Handler:           mux,               // Router handling incoming requests
		ReadHeaderTimeout: 5 * time.Second,   // Maximum time allowed to read request headers
	}

	// Log startup message
	log.Println("Service running on port:", port)

	// Start the HTTP server (log.Fatal stops the program if the server fails)
	log.Fatal(server.ListenAndServe())
}