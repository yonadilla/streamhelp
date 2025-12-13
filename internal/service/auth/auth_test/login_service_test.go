package service_test

import (
	"context"
	"streamHelper_backend/internal/repository"
	service "streamHelper_backend/internal/service/auth"
	"streamHelper_backend/internal/types"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestLogin(t *testing.T) {

    clearTable(testDB)
    defer clearTable(testDB)

    authStore := repository.NewStore(testDB)

    hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("1234567"), bcrypt.DefaultCost)
    hashedPasswordStr := string(hashedPassword)
    userToCreate := types.User{
        Name:     "Coba User",
        Email:    "coba@gmail.com",
        Password: &hashedPasswordStr,
    }
    _ = authStore.CreateUser(context.Background(), &userToCreate)

    t.Run("Should success login", func(t *testing.T) {

        service := service.NewAuthService(authStore)

        payload := types.LoginUserPayload{
            Email: "coba@gmail.com",
            Password: "1234567",
        }

        user, token, err := service.Login(context.Background(), payload)
        if err != nil {
            t.Fatalf("Login gagal padahal harusnya berhasil: %v", err)
        }

        t.Logf("Login berhasil, user: %+v, token: %s", user, token)
    })
}
