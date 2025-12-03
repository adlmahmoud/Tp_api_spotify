package controllers

import (
	"Tp_Api_spotify/helpers"
	"Tp_Api_spotify/services"
	"Tp_Api_spotify/templates"
	"fmt"
	"net/http"
)

func DisplayTrack(w http.ResponseWriter, r *http.Request) {
	track, status, err := services.SearchTracksSrvices()
	if status != http.StatusOK || err != nil {
		helpers.RedirectToError(w, r, status, "Erreur lors de la récupération du titre")
		fmt.Println(err)
		return
	}
	templates.RenderTemplate(w, r, "tracks", track)
}
