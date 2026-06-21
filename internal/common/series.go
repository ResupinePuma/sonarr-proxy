package common

import "time"

type Image struct {
	CoverType string `json:"coverType,omitempty"`
	URL       string `json:"url,omitempty"`
}

type Series struct {
	TvdbID           int           `json:"tvdbId,omitempty"`
	Title            string        `json:"title,omitempty"`
	Overview         string        `json:"overview,omitempty"`
	Slug             string        `json:"slug,omitempty"`
	OriginalCountry  string        `json:"originalCountry,omitempty"`
	OriginalLanguage string        `json:"originalLanguage,omitempty"`
	Language         string        `json:"language,omitempty"`
	FirstAired       string        `json:"firstAired,omitempty"`
	LastAired        string        `json:"lastAired,omitempty"`
	TmdbID           int           `json:"tmdbId,omitempty"`
	ImdbID           string        `json:"imdbId,omitempty"`
	MalIds           []interface{} `json:"malIds"`
	AniListIds       []interface{} `json:"aniListIds"`
	LastUpdated      time.Time     `json:"lastUpdated,omitempty"`
	Status           string        `json:"status,omitempty"`
	Runtime          int           `json:"runtime,omitempty"`
	TimeOfDay        struct {
		Hours   int `json:"hours,omitempty"`
		Minutes int `json:"minutes,omitempty"`
	} `json:"timeOfDay,omitempty"`
	OriginalNetwork string   `json:"originalNetwork,omitempty"`
	Network         string   `json:"network,omitempty"`
	Genres          []string `json:"genres,omitempty"`
	ContentRating   string   `json:"contentRating,omitempty"`
	Rating          struct {
		Count int    `json:"count,omitempty"`
		Value string `json:"value,omitempty"`
	} `json:"rating,omitempty"`
	// AlternativeTitles []struct {
	// 	Title string `json:"title,omitempty"`
	// } `json:"alternativeTitles"`
	Actors []struct {
		Name      string `json:"name,omitempty"`
		Character string `json:"character,omitempty"`
		Image     string `json:"image,omitempty"`
	} `json:"actors"`
	Images  []Image `json:"images"`
	Seasons []struct {
		SeasonNumber int     `json:"seasonNumber"`
		Images       []Image `json:"images,omitempty"`
	} `json:"seasons"`
	Episodes []Episode `json:"episodes"`
}
