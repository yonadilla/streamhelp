package middleware

import (
	"net/http"

	"github.com/gorilla/handlers"
)

func CorsMiddleware(next http.Handler) http.Handler {
	return  handlers.CORS(
		handlers.AllowedOrigins([]string{"http://localhost:5173"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization", "Accept"}),
		handlers.AllowCredentials(),
	)(next)
	
}
