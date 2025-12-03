package services

import (
	"Tp_Api_spotify/models"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

func SearchPodcastServices() (*models.PodcastModel, int, error) {
	clients := http.Client{
		Timeout: 5 * time.Second,
	}

	const showID = "6y1PloEyNsCNJH9vHias4T"

	request, requestErr := http.NewRequest(http.MethodGet, "https://api.spotify.com/v1/shows/"+showID, nil)
	if requestErr != nil {
		fmt.Printf("Erreur init requete - %s\n", requestErr.Error())
	}
	token := os.Getenv("SPOTIFY_TOKEN")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response, responseErr := clients.Do(request)
	if responseErr != nil {
		fmt.Printf("Erreur requete HTTP - %s\n", responseErr.Error())
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		fmt.Printf("Erreur init requete - %d, status %s\n", response.StatusCode, response.Status)
	}

	var podcast models.PodcastModel
	decoderErr := json.NewDecoder(response.Body).Decode(&podcast)
	if decoderErr != nil {
		fmt.Printf("Erreur decodage JSON - %s\n", decoderErr.Error())
	}
	return &podcast, response.StatusCode, nil
}
