package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

// User struct
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Response struct standar
type Response struct {
	Status  string      `json:"status"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

// Middleware untuk menangkap panic dan logging
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Println("Panic terjadi:", err)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{
					Status:  "error",
					Message: "Terjadi kesalahan internal",
				})
			}
		}()
		log.Printf("Request: %s %s\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// Generate dummy users
func generateUsers() []User {
	users := make([]User, 1000)
	for i := 0; i < 1000; i++ {
		users[i] = User{
			ID:   i + 1,
			Name: fmt.Sprintf("User %d", i+1),
		}
	}
	return users
}

// Handler dengan pagination
func usersHandler(users []User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Panic simulasi
		if r.URL.Query().Get("panic") == "true" {
			panic("Simulasi panic di /users")
		}

		// Pagination
		page, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil || page < 1 {
			page = 1
		}
		limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil || limit < 1 {
			limit = 20 // default limit kecil supaya browser cepat
		}

		start := (page - 1) * limit
		end := start + limit
		if start > len(users) {
			start = len(users)
		}
		if end > len(users) {
			end = len(users)
		}

		pagedUsers := users[start:end]

		// Response JSON
		resp := Response{
			Status: "success",
			Data: map[string]interface{}{
				"page":  page,
				"limit": limit,
				"total": len(users),
				"users": pagedUsers,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)

		log.Printf("Response: page=%d, limit=%d, returned=%d users\n", page, limit, len(pagedUsers))
	}
}

func main() {
	users := generateUsers()

	mux := http.NewServeMux()
	mux.HandleFunc("/users", usersHandler(users))

	wrappedMux := recoveryMiddleware(mux)

	fmt.Println("Server jalan di :8080")
	log.Fatal(http.ListenAndServe(":8080", wrappedMux))
}
