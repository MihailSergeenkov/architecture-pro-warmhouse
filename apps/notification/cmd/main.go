package main

import (
	"database/sql"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"

	"notification/internal/clients"
	"notification/internal/handlers"
	"notification/internal/repositories"
	"notification/internal/services"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	repo := repositories.NewRepositories(db)
	personCl := clients.NewPersonClient()
	emailCl := clients.NewEmailClient()
	srv := services.NewServices(repo, personCl, emailCl)
	h := handlers.NewHandlers(srv)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/health", h.Health)
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/templates", h.CreateTemplate)
		r.Post("/deliveries", h.CreateDelivery)
	})
	http.ListenAndServe(":8083", r)
}
