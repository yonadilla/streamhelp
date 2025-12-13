package types

import (
	"context"
	"time"

	"google.golang.org/api/youtube/v3"
)

type UserStore interface {
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserById(ctx context.Context, id int) (*User, error)
	CreateUser(ctx context.Context, user *User) error
}

type UserStoreProviders interface {
	UpsertProviderToken(ctx context.Context, user UserProviders) (int, error)
	GetUserTokenDataByID(ctx context.Context, id int) (*UserProviders, error)
	GetOrCreateCoreUser(ctx context.Context, payload *GoogleUserInfo) (int, error)
}

type YoutubeApi interface {
	GetChannelInfo(ctx context.Context, userId int) (*youtube.Channel, error)
}

type User struct {
	ID        			int    		`json:"user_id"`
	Name  				string 		`json:"name"`
	Email     			string 		`json:"email"`
	Password  			*string 	`json:"password,omitempty"`
	Picture				*string 	`json:"picture,omitempty"`
	UpdateAt			time.Time	`json:"update_at"`
	CreatedAt 			time.Time 	`json:"created_at"`
}

type UserProviders struct {
	UserID				int			`json:"user_id"`
	ProvidersName		string		`json:"providers_name"`
	ProvidersUserID		string		`json:"providers_user_id"`
	RefreshToken		string		`json:"refresh_token"`
	UpdateAt			time.Time	`json:"update_at"`
	AccessTokenExpired	time.Time	`json:"access_token_expired"`
}

type RegisterUserPayload struct {
	Name 	 string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=3,max=130"`
}

type LoginUserPayload struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type GoogleUserInfo struct {
    ID         string `json:"id"`
    Email      string `json:"email"`
    Name       string `json:"name"`
    Picture    string `json:"picture"`
}
