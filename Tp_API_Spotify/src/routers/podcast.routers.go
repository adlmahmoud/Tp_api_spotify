package routers

import (
	"Tp_Api_spotify/controllers"
	"net/http"
)

func PodcastRouter(router *http.ServeMux) {
	router.HandleFunc("/podcast", controllers.DisplayPodcast)
}
