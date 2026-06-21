package tvdb

import "github.com/samber/lo"

type TVDBSearchResponse struct {
	Data []TVDBSeriesBase `json:"data"`
}

type LangMap map[string]string

type TVDBSeriesBase struct {
	ObjectID        string     `json:"objectID"`
	Country         string     `json:"country"`
	ID              string     `json:"id"`
	ImageURL        string     `json:"image_url"`
	Name            string     `json:"name"`
	FirstAirTime    string     `json:"first_air_time"`
	Overview        string     `json:"overview"`
	PrimaryLanguage string     `json:"primary_language"`
	PrimaryType     string     `json:"primary_type"`
	Type            string     `json:"type"`
	TvdbID          string     `json:"tvdb_id"`
	Year            string     `json:"year"`
	Slug            string     `json:"slug"`
	Overviews       LangMap    `json:"overviews"`
	Translations    LangMap    `json:"translations"`
	ContentRating   string     `json:"contentRating"`
	Network         string     `json:"network"`
	RemoteIDs       []RemoteID `json:"remote_ids"`
	Thumbnail       string     `json:"thumbnail"`
}

type RemoteID struct {
	ID         string `json:"id"`
	Type       int    `json:"type"`
	SourceName string `json:"sourceName"`
}

type TVDBEpisode struct {
	Name     string `json:"name"`
	Number   int    `json:"number"`
	Season   int    `json:"seasonNumber"`
	Aired    string `json:"aired"`
	Overview string `json:"overview"`
}

type TVDBSeriesExtendedResponse struct {
	Data TVDBSeriesExtended `json:"data"`
}

type TranslationWithLang struct {
	Name     string `json:"name"`
	Overview string `json:"overview"`
	Lang     string `json:"language"`
}

type Translations struct {
	Name     []TranslationWithLang `json:"nameTranslations"`
	Overview []TranslationWithLang `json:"overviewTranslations"`
	Aliases  []string              `json:"aliases"`
}

type TVDBSeriesExtended struct {
	ID           int           `json:"id"`
	Episodes     []TVDBEpisode `json:"episodes"`
	Translations *Translations `json:"translations,omitempty"`
	Language     string        `json:"-"`

	TVDBSeriesBase
}

func (t *TVDBSeriesExtended) GetInLang(lang string) TVDBSeriesExtended {
	if t == nil || t.Translations == nil {
		if t == nil {
			return TVDBSeriesExtended{}
		}
		return *t
	}

	result := *t

	if nameTranslation, ok := lo.Find(t.Translations.Name, func(item TranslationWithLang) bool {
		return item.Lang == lang
	}); ok && nameTranslation.Name != "" {
		result.Name = nameTranslation.Name
		result.Language = lang
	}

	if overviewTranslation, ok := lo.Find(t.Translations.Overview, func(item TranslationWithLang) bool {
		return item.Lang == lang
	}); ok && overviewTranslation.Overview != "" {
		result.Overview = overviewTranslation.Overview
		result.Language = lang
	}

	return result
}
