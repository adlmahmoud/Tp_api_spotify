package services

import (
	"Tp_Api_spotify/models"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

func SearchTracksSrvices() (*models.Track, int, error) {
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	const trackID = "2bNtWTLdqUGhLZqWUGPNvK"

	request, requestErr := http.NewRequest(http.MethodGet, "https://api.spotify.com/v1/tracks/"+trackID, nil)
	if requestErr != nil {
		fmt.Printf("Erreur initialisiation requete - %s\n", requestErr.Error())
	}
	token := os.Getenv("SPOTIFY_TOKEN")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response, responseErr := client.Do(request)
	if responseErr != nil {
		fmt.Printf("Erreur requete HTTP - %s\n", responseErr.Error())
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		fmt.Printf("Erreur init requete - %d, status %s\n", response.StatusCode, response.Status)
	}

	var track models.Track
	decoderErr := json.NewDecoder(response.Body).Decode(&track)
	if decoderErr != nil {
		fmt.Printf("Erreur decodage JSON - %s\n", decoderErr.Error())
	}
	return &track, response.StatusCode, nil
}
