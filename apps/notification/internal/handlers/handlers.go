package handlers

import (
	"encoding/json"
	"net/http"
	"notification/internal/models"
	"notification/internal/services"
)

type Handlers struct {
	services *services.Services
}

func NewHandlers(s *services.Services) *Handlers {
	return &Handlers{services: s}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func (h *Handlers) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	var req models.Template
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	t, err := h.services.CreateTemplate(r.Context(), req)
	if err != nil {
		if err.Error() == "template exists" {
			http.Error(w, "conflict", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(t)
}

func (h *Handlers) CreateDelivery(w http.ResponseWriter, r *http.Request) {
	var req models.Delivery
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	d, err := h.services.CreateDelivery(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(d)
}
