package service

import (
	"context"
	"fmt"
	"streamHelper_backend/internal/auth"
	"streamHelper_backend/internal/config"
	"streamHelper_backend/internal/types"
)

func (s *AuthService) Login(ctx context.Context, payload types.LoginUserPayload,) (p *types.User, token string , Z error) {
	fmt.Printf("[DEBUG] GetUserByEmail email passing or not error: %v\n", payload.Email)

	u , err := s.Store.GetUserByEmail(ctx, payload.Email)
	fmt.Println("[DEBUG] user after scan 1 in login:", u)
	if err != nil {
		fmt.Printf("[DEBUG] GetUserByEmail error: %v\n", err)
		return nil,  "", fmt.Errorf("%v\n", err)
	}
	if u.Password == nil {
		return nil, "", fmt.Errorf("akun ini terdaftar melalui penyedia eksternal. Silakan gunakan Google/Facebook untuk masuk")
    }
	if !auth.ComparePassword(*u.Password, []byte(payload.Password)) {
		return nil,  "", fmt.Errorf("not found, invalid email or password")
	}

	secret := []byte(config.LoadConfig().JWTSecret)
	token, err = auth.CreateJWT(secret, u.ID)
	
	if err != nil {
		return nil,  "", fmt.Errorf("not found, invalid email or password")
		
	}

	return u, token , err
}