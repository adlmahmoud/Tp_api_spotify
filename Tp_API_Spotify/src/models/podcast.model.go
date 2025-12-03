package models

type PodcastModel struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Publisher     string   `json:"publisher"`
	Explicit      bool     `json:"explicit"`
	MediaType     string   `json:"media_type"`
	Languages     []string `json:"languages"`
	TotalEpisodes int      `json:"total_episodes"`
	Images        []Image  `json:"images"`
	Href          string   `json:"href"`
}
