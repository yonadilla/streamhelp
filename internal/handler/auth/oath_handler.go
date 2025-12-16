package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"streamHelper_backend/internal/config"
	service "streamHelper_backend/internal/service/auth"
	"streamHelper_backend/internal/types"
	"streamHelper_backend/internal/utils"
	"time"

	"github.com/gorilla/mux"
	"golang.org/x/oauth2"
)


type Oath2Handler struct {
	Oath2Service *service.OauthService
}

type OauthStore struct {
	User *types.User
	UserProviders *types.UserProviders
}


func NewOathHandler(store *service.OauthService) *Oath2Handler {
	return &Oath2Handler{Oath2Service: store}
}

func (h *Oath2Handler) OathRoutes(router *mux.Router) {
	router.HandleFunc("/login/google", h.oathLogin).Methods("GET")
	router.HandleFunc("/login/google/callback", h.oathCallback).Methods("GET")
	router.HandleFunc("/logout/google/", h.oathCallback).Methods("GET")
}

func (h *Oath2Handler) oathLogin(w http.ResponseWriter, r *http.Request) {
	
	if config.OAuthConfig == nil || config.OAuthConfig.ClientID == "" {
		http.Error(w, "Server Configuration Error: Google ClientId missing", http.StatusInternalServerError)
		fmt.Println("CRITICAL ERROR: OAuthConfig.ClientID is empty. Check config/oauth.go and .env loading.")
		return
	}

	state, err := utils.GeneratedRandomString(16)
	 if err != nil {
        http.Error(w, "Failed to generate state", http.StatusInternalServerError)
        return 
    }

	stateCookies := http.Cookie {
		Name:  "oauth_state",
		Value: state,
		Expires: time.Now().Add(5 * time.Minute),
		HttpOnly: true,
		Secure: false,
		Path: "/",
	}

	http.SetCookie(w, &stateCookies)

	authUrl := config.OAuthConfig.AuthCodeURL(state,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "consent"),
	)
	http.Redirect(w, r, authUrl, http.StatusTemporaryRedirect)
}


func (h *Oath2Handler) oathCallback(w http.ResponseWriter, r *http.Request) {
	receivedState := r.FormValue("state")
	stateCookie, err := r.Cookie("oauth_state")

	http.SetCookie(
		w,
		&http.Cookie{
			Name: "oauth_state",
			Value: "",
			MaxAge: -1,
			SameSite: http.SameSiteLaxMode,
			Path: "/",
		},
	)
		
		 if err != nil || stateCookie.Value == "" || receivedState != stateCookie.Value {
        http.Error(w, "State mismatch or missing. Potential CSRF attack detected. :", http.StatusBadRequest)
        http.SetCookie(w, &http.Cookie{Name: "oauth_state", Value: "", MaxAge: -1, Path: "/"})
        return
    }
	
	code := r.FormValue("code")

	if code == "" {
		http.Redirect(w, r, "http://localhost:5173/login?error=user_denied", http.StatusTemporaryRedirect)
        return
	}

	token , err := config.OAuthConfig.Exchange(context.Background(), code)
	if err != nil {
        http.Error(w, fmt.Sprintf("Failed to exchange token: %v", err), http.StatusInternalServerError)
        return
    }

	oauthClient := config.OAuthConfig.Client(context.Background(), token)
	userInfoResp, err := oauthClient.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	
	if err != nil {
        http.Error(w, fmt.Sprintf("Failed to get user info: %v", err), http.StatusInternalServerError)
        return
    }
    defer userInfoResp.Body.Close()
	var userInfo *types.GoogleUserInfo
	if err := utils.ParseJSON(r, userInfo); err != nil {
		http.Error(w, fmt.Sprintf("Failed to decode user info: %v", err), http.StatusInternalServerError)
        return
	}

	userID, err := h.Oath2Service.LoginWithOath(r.Context(), userInfo)
	if err != nil {
		utils.WriterError(w, http.StatusInternalServerError, err)
		return
	}

	id , err := h.Oath2Service.StoreUserAndToken(context.Background(), token, userInfo, userID)
	cookies := http.Cookie{
		Name:     "session_key",
		Value:    strconv.Itoa(id),
		HttpOnly: true,
		Secure: true,
		SameSite: http.SameSiteLaxMode,
		Path: "/",
	}

	http.SetCookie(w, &cookies)

	http.Redirect(w, r, "http://localhost:5173", http.StatusFound) 
	
}

func (h *Oath2Handler) oathLogout(w http.ResponseWriter, r *http.Request) {
	expiredCookies := http.Cookie {
		Name:     "session_key",
		Value:    "",
		HttpOnly: true,
		Secure: true,
		SameSite: http.SameSiteLaxMode,
		Path: "/",
		MaxAge: -1,
		Expires: time.Unix(0, 0),
	}

	http.SetCookie(w, &expiredCookies)
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Logout berhasil."})
}