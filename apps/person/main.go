package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Person модель с int64 user_cas_id
type Person struct {
	UUID       uuid.UUID `json:"uuid"`
	UserCasID  int64     `json:"user_cas_id"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	MiddleName string    `json:"middle_name"`
	Email      string    `json:"email"`
}

type PersonRepo struct {
	Db *sql.DB
}

func (r *PersonRepo) CreatePerson(p *Person) (*Person, error) {
	newPeson := &Person{}

	query := `
		INSERT INTO persons (uuid, user_cas_id, first_name, last_name, middle_name, email)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING uuid, user_cas_id, first_name, last_name, middle_name, email
	`
	err := r.Db.QueryRow(query, p.UUID, p.UserCasID, p.FirstName, p.LastName, p.MiddleName, p.Email).
		Scan(&newPeson.UUID, &newPeson.UserCasID, &newPeson.FirstName, &newPeson.LastName, &newPeson.MiddleName, &newPeson.Email)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" { // unique_violation
			return nil, errors.New("conflict")
		}
		return nil, err
	}
	return newPeson, nil
}

func (r *PersonRepo) GetPersonByCasID(casID int64) (*Person, error) {
	p := &Person{}
	query := `SELECT uuid, user_cas_id, first_name, last_name, middle_name, email FROM persons WHERE user_cas_id=$1`
	err := r.Db.QueryRow(query, casID).Scan(&p.UUID, &p.UserCasID, &p.FirstName, &p.LastName, &p.MiddleName, &p.Email)
	if err != nil {
		return nil, err
	}
	return p, nil
}

type PersonService struct {
	repo *PersonRepo
}

func (s *PersonService) CreatePerson(p *Person) (*Person, error) {
	p.UUID = uuid.New()
	return s.repo.CreatePerson(p)
}

func (s *PersonService) GetPersonByCasID(casID int64) (*Person, error) {
	return s.repo.GetPersonByCasID(casID)
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	}
}

func createPersonHandler(s *PersonService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p Person
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		createdPerson, err := s.CreatePerson(&p)
		if err != nil {
			if err.Error() == "conflict" {
				http.Error(w, "user_cas_id already exists", http.StatusConflict)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(createdPerson)
	}
}

func getPersonHandler(s *PersonService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		casIDStr := chi.URLParam(r, "user_cas_id")
		casID, err := strconv.ParseInt(casIDStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid user_cas_id", http.StatusBadRequest)
			return
		}

		p, err := s.GetPersonByCasID(casID)
		if err != nil {
			http.Error(w, "person not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	}
}

func main() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := &PersonRepo{Db: db}
	service := &PersonService{repo: repo}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/health", healthHandler())
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/persons", createPersonHandler(service))
		r.Get("/persons/{user_cas_id}", getPersonHandler(service))
	})

	log.Println("Server started on :8082")
	log.Fatal(http.ListenAndServe(":8082", r))
}
