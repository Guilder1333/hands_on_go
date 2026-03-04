package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-sql-driver/mysql"
)

var db *sql.DB

type Response struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	queryValues := r.URL.Query()
	idParam := queryValues.Get("id")
	if idParam == "" {
		http.Error(w, "id is required", http.StatusInternalServerError)
		return
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "id must be an integer", http.StatusInternalServerError)
		return
	}

	var user Response
	err = db.QueryRow("SELECT id, first_name, last_name FROM users WHERE id = ?", id).
		Scan(&user.ID, &user.FirstName, &user.LastName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "user not found", http.StatusInternalServerError)
			return
		}
		log.Printf("query failed: %v", err)
		http.Error(w, "query failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
		return
	}
}

func main() {
	// Capture connection properties.
	cfg := mysql.NewConfig()
	cfg.User = "root"
	cfg.Passwd = "root"
	cfg.Net = "tcp"
	cfg.Addr = "127.0.0.1:3306"
	cfg.DBName = "hands_on_go"

	// Get a database handle.
	var err error
	db, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	log.Println("Connected to DB")

	http.HandleFunc("/get-user", userHandler)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
