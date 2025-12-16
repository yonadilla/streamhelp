package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	handler "streamHelper_backend/internal/handler/auth"
	"streamHelper_backend/internal/service/auth"
	"streamHelper_backend/internal/types"
	"testing"

	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)



func TestLoginUser(t *testing.T) {
passwordRaw := "123456" 
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(passwordRaw), bcrypt.DefaultCost)

	hashedPasswordStr := string(hashedPassword)
	validUser := &types.User{
		ID: 1,
		Email: "coba@gmail.com",
		Password: &hashedPasswordStr, 
	}
	userStore := &mockUserStore{
		UserToReturn: validUser, 
        ErrorToReturn: nil, 
	}
	
	service := service.NewAuthService(userStore)
	handler := handler.NewHandler(service)

	
	t.Run("Should login success", func(t *testing.T) {
		payload := types.LoginUserPayload{
			Email: "coba@gmail.com",
			Password: "123456",
		}

		marshalled, _ := json.Marshal(payload)
		req, err := http.NewRequest(http.MethodPost, "/login" , bytes.NewBuffer(marshalled))
		if err != nil {
			t.Fatal(err)
		}
		
		rr := httptest.NewRecorder()
		router := mux.NewRouter()

		handler.LoginRoutes(router)
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
			t.Logf("Response Body: %s", rr.Body.String())
		}
	})
}

