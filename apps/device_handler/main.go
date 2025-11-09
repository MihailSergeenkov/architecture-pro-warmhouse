package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/streadway/amqp"
)

type TelemetryData struct {
	DeviceID int     `json:"device_id"`
	Type     string  `json:"type"`
	Value    float64 `json:"value"`
}

func callTelemetryService(deviceID int, actionType string, actionValue float64) error {
	telemetryServiceURL := os.Getenv("TELEMETRY_SERVICE_URL")

	payload := TelemetryData{
		DeviceID: deviceID,
		Type:     actionType,
		Value:    actionValue,
	}
	payloadBytes, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", telemetryServiceURL+"/data", strings.NewReader(string(payloadBytes)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("notification service returned status %v", resp.Status)
	}
	return nil
}

func main() {
	rabbitURL := os.Getenv("RABBITMQ_URI")
	exchange := os.Getenv("RABBITMQ_EXCHANGE")

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	defer ch.Close()

	err = ch.ExchangeDeclare(
		exchange, // name
		"topic",  // type
		true,     // durable
		false,    // auto-deleted
		false,    // internal
		false,    // no wait
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare exchange: %v", err)
	}

	q, err := ch.QueueDeclare(
		"device_handler", // name
		false,            // durable
		true,             // delete when unused
		true,             // exclusive
		false,            // no-wait
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	err = ch.QueueBind(
		q.Name,
		"device.action",
		exchange,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to bind queue: %v", err)
	}

	msgs, err := ch.Consume(
		q.Name,
		"",
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	go func() {
		for d := range msgs {
			type Device struct {
				ID int `json:"id"`
			}
			var msg struct {
				Device Device  `json:"device"`
				Type   string  `json:"action"`
				Value  float64 `json:"value"`
			}
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				log.Printf("Failed to unmarshal message: %v", err)
				continue
			}

			log.Printf("Processing message: %+v", msg)

			// Тут вызываем устройства по какой-то логике, в сервис телеметрии должны записать ответ от устройства

			if err := callTelemetryService(msg.Device.ID, msg.Type, msg.Value); err != nil {
				log.Printf("Failed to create telemetry: %v", err)
			}
		}
	}()

	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Println("Starting server on :8087")
	http.ListenAndServe(":8087", r)
}
