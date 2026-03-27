package common

import "time"

type Series struct {
	TvdbID           int           `json:"tvdbId"`
	Title            string        `json:"title"`
	Overview         string        `json:"overview"`
	Slug             string        `json:"slug"`
	OriginalCountry  string        `json:"originalCountry"`
	OriginalLanguage string        `json:"originalLanguage"`
	Language         string        `json:"language"`
	FirstAired       string        `json:"firstAired"`
	LastAired        string        `json:"lastAired"`
	TmdbID           int           `json:"tmdbId"`
	ImdbID           string        `json:"imdbId"`
	MalIds           []interface{} `json:"malIds"`
	AniListIds       []interface{} `json:"aniListIds"`
	LastUpdated      time.Time     `json:"lastUpdated"`
	Status           string        `json:"status"`
	Runtime          int           `json:"runtime"`
	TimeOfDay        struct {
		Hours   int `json:"hours"`
		Minutes int `json:"minutes"`
	} `json:"timeOfDay"`
	OriginalNetwork string   `json:"originalNetwork"`
	Network         string   `json:"network"`
	Genres          []string `json:"genres"`
	Rating          struct {
		Count int    `json:"count"`
		Value string `json:"value"`
	} `json:"rating"`
	AlternativeTitles []struct {
		Title string `json:"title"`
	} `json:"alternativeTitles"`
	Actors []struct {
		Name      string `json:"name"`
		Character string `json:"character"`
		Image     string `json:"image,omitempty"`
	} `json:"actors"`
	Images []struct {
		CoverType string `json:"coverType"`
		URL       string `json:"url"`
	} `json:"images"`
	Seasons []struct {
		SeasonNumber int `json:"seasonNumber"`
	} `json:"seasons"`
	Episodes []Episode `json:"episodes"`
}
