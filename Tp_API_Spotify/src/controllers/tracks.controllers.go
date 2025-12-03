package controllers

import (
	"Tp_Api_spotify/helpers"
	"Tp_Api_spotify/services"
	"Tp_Api_spotify/templates"
	"fmt"
	"net/http"
)

func DisplayTrack(w http.ResponseWriter, r *http.Request) {
	trackID := r.URL.Query().Get("id")
	if trackID == "" {
		helpers.RedirectToError(w, r, http.StatusBadRequest, "Track ID manquant")
		return
	}
	track, status, err := services.SearchTracksSrvices(trackID)
	if status != http.StatusOK || err != nil {
		helpers.RedirectToError(w, r, status, "Erreur lors de la récupération du titre")
		fmt.Println(err)
		return
	}
	templates.RenderTemplate(w, r, "track", track)
}
