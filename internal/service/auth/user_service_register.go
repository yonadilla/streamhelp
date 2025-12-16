package service

import (
	"context"
	"fmt"
	"streamHelper_backend/internal/types"
)

type AuthService struct {
	Store types.UserStore
}

func NewAuthService (store types.UserStore) *AuthService {
	return &AuthService{Store : store}
}

func (s *AuthService) Register(ctx context.Context, payload types.RegisterUserPayload,) error {

	_ ,err := s.Store.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		return fmt.Errorf("email %s already registered and error is : %s", payload.Email, err)
	}

	password := payload.Password
	fmt.Println("service payload",payload)
	err = s.Store.CreateUser(ctx, &types.User{
		Name: payload.Name,
		Email: payload.Email,
		Password: &password ,
	})

	if err != nil {
	return err
	}
	return  err
}