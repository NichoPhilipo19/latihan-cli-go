package main

import (
	"fmt"
	"net/http"
)

// Middleware untuk menangkap panic
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Tangkap panic dan kirim response error
				fmt.Println("Terjadi panic:", err)
				http.Error(w, "Terjadi kesalahan internal", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Handler biasa
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Handler dipanggil")
	panic("Ups, ada error darurat!") // simulasi panic
	fmt.Fprintln(w, "Halo, dunia!")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", helloHandler)

	// Wrap middleware recovery
	wrappedMux := recoveryMiddleware(mux)

	fmt.Println("Server jalan di :8080")
	http.ListenAndServe(":8080", wrappedMux)
}
