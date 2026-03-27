package common

type Episode struct {
	Title         string `json:"title"`
	EpisodeNumber int    `json:"episodeNumber"`
	SeasonNumber  int    `json:"seasonNumber"`
	AirDate       string `json:"airDate"`
	Overview      string `json:"overview"`
}
