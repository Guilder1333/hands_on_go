package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
)

type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

var db *sql.DB

func main() {
	var err error
	// Connect to MySQL database
	dsn := "dockeruser:dockerpass@tcp(localhost:3306)/hands_on_go"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test the connection
	err = db.Ping()
	if err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Successfully connected to MySQL database")

	// Register the handler for /get-user endpoint
	http.HandleFunc("/get-user", getUserHandler)

	// Start the HTTP server on port 8080
	log.Println("Starting HTTP server on port 8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
	// Get the id query parameter
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Convert id to integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Query the database for the user
	var user User
	query := "SELECT id, first_name, last_name FROM users WHERE id = ?"
	err = db.QueryRow(query, id).Scan(&user.ID, &user.FirstName, &user.LastName)
	if err != nil {
		// Return 500 for any error (including no rows found)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Set content type and return JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}
