package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var creds Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// 1. Hashing the password.
	// bcrypt.GenerateFromPassword creates a salted, secure hash of the password.
	// The real password is gone forever once this is done.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Error hashing password", http.StatusInternalServerError)
		return
	}

	// 2. Store in DB.
	// We insert the username and the hashed password into the DB.
	query := "INSERT INTO users (username, password) VALUES ($1, $2)"
	_, err = DB.Exec(query, creds.Username, string(hashedPassword))
	if err != nil {
		// e.g. violates UNIQUE constraint when username exists
		http.Error(w, "Error saving user (username might already exist)", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("User registered successfully\n"))
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var creds Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// 1. Fetch hash from DB.
	var storedHash string
	query := "SELECT password FROM users WHERE username = $1"
	err := DB.QueryRow(query, creds.Username).Scan(&storedHash)
	if err != nil {
		if err == sql.ErrNoRows {
			// Do NOT return "User not found" to prevent user enumeration
			http.Error(w, "Invalid credentials\n", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// 2. Compare.
	// bcrypt internally reads the salt from the storedHash, hashes the provided password
	// with that salt, and securely compares the results. 
	// IT DOES NOT DECRYPT THE STORED HASH.
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(creds.Password))
	if err != nil {
		http.Error(w, "Invalid credentials\n", http.StatusUnauthorized)
		return
	}

	// Match -> Login success
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Login successful\n"))
}
