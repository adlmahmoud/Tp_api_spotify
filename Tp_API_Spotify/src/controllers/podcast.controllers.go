package controllers

import (
	"Tp_Api_spotify/helpers"
	"Tp_Api_spotify/services"
	"Tp_Api_spotify/templates"
	"fmt"
	"net/http"
)

func DisplayPodcast(w http.ResponseWriter, r *http.Request) {
	podcast, status, err := services.SearchPodcastServices()
	if status != http.StatusOK || err != nil {
		helpers.RedirectToError(w, r, status, "Erreur lors de la récupération du podcast")
		fmt.Println(err)
		return
	}
	templates.RenderTemplate(w, r, "podcast", podcast)
}
