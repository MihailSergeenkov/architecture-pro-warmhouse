package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type TelemetryClient struct {
	url string
}

type TelemetryData struct {
	UUID     string  `json:"uuid"`
	DeviceID int     `json:"device_id"`
	Type     string  `json:"type"`
	Value    float64 `json:"value"`
}

func NewTelemetryClient() *TelemetryClient {
	return &TelemetryClient{url: os.Getenv("TELEMETRY_SERVICE_URL")}
}

func (p *TelemetryClient) GetData(deviceID int) ([]TelemetryData, error) {
	resp, err := http.Get(fmt.Sprintf("%s/data?device_id=%d", p.url, deviceID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data := []TelemetryData{}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return data, nil
}
