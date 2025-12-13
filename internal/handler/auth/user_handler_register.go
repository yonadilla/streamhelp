package handler

import (
	"fmt"
	"net/http"
	service "streamHelper_backend/internal/service/auth"
	"streamHelper_backend/internal/types"
	"streamHelper_backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)

type Handler struct {
	AuthService *service.AuthService
}

func NewHandler(store *service.AuthService) *Handler {
	return &Handler{AuthService: store}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/register", h.handleRegister).Methods("POST")
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	var payload types.RegisterUserPayload
	
	if err := utils.ParseJSON(r, &payload); err != nil {
		utils.WriterError(w, http.StatusBadRequest, err)
		return
	}

	fmt.Println("PAYLOAD:", payload)

	if err := utils.Validate.Struct(payload); err != nil {
		errors := err.(validator.ValidationErrors)
		utils.WriterError(w, http.StatusBadRequest, fmt.Errorf("invalid payload: %v", errors))
		return
	}

	err := h.AuthService.Register(r.Context(), payload)
	
	 if err != nil {

        utils.WriterError(w, http.StatusBadRequest, err)
        return
    }

	utils.WriteJSON(w, http.StatusCreated, map[string]string{
	"message": "user created successfully",
	})
} 
