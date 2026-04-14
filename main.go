package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Initialize database connection
	initDB()

	// Register endpoints
	http.HandleFunc("/register", RegisterHandler)
	http.HandleFunc("/login", LoginHandler)

	fmt.Println("Server is running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
