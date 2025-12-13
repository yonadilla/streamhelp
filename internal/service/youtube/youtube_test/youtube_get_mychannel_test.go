package youtubetest_test

import (
	"context"
	"streamHelper_backend/internal/types"
	"testing"
	"time"
)

type mockStore struct{
	userTokenData *types.User
	Error			error
}

func (m *mockStore) GetUserTokenDataByID(ctx context.Context, userId int) (*types.User, error ) {
	return m.userTokenData, m.Error
}

func (m *mockStore) GetUserByEmail(ctx context.Context, email string) (*types.User, error) { return nil, nil }
func (m *mockStore) GetUserById(ctx context.Context, id int) (*types.User, error)         { return nil, nil }
func (m *mockStore) CreateUser(ctx context.Context, user *types.User) error              { return nil }
func (m *mockStore) UpdateUserRefreshToken(ctx context.Context, id int, refreshToken string, expiry time.Time) error {
	return nil
}

func TestGetMyChannel(t *testing.T) {



}