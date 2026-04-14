package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func initDB() {
	// Retrieve connection info from environment variables
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		// Default local database connection string for testing
		// Make sure it matches the Docker command below!
		connStr = "postgres://postgres:mypassword123@localhost:5432/postgres?sslmode=disable"
	}

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to open database connection:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("Successfully connected to database!")
	
	// Create the users table if it does not already exist
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username TEXT UNIQUE,
		password TEXT NOT NULL
	);`
	_, err = DB.Exec(createTableQuery)
	if err != nil {
		log.Fatal("Failed to assure users table exists: ", err)
	}
}
