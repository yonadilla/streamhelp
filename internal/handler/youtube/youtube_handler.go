package handler

import (
	"context"
	"fmt"
	"net/http"
	service "streamHelper_backend/internal/service/youtube"
	"streamHelper_backend/internal/utils"

	"github.com/gorilla/mux"
)

type YoutubeHandler struct {
	YoutubeService service.YoutubeService
}


func (h *YoutubeHandler) YoutubeRoute(route *mux.Router){
	route.HandleFunc("/dashboard", h.YoutubeDashboard).Methods("GET")
}

func (h *YoutubeHandler) YoutubeDashboard(w http.ResponseWriter, r *http.Request){
	userId, err := utils.ReadSessionCookie(w, r)
	if err != nil {
		http.Error(w, "Unauthorized: failed reading cookie", http.StatusUnauthorized)
		return
	}
	youtubeInfo, err := h.YoutubeService.GetYouTubeAPIService(context.Background(), userId)
	
	if err != nil {
		utils.WriterError(w, http.StatusInternalServerError, fmt.Errorf("error get refresh youtubeInfo : %s", err))
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"message": "getting youtube info successfully",
		"channel": youtubeInfo,
	})


}