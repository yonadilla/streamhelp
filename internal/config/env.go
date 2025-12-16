package config

import (
	"os"
	"strconv"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var (
	OAuthConfig *oauth2.Config
)

	

type Config struct {
	DB_ADDRESS					string
	JWTExpirationInSecond 		int64
	JWTSecret 					string
}

func init() {

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	scopeEmail := "https://www.googleapis.com/auth/userinfo.email"
	scopeProfile := "https://www.googleapis.com/auth/userinfo.profile"
    OAuthConfig = &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  "http://localhost:8080/login/google/callback",
        Scopes:       []string{ "openid", scopeEmail, scopeProfile, 
								"https://www.googleapis.com/auth/youtube",
								"https://www.googleapis.com/auth/youtube.channel-memberships.creator",
								"https://www.googleapis.com/auth/youtube.readonly",
								
							},
        Endpoint:     google.Endpoint,
	
    }
}


func LoadConfig() Config {
	return Config{
		DB_ADDRESS:    os.Getenv("DB_ADDRESS"),
		JWTExpirationInSecond:  getEnvAsInt("JWTExpirationInSecond", 3600 * 24 * 7),
		JWTSecret: os.Getenv("JWTSecret"),
	}
}


func getEnvAsInt (key string, fallback int64) int64 {
	if value , ok := os.LookupEnv(key); ok {
		i, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fallback
		}
		return  i
	}

	return fallback
}