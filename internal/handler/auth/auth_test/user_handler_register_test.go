package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	handler "streamHelper_backend/internal/handler/auth"
	"streamHelper_backend/internal/service/auth"
	"streamHelper_backend/internal/types"
	"testing"

	"github.com/gorilla/mux"
)

type mockUserStore struct {
    UserToReturn *types.User 
    ErrorToReturn error
}

func TestUserServiceHand(t *testing.T) {
	userStore := &mockUserStore{}
	service := service.NewAuthService(userStore)
	handler := handler.NewHandler(service)

	t.Run("should fail if user payload invalid", func(t *testing.T) {
		payload := types.RegisterUserPayload{
			Name: "user",
			Email: "invalid",
			Password: "123",
		}

		marshalled, _ := json.Marshal(payload)
		req, err := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(marshalled))

		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := mux.NewRouter()

		handler.RegisterRoutes(router)
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status code %d, got %d", http.StatusBadRequest, rr.Code)
		}
	})

	t.Run("should correctly register user", func(t *testing.T) {
		payload := types.RegisterUserPayload{
			Name: "user",
			Email: "cob222@gmail.com",
			Password: "strongpassword123",
		}

		marshalled, _ := json.Marshal(payload)
		req, err := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(marshalled))

		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := mux.NewRouter()

		req.Header.Set("Content-Type", "application/json")
		handler.RegisterRoutes(router)
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status code %d, got %d", http.StatusCreated, rr.Code)
			t.Logf("Response Body: %s", rr.Body.String())
		}
	})
}
 
func (m *mockUserStore) GetUserByEmail(ctx context.Context, email string) (*types.User, error) {
	return nil , nil
}

func (m *mockUserStore) GetUserById(ctx context.Context, id int) (*types.User, error) {
	return nil, nil
}

func (m *mockUserStore) GetUserTokenDataByID(ctx context.Context, id int) (*types.User, error) {
	return nil, fmt.Errorf("token data not found")
}

func (m *mockUserStore) CreateUser(ctx context.Context, user *types.User) error {
	return nil
}
