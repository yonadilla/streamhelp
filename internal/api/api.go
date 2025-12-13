package api

import (
	"log"
	"net/http"
	handlerAuth "streamHelper_backend/internal/handler/auth"
	HandleProfile "streamHelper_backend/internal/handler/profile"
	"streamHelper_backend/internal/middleware"
	"streamHelper_backend/internal/repository"
	serviceProfile "streamHelper_backend/internal/service/profile"
	serviceAuth "streamHelper_backend/internal/service/auth"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

type APIServer struct {
	addr string
	db *pgxpool.Pool
}

func NewAPIServer ( addr string, db *pgxpool.Pool ) *APIServer{
	return &APIServer {
		addr: addr,
		db: db,
	}
}

func (s *APIServer) Run() error {
	router := mux.NewRouter()
	subrouter := router.PathPrefix("/api/v1").Subrouter()
	
	store := repository.NewStore(s.db)
	serviceUser := serviceAuth.NewAuthService(store)
	serviceOath := serviceAuth.NewOath2Service(store)
	serviceProfile := serviceProfile.NewProfileService(store)
	profileHandler := HandleProfile.NewProfileHandler(serviceProfile)
	userHandler := handlerAuth.NewHandler(serviceUser)
	oathHandler := handlerAuth.NewOathHandler(serviceOath)
	oathHandler.OathRoutes(router)
	userHandler.RegisterRoutes(subrouter)
	userHandler.LoginRoutes(subrouter)
	profileHandler.ProfileRoutes(subrouter)
	log.Println("listening on", s.addr)
	
	cors := middleware.CorsMiddleware(router)
	return  http.ListenAndServe(s.addr, cors)
}