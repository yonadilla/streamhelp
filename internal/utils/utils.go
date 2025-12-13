package utils

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
)

var	Validate = validator.New()

func ParseJSON(r *http.Request, payload any) error {
	if r.Body == nil {
		return  fmt.Errorf("missing request body")
	}

	return  json.NewDecoder(r.Body).Decode(payload)
}

func WriteJSON (w http.ResponseWriter, status int, v any) error {
	w.Header().Add("Content-Type", "Application/json")
	w.WriteHeader(status)

	return  json.NewEncoder(w).Encode(v)
}

func WriterError (w http.ResponseWriter, status int, err error) {
	WriteJSON(w,status, map[string]string{"error": err.Error()})
}

func GeneratedRandomString(length int) (string, error) {
	bytes := make([]byte, length)

	_, err := rand.Read(bytes)
	if err != nil {
		return  "", nil
	}

	encoded := base64.URLEncoding.EncodeToString(bytes)

	return  encoded, err
}

func ReadSessionCookie(w http.ResponseWriter, r *http.Request) (int, error) {
	sessionCookie, err := r.Cookie("session_key")
	
	if err != nil {
		if err == http.ErrNoCookie {
			return 0, fmt.Errorf("session_key cookie not found: %s", err)
		}
		return 0, fmt.Errorf("error reading cookie: %s", err)
	}

	userIDstr := sessionCookie.Value

	userID, err := strconv.Atoi(userIDstr)
	return userID, nil
}