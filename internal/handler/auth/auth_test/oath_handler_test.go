package handler_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	handler "streamHelper_backend/internal/handler/auth"
	"streamHelper_backend/internal/service/auth"
	"streamHelper_backend/internal/types"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"google.golang.org/api/youtube/v3"
)

type mockUserOathStore struct {
	FailLogin bool
}

func TestLoginOath(t *testing.T) {

	userOathStore := &mockUserOathStore{
		FailLogin: false,
	}
	service := service.NewOath2Service(userOathStore)
	handler := handler.NewOathHandler(service)
	router := mux.NewRouter()
		handler.OathRoutes(router)
		
	t.Run("should return Bad Request when gothic.CompleteUserAuth fails", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/login/google/callback", nil)
		rr := httptest.NewRecorder()
        router.ServeHTTP(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status code %d, go %d, Response Body: %s", http.StatusOK, rr.Code, rr.Body.String())
		}
	
	})

	t.Run("should correctly set session cookie on valid userID", func(t *testing.T) {
		expectedUserID := 123

		mockUserOath := types.GoogleUserInfo{
			Name: "coba",
            Email: "coba@gmail.com",
        }

		userID, err := handler.Oath2Service.LoginWithOath(context.Background(), &mockUserOath)
        if err != nil {
            t.Fatalf("Service LoginWithOath failed unexpectedly: %v", err)
        }

		rr := httptest.NewRecorder()
		cookies := http.Cookie{
            Name:     "session_key",
            Value:    strconv.Itoa(userID),
            HttpOnly: true,
            Secure:   true, 
            SameSite: http.SameSiteLaxMode,
            Path:     "/",
        }
        http.SetCookie(rr, &cookies)
        
        cookiesHeader := rr.Header().Get("Set-Cookie")
        if cookiesHeader == "" {
            t.Fatalf("Expected Set-Cookie header, got none.")
        }
        
        expectedCookie := fmt.Sprintf("session_key=%d", expectedUserID)
        if !strings.Contains(cookiesHeader, expectedCookie) {
            t.Errorf("Expected cookie '%s' containing '%s', got %s", "session_key", expectedCookie, cookiesHeader)
        }

        if rr.Code != http.StatusOK {
            t.Errorf("Expected status code %d, got %d", http.StatusOK, rr.Code)
        }
	})
}





func (t *mockUserOathStore) UpsertProviderToken(ctx context.Context, user types.UserProviders) (int, error){
	return 0,nil
}

func (t *mockUserOathStore) GetUserTokenDataByID(ctx context.Context, id int) (*types.UserProviders, error) {
	return nil, nil
}


func (m *mockUserOathStore) GetOrCreateCoreUser(ctx context.Context, payload *types.GoogleUserInfo) (int, error) {
    return 123, nil 
}

func (t *mockUserOathStore)  LoginWithOath(ctx context.Context, payload *types.GoogleUserInfo) (int, error) {
	return 0, nil
}

func (t *mockUserOathStore) GetYouTubeChannelInfo(ctx context.Context, userID int) (*youtube.Channel, error) {
	return nil, nil
}

func (t *mockUserOathStore) GetYouTubeClient(ctx context.Context, userID int) (*http.Client, error) {
	return nil,nil
}

