
package main

import (
	"fmt"
	"log"
	"net/http"

	"chat-app/config"
)

func main() {

	// Connect to MongoDB
	err := config.ConnectMongoDB()
	if err != nil {
		log.Fatal(err)
	}

	// Connect to Redis
	err = config.ConnectRedis()
	if err != nil {
		log.Fatal(err)
	}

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
