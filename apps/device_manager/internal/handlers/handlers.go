package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"device_manager/internal/clients"
	"device_manager/internal/middleware"
	"device_manager/internal/models"
	"device_manager/internal/repositories"
	"device_manager/internal/rmq"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func UserHandler(repo *repositories.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		casID := r.Context().Value(middleware.CtxKeyCasID).(int)
		pc := clients.NewPersonClient()
		user, err := pc.GetPerson(casID)
		if err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		if _, err := repo.SaveUser(casID); err != nil {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)
	}
}

func CreateHouseHandler(repo *repositories.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		casID := r.Context().Value(middleware.CtxKeyCasID).(int)
		house, err := repo.InsertHouse(models.House{Name: input.Name, UserCasID: casID})
		if err != nil {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(house)
	}
}

func ListHousesHandler(repo *repositories.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		casID := r.Context().Value(middleware.CtxKeyCasID).(int)
		houses, err := repo.ListHousesByUserCasID(casID)
		if err != nil {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(houses)
	}
}

func CreateDeviceTypeHandler(repo *repositories.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Name           string   `json:"name"`
			Legacy         bool     `json:"legacy"`
			TelemetryTypes []string `json:"telemetry_types"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		dt, err := repo.InsertDeviceType(models.DeviceType{
			Name:           input.Name,
			Legacy:         input.Legacy,
			TelemetryTypes: input.TelemetryTypes,
		})
		if err != nil {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(dt)
	}
}

func CreateDeviceHandler(repo *repositories.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Name         string `json:"name"`
			SerialNumber string `json:"serial_number"`
			HouseID      int    `json:"house_id"`
			TypeID       int    `json:"type_id"`
			Active       bool   `json:"active"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		d, err := repo.InsertDevice(models.Device{
			Name:         input.Name,
			SerialNumber: input.SerialNumber,
			HouseID:      input.HouseID,
			TypeID:       input.TypeID,
			Active:       input.Active,
		})
		if err != nil {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(d)
	}
}

func ListDevicesHandler(repo *repositories.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		casID := r.Context().Value(middleware.CtxKeyCasID).(int)
		devices, err := repo.GetDevicesByUserCasID(casID)
		if err != nil {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
		sc := clients.NewSensorsClient()
		tc := clients.NewTelemetryClient()

		for i, dev := range devices {
			dt, err := repo.GetDeviceTypeByID(dev.TypeID)
			if err == nil {
				if dt.Legacy {
					sensorID, _ := strconv.Atoi(dev.SerialNumber)
					t, _ := sc.GetSensor(sensorID)
					devices[i].Telemetry = t
				} else {
					t, _ := tc.GetData(dev.ID)
					devices[i].Telemetry = t
				}
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(devices)
	}
}

func DeviceActionHandler(repo *repositories.Repository, rmq *rmq.RabbitMQClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		deviceIDStr := chi.URLParam(r, "device_id")
		deviceID, err := strconv.Atoi(deviceIDStr)
		if err != nil {
			http.Error(w, "Bad device_id", http.StatusBadRequest)
			return
		}
		var input struct {
			Action string  `json:"action"`
			Value  float64 `json:"value"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		device, err := repo.GetDeviceByID(deviceID)
		if err != nil {
			http.Error(w, "Device not found", http.StatusNotFound)
			return
		}
		dType, err := repo.GetDeviceTypeByID(device.TypeID)
		if err != nil {
			http.Error(w, "Device type not found", http.StatusInternalServerError)
			return
		}
		// проверка action на вхождение в dType.TelemetryTypes
		validAction := false
		for _, a := range dType.TelemetryTypes {
			if a == input.Action {
				validAction = true
				break
			}
		}
		if !validAction {
			http.Error(w, "Invalid action", http.StatusBadRequest)
			return
		}
		house, err := repo.GetHouseByID(device.HouseID)
		if err != nil {
			http.Error(w, "House not found", http.StatusInternalServerError)
			return
		}
		casID := r.Context().Value(middleware.CtxKeyCasID).(int)

		// Формируем сообщение для RabbitMQ
		msg := map[string]interface{}{
			"device":      device,
			"device_type": dType,
			"house":       house,
			"user_cas_id": casID,
			"action":      input.Action,
			"value":       input.Value,
		}
		body, _ := json.Marshal(msg)
		if err := rmq.Publish("device.action", body); err != nil {
			http.Error(w, "Failed to publish action", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}
}
