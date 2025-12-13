package profile

import (
	"fmt"
	"net/http"
	service "streamHelper_backend/internal/service/profile"
	"streamHelper_backend/internal/utils"

	"github.com/gorilla/mux"
)

type ProfileHandler struct {
	ProfileService *service.ProfileService
}

func NewProfileHandler(store *service.ProfileService) *ProfileHandler {
	return &ProfileHandler{ProfileService: store}
}

func (h *ProfileHandler) ProfileRoutes(router *mux.Router){
	router.HandleFunc("/profile", h.HandleProfile).Methods("GET")
}

func (h *ProfileHandler) HandleProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.ReadSessionCookie(w, r)

	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	user , err := h.ProfileService.GetProfileUser(r.Context(), userID)
	if err != nil {
		utils.WriterError(w, http.StatusNotFound, fmt.Errorf("user not found : %s", err))
		return 
	}

	utils.WriteJSON(w, http.StatusOK, user)
}
