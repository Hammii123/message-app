package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"chat-app/config"
	"chat-app/database"
	"chat-app/routes"
)

func main() {

	// Load environment variables
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
	}

	// Connect to MongoDB
	err = config.ConnectMongoDB()
	if err != nil {
		log.Fatal(err)
	}

	// Initialize MongoDB database
	err = database.InitDatabase()
	if err != nil {
		log.Fatal(err)
	}

	// Connect to Redis
	err = config.ConnectRedis()
	if err != nil {
		log.Fatal(err)
	}

	// Register authentication routes
	routes.AuthRoutes()

	// Home route
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Real-Time Chat API is running!")
	})

	// Start HTTP server
	fmt.Println("Server is running on port 8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
