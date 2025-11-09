package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/google/uuid"
)

type PersonClient struct {
	url string
}

type Person struct {
	UUID       uuid.UUID `json:"uuid"`
	UserCasID  int64     `json:"user_cas_id"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	MiddleName string    `json:"middle_name"`
	Email      string    `json:"email"`
}

func NewPersonClient() *PersonClient {
	return &PersonClient{url: os.Getenv("PERSON_SERVICE_URL")}
}

func (p *PersonClient) GetEmail(userCasID int64) (string, error) {
	resp, err := http.Get(fmt.Sprintf("%s/persons/%d", p.url, userCasID))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data := &Person{}

	if err := json.NewDecoder(resp.Body).Decode(data); err != nil {
		return "", err
	}
	return data.Email, nil
}
