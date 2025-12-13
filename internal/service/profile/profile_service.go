package profile

import (
	"context"
	"fmt"
	"streamHelper_backend/internal/types"
)

type ProfileService struct {
	Store types.UserStore
}

func NewProfileService(store types.UserStore) *ProfileService{
	return &ProfileService{Store: store}
}

func (s *ProfileService) GetProfileUser(ctx context.Context, id int) (*types.User, error) {
	user , err := s.Store.GetUserById(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("User not found : %s", err)
	}

	return user, err
}