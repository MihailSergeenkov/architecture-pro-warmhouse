package clients

import (
	"fmt"
	"log"
	"math/rand"
	"os"
)

type EmailClient struct {
	url string
}

func NewEmailClient() *EmailClient {
	return &EmailClient{url: os.Getenv("EMAIL_PROVIDER_URL")}
}

func (e *EmailClient) SendEmail(email string, messageText string) (string, error) {
	log.Printf("Sending message to %s: %s", email, messageText)
	// Заглушка: возвращаем рандомный external_id
	return fmt.Sprintf("extid-%d", rand.Int()), nil
}
