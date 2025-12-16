package service

import (
	"context"
	"fmt"
	"streamHelper_backend/internal/types"

	"golang.org/x/oauth2"
)

type OauthService struct {
	Oath2Store types.UserStoreProviders

}

func NewOath2Service(store types.UserStoreProviders ) *OauthService {
	return &OauthService{Oath2Store: store}
}

func (s *OauthService) LoginWithOath(ctx context.Context, payload *types.GoogleUserInfo) (int, error) {

	userID, err := s.Oath2Store.GetOrCreateCoreUser(ctx,payload)

	if err != nil {
		return 0, fmt.Errorf("failed create user %v", err)
	}
	return userID , nil
}

func (s *OauthService) StoreUserAndToken(ctx context.Context, token *oauth2.Token, userInfo *types.GoogleUserInfo, coreUserId int) (int, error) {

	userProviders := types.UserProviders{
		UserID: coreUserId,
		ProvidersName: "google",
		ProvidersUserID: userInfo.ID ,
		RefreshToken: token.RefreshToken,
		AccessTokenExpired: token.Expiry,
	}

	id, err := s.Oath2Store.UpsertProviderToken(ctx, userProviders)
	if err != nil {
		return 0, fmt.Errorf("failed to update provider data: %v", err)
	}

	return id, err
}


