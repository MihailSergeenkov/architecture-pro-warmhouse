package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type SensorsClient struct {
	url string
}

type Sensor struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Location    string    `json:"location"`
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Status      string    `json:"status"`
	LastUpdated time.Time `json:"last_updated"`
	CreatedAt   time.Time `json:"created_at"`
}

func NewSensorsClient() *SensorsClient {
	return &SensorsClient{url: os.Getenv("SENSORS_API_URL")}
}

func (p *SensorsClient) GetSensor(sensorID int) (*Sensor, error) {
	resp, err := http.Get(fmt.Sprintf("%s/sensors/%d", p.url, sensorID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data := &Sensor{}

	if err := json.NewDecoder(resp.Body).Decode(data); err != nil {
		return nil, err
	}

	return data, nil
}
