package handler

import (
	"fmt"
	"net/http"
	"streamHelper_backend/internal/types"
	"streamHelper_backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)



func (h *Handler) LoginRoutes(router *mux.Router) {
	router.HandleFunc("/login", h.handleLogin).Methods("POST")
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var payload types.LoginUserPayload
	if err := utils.ParseJSON(r, &payload); err != nil {
		utils.WriterError(w, http.StatusBadRequest, err)
		return
	}

	if err := utils.Validate.Struct(payload); err != nil {
		errors := err.(validator.ValidationErrors)
		utils.WriteJSON(w, http.StatusBadRequest, fmt.Errorf("invalid payload %v", errors))
		return
	}
	_, token , err := h.AuthService.Login(r.Context(), payload)
	if err != nil {
		utils.WriterError(w, http.StatusBadRequest, fmt.Errorf("user %v", err))
		return 
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}