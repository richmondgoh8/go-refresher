package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	// prevent panics
	r.Use(middleware.Recoverer)

	// Health Endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Fitbank is Alive"))
	})

	log.Println("Listening on port http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", r))
}
