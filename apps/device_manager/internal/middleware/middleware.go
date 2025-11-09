package middleware

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type key string

const CtxKeyCasID key = "cas_id"

func decrypt(encrypted string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher([]byte(os.Getenv("JWT_KEY")))
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plainText, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	return plainText, nil
}

func AuthMiddleware() func(http.Handler) http.Handler {
	casURL := os.Getenv("CAS_AUTH_URL")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("CAS-AUTH-JWT")
			if err != nil {
				w.Header().Set("Location", casURL)
				w.WriteHeader(http.StatusFound)
				return
			}

			b, err := decrypt(cookie.Value)
			if err != nil {
				w.Header().Set("Location", casURL)
				w.WriteHeader(http.StatusFound)
				return
			}

			d := struct {
				CasID     int       `json:"cas_id"`
				CreatedAt time.Time `json:"created_at"`
			}{}
			err = json.Unmarshal(b, &d)
			if err != nil {
				w.Header().Set("Location", casURL)
				w.WriteHeader(http.StatusFound)
				return
			}

			ctx := context.WithValue(r.Context(), CtxKeyCasID, d.CasID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
