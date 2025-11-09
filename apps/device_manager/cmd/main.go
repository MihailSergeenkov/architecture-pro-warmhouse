package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"device_manager/internal/handlers"
	auth_middleware "device_manager/internal/middleware"
	"device_manager/internal/repositories"
	"device_manager/internal/rmq"
)

func main() {
	dbURI := os.Getenv("DATABASE_URL")
	pool, err := pgxpool.New(context.Background(), dbURI)
	if err != nil {
		log.Fatalf("Unable to connect to DB: %v", err)
	}
	defer pool.Close()

	rmqURI := os.Getenv("RABBITMQ_URI")
	exchange := os.Getenv("RABBITMQ_EXCHANGE")
	rmq, err := rmq.NewRabbitMQClient(rmqURI, exchange)
	if err != nil {
		log.Fatalf("Failed to connect RabbitMQ: %v", err)
	}
	defer rmq.Close()

	repo := repositories.NewRepository(pool)

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/health", handlers.HealthHandler)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(auth_middleware.AuthMiddleware())

		r.Get("/user", handlers.UserHandler(repo))
		r.Post("/houses", handlers.CreateHouseHandler(repo))
		r.Get("/houses", handlers.ListHousesHandler(repo))
		r.Post("/device_types", handlers.CreateDeviceTypeHandler(repo))
		r.Post("/devices", handlers.CreateDeviceHandler(repo))
		r.Get("/devices", handlers.ListDevicesHandler(repo))
		r.Post("/devices/{device_id}/action", handlers.DeviceActionHandler(repo, rmq))
	})

	addr := ":8086"
	fmt.Println("Starting server at", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
