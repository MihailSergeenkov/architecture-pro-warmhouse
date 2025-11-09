package main

import (
	"crypto/aes"
	"crypto/cipher"
	cr "crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// Environment variable keys
const (
	EnvDBConn           = "DATABASE_URL"
	EnvPersonServiceURL = "PERSON_SERVICE_URL"
	EnvNotificationURL  = "NOTIFICATION_SERVICE_URL"
	EnvJwtKey           = "JWT_KEY"
)

// Database instance
var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("postgres", os.Getenv(EnvDBConn))
	if err != nil {
		log.Fatalf("error connecting to db: %v", err)
	}
	defer db.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/health", healthHandler)
	r.Route("/api/v1/users", func(r chi.Router) {
		r.Post("/register", registerUserHandler)
		r.Post("/signin", signInHandler)
		r.Post("/auth", authHandler)
	})

	http.ListenAndServe(":8084", r)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

type RegisterRequest struct {
	Email      string `json:"email"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	MiddleName string `json:"middle_name"`
}

func registerUserHandler(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	userID, err := insertUser(req.Email)
	if err != nil {
		http.Error(w, `{"error":"db error"}`, http.StatusInternalServerError)
		return
	}

	_, err = callPersonService(userID, req.Email, req.FirstName, req.LastName, req.MiddleName)
	if err != nil {
		http.Error(w, `{"error":"person service error"}`, http.StatusInternalServerError)
		return
	}

	code := randomCode(6)
	ticket := uuid.New().String()
	createdAt := time.Now().UTC()
	expiresAt := createdAt.Add(15 * time.Minute)

	_, err = createSession(userID, code, ticket, createdAt, expiresAt)
	if err != nil {
		http.Error(w, `{"error":"session creation error"}`, http.StatusInternalServerError)
		return
	}

	// Call notification service
	params := map[string]string{"code": code}
	if err := callNotificationService("cas", userID, params); err != nil {
		http.Error(w, `{"error":"notification service error"}`, http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "CAS-TGT",
		Value:    ticket,
		HttpOnly: true,
		Path:     "/",
	})
	w.WriteHeader(http.StatusCreated)
}

func randomCode(length int) string {
	digits := "0123456789"
	sb := strings.Builder{}
	for i := 0; i < length; i++ {
		sb.WriteByte(digits[rand.Intn(len(digits))])
	}
	return sb.String()
}

func insertUser(email string) (int64, error) {
	query := `INSERT INTO users (email, created_at) VALUES ($1, NOW()) RETURNING id`
	var id int64
	err := db.QueryRow(query, email).Scan(&id)
	return id, err
}

func createSession(userID int64, code, ticket string, createdAt, expiresAt time.Time) (int64, error) {
	query := `INSERT INTO sessions (user_id, code, ticket, created_at, expires_at) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var id int64
	err := db.QueryRow(query, userID, code, ticket, createdAt, expiresAt).Scan(&id)
	return id, err
}

type Person struct {
	UserCasID  int64  `json:"user_cas_id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	MiddleName string `json:"middle_name"`
	Email      string `json:"email"`
}

func callPersonService(user_cas_id int64, email, firstName, lastName, middleName string) (int64, error) {
	personServiceURL := os.Getenv(EnvPersonServiceURL)

	// Compose JSON body
	body := Person{
		UserCasID:  user_cas_id,
		Email:      email,
		FirstName:  firstName,
		LastName:   lastName,
		MiddleName: middleName,
	}
	bodyBytes, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", personServiceURL+"/persons", strings.NewReader(string(bodyBytes)))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var respBody struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		return 0, err
	}

	return respBody.ID, nil
}

func callNotificationService(templateName string, userCASID int64, params map[string]string) error {
	notificationServiceURL := os.Getenv(EnvNotificationURL)

	payload := map[string]interface{}{
		"template_name": templateName,
		"user_cas_id":   userCASID,
		"params_values": params,
	}
	payloadBytes, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", notificationServiceURL+"/deliveries", strings.NewReader(string(payloadBytes)))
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

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("notification service returned status %v", resp.Status)
	}
	return nil
}

type SignInRequest struct {
	Email string `json:"email"`
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	var req SignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	userID, err := findUserByEmail(req.Email)
	if err != nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusUnauthorized)
		return
	}

	code := randomCode(6)
	ticket := uuid.New().String()
	createdAt := time.Now().UTC()
	expiresAt := createdAt.Add(15 * time.Minute)

	_, err = createSession(userID, code, ticket, createdAt, expiresAt)
	if err != nil {
		http.Error(w, `{"error":"session creation error"}`, http.StatusInternalServerError)
		return
	}

	// Call notification service
	params := map[string]string{"code": code}
	if err := callNotificationService("cas", userID, params); err != nil {
		http.Error(w, `{"error":"notification service error"}`, http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "CAS-TGT",
		Value:    ticket,
		HttpOnly: true,
		Path:     "/",
	})
	w.WriteHeader(http.StatusOK)
}

func findUserByEmail(email string) (int64, error) {
	query := `SELECT id FROM users WHERE email=$1`
	var id int64
	err := db.QueryRow(query, email).Scan(&id)
	return id, err
}

type AuthRequest struct {
	Code string `json:"code"`
}

func authHandler(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	cookie, err := r.Cookie("CAS-TGT")
	if err != nil {
		http.Error(w, `{"error":"missing CAS-TGT cookie"}`, http.StatusBadRequest)
		return
	}

	session, err := findSessionByTicket(cookie.Value)
	if err != nil {
		http.Error(w, `{"error":"invalid session"}`, http.StatusBadRequest)
		return
	}

	if req.Code != session.Code {
		http.Error(w, `{"error":"invalid code"}`, http.StatusBadRequest)
		return
	}

	authPayload := map[string]interface{}{
		"cas_id":     session.UserID,
		"created_at": time.Now().UTC(),
	}
	payloadBytes, _ := json.Marshal(authPayload)
	v, err := encrypt(payloadBytes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "CAS-AUTH-JWT",
		Value:    v,
		HttpOnly: true,
		Path:     "/",
	})
	w.WriteHeader(http.StatusAccepted)
}

func encrypt(payloadBytes []byte) (string, error) {
	block, err := aes.NewCipher([]byte(os.Getenv(EnvJwtKey)))
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(cr.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := aesGCM.Seal(nonce, nonce, payloadBytes, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

type Session struct {
	ID        int64
	UserID    int64
	Code      string
	Ticket    string
	CreatedAt time.Time
	ExpiresAt time.Time
}

func findSessionByTicket(ticket string) (*Session, error) {
	query := `SELECT id, user_id, code, ticket, created_at, expires_at FROM sessions WHERE ticket=$1`
	session := &Session{}
	err := db.QueryRow(query, ticket).Scan(&session.ID, &session.UserID, &session.Code, &session.Ticket, &session.CreatedAt, &session.ExpiresAt)
	return session, err
}
