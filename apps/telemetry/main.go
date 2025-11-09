package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type Data struct {
	UUID     string  `json:"uuid"`
	DeviceID int     `json:"device_id"`
	Type     string  `json:"type"`
	Value    float64 `json:"value"`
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

	repo := NewDataRepository(db)
	svc := NewDataService(repo)
	h := NewHandler(svc)

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/health", h.Health)
	r.Route("/api/v1/data", func(r chi.Router) {
		r.Post("/", h.CreateData)
		r.Get("/", h.GetDataByDeviceID)
	})

	log.Println("Server started: 8085")
	http.ListenAndServe(":8085", r)
}

type Handler struct {
	svc *DataService
}

func NewHandler(svc *DataService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func (h *Handler) CreateData(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DeviceID int64   `json:"device_id"`
		Type     string  `json:"type"`
		Value    float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}

	err := h.svc.CreateData(req.DeviceID, req.Type, req.Value)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) GetDataByDeviceID(w http.ResponseWriter, r *http.Request) {
	deviceIDStr := r.URL.Query().Get("device_id")
	deviceID, err := strconv.Atoi(deviceIDStr)
	if err != nil {
		http.Error(w, "invalid device_id", http.StatusBadRequest)
		return
	}
	res, err := h.svc.GetDataByDeviceID(int64(deviceID))
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

type DataService struct {
	repo *DataRepository
}

func NewDataService(repo *DataRepository) *DataService {
	return &DataService{repo: repo}
}

func (s *DataService) CreateData(deviceID int64, typeStr string, value float64) error {
	return s.repo.CreateData(deviceID, typeStr, value)
}

func (s *DataService) GetDataByDeviceID(deviceID int64) ([]Data, error) {
	return s.repo.GetDataByDeviceID(deviceID)
}

type DataRepository struct {
	db *sql.DB
}

func NewDataRepository(db *sql.DB) *DataRepository {
	return &DataRepository{db: db}
}

func (r *DataRepository) CreateData(deviceID int64, typeStr string, value float64) error {
	id := uuid.New().String()
	_, err := r.db.Exec(`INSERT INTO data (uuid, device_id, type, value) VALUES ($1, $2, $3, $4)`, id, deviceID, typeStr, value)
	return err
}

func (r *DataRepository) GetDataByDeviceID(deviceID int64) ([]Data, error) {
	rows, err := r.db.Query(`SELECT uuid, device_id, type, value FROM data WHERE device_id=$1`, deviceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Data
	for rows.Next() {
		var d Data
		if err := rows.Scan(&d.UUID, &d.DeviceID, &d.Type, &d.Value); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, nil
}
