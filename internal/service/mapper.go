package service

import (
	"strconv"
	"strings"
	"time"

	"sonarrproxy/internal/common"
	"sonarrproxy/internal/services/tvdb"
)

const (
	remoteIDTypeTMDB = 12
	remoteIDTypeIMDB = 2
)

func MapSeriesBaseToSeries(src tvdb.TVDBSeriesBase) common.Series {
	result := common.Series{
		TvdbID:           parseInt(src.TvdbID),
		Title:            src.Name,
		Overview:         src.Overview,
		Slug:             src.Slug,
		OriginalCountry:  src.Country,
		OriginalLanguage: src.PrimaryLanguage,
		Language:         src.PrimaryLanguage,
		FirstAired:       src.FirstAirTime,
		OriginalNetwork:  src.Network,
		Network:          src.Network,
		LastUpdated:      time.Now(),
		Images:           buildImages(src),
	}

	result.TmdbID = extractRemoteIntID(src.RemoteIDs, remoteIDTypeTMDB, "themoviedb", "tmdb")
	result.ImdbID = extractRemoteStringID(src.RemoteIDs, remoteIDTypeIMDB, "imdb")

	result.AlternativeTitles = buildAlternativeTitles(src)
	result.Rating.Value = ""
	result.Rating.Count = 0

	return result
}

func buildImages(src tvdb.TVDBSeriesBase) []struct {
	CoverType string `json:"coverType"`
	URL       string `json:"url"`
} {
	images := make([]struct {
		CoverType string `json:"coverType"`
		URL       string `json:"url"`
	}, 0, 2)

	if src.ImageURL != "" {
		images = append(images, struct {
			CoverType string `json:"coverType"`
			URL       string `json:"url"`
		}{
			CoverType: "poster",
			URL:       src.ImageURL,
		})
	}

	if src.Thumbnail != "" && src.Thumbnail != src.ImageURL {
		images = append(images, struct {
			CoverType string `json:"coverType"`
			URL       string `json:"url"`
		}{
			CoverType: "fanart",
			URL:       src.Thumbnail,
		})
	}

	return images
}

func buildAlternativeTitles(src tvdb.TVDBSeriesBase) []struct {
	Title string `json:"title"`
} {
	seen := make(map[string]struct{})
	titles := make([]struct {
		Title string `json:"title"`
	}, 0, len(src.Translations))

	for _, title := range src.Translations {
		title = strings.TrimSpace(title)
		if title == "" || title == src.Name {
			continue
		}
		if _, exists := seen[title]; exists {
			continue
		}

		seen[title] = struct{}{}
		titles = append(titles, struct {
			Title string `json:"title"`
		}{
			Title: title,
		})
	}

	return titles
}

func extractRemoteIntID(remoteIDs []tvdb.RemoteID, remoteType int, sourceNames ...string) int {
	id := extractRemoteStringID(remoteIDs, remoteType, sourceNames...)
	return parseInt(id)
}

func extractRemoteStringID(remoteIDs []tvdb.RemoteID, remoteType int, sourceNames ...string) string {
	for _, remoteID := range remoteIDs {
		if remoteID.Type != remoteType {
			continue
		}
		if len(sourceNames) == 0 || matchesSourceName(remoteID.SourceName, sourceNames...) {
			return remoteID.ID
		}
	}

	for _, remoteID := range remoteIDs {
		if len(sourceNames) > 0 && matchesSourceName(remoteID.SourceName, sourceNames...) {
			return remoteID.ID
		}
	}

	return ""
}

func matchesSourceName(got string, want ...string) bool {
	got = strings.ToLower(strings.TrimSpace(got))

	for _, candidate := range want {
		if got == strings.ToLower(strings.TrimSpace(candidate)) {
			return true
		}
	}

	return false
}

func parseInt(value string) int {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}

	return n
}
