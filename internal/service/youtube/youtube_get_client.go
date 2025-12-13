package youtube

import (
	"context"
	"fmt"
	"net/http"
	"streamHelper_backend/internal/config"
	"streamHelper_backend/internal/types"
	"golang.org/x/oauth2"
)

type YoutubeService struct {
	Oauth2Store types.UserStoreProviders
}

func NewYoutubeService(store types.UserStoreProviders) *YoutubeService{
	return &YoutubeService{Oauth2Store: store}
}

func (s *YoutubeService) GetYouTubeClient(ctx context.Context, userID int) (*http.Client, error) {

	user, err := s.Oauth2Store.GetUserTokenDataByID(ctx, userID)

	if err != nil {
		return nil, fmt.Errorf("layanan otentikasi gagal mengambil data token pengguna: %v", err)
	}

	token := &oauth2.Token{
		RefreshToken: user.RefreshToken,
		Expiry:       user.AccessTokenExpired,
	}

	refreshToken := config.OAuthConfig.Client(ctx, token)
	return refreshToken, nil
}