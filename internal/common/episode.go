package common

type Episode struct {
	Title                    string `json:"title,omitempty"`
	EpisodeNumber            int    `json:"episodeNumber,omitempty"`
	SeasonNumber             int    `json:"seasonNumber,omitempty"`
	AirDate                  string `json:"airDate,omitempty"`
	Overview                 string `json:"overview,omitempty"`
	TvdbShowId               int    `json:"tvdbShowId,omitempty"`
	TvdbId                   int    `json:"tvdbId,omitempty"`
	AiredAfterSeasonNumber   int    `json:"airedAfterSeasonNumber,omitempty"`
	AiredBeforeSeasonNumber  int    `json:"airedBeforeSeasonNumber,omitempty"`
	AiredBeforeEpisodeNumber int    `json:"airedBeforeEpisodeNumber,omitempty"`
	AirDateUtc               string `json:"airDateUtc,omitempty"`
	Runtime                  int    `json:"runtime,omitempty"`
}
