package service

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"path"
	"sonarrproxy/internal/common"
	"sonarrproxy/internal/services/skyhook"
	"sonarrproxy/internal/services/tvdb"
	"strconv"
	"sync"
)

const (
	maxSearchWorkers = 10
)

type LocalizerService struct {
	skc   *skyhook.SkyhookClient
	tvdbc *tvdb.TVDBClient
	cache ICache
	tlang string
}

func NewLocalizerApi(tvdbAPIKey string, c ICache, targetlanguage string) *LocalizerService {
	if c == nil {
		c = &cache{}
	}
	if targetlanguage == "" {
		panic("target language must be set")
	}

	return &LocalizerService{
		skc:   skyhook.NewSkyhookClient(),
		tvdbc: tvdb.NewTVDBClient(tvdbAPIKey),
		cache: c,
		tlang: targetlanguage,
	}
}

func (ls *LocalizerService) SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("term")
	if query == "" {
		http.Error(w, "Query parameter 'term' is required", http.StatusBadRequest)
		return
	}

	series, err := ls.skc.Search(query)
	if err != nil {
		tvresp, tverr := ls.tvdbc.SearchByQuery(query)
		if tverr != nil {
			ls.writeProviderError(w, "search series", errors.Join(err, tverr))
			return
		}
		series = make([]common.Series, len(tvresp))
		for i, r := range tvresp {
			series[i] = MapSeriesBaseToSeries(r)
		}
	}

	if err := ls.localizeSeriesList(r.Context(), series); err != nil {
		ls.writeProviderError(w, "localize series list", err)
		return
	}

	ls.writeJSON(w, series)
}

func (ls *LocalizerService) ShowHandler(w http.ResponseWriter, r *http.Request) {
	id, err := extractIDFromPath(r.URL.Path)
	if err != nil {
		http.Error(w, "Invalid TVDB ID", http.StatusBadRequest)
		return
	}

	series, err := ls.skc.Shows(id)
	if err != nil {
		ls.writeProviderError(w, "get show", err)
		return
	}

	if err := ls.localizeSeries(series); err != nil {
		ls.writeProviderError(w, "localize show", err)
		return
	}

	ls.writeJSON(w, series)
}

func (ls *LocalizerService) localizeSeriesList(ctx context.Context, series []common.Series) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type jobResult struct {
		index  int
		series common.Series
		err    error
	}

	jobs := make(chan int)
	results := make(chan jobResult)

	var workers sync.WaitGroup
	for range maxSearchWorkers {
		workers.Add(1)
		go func() {
			defer workers.Done()

			for idx := range jobs {
				seriesItem := series[idx]
				if err := ls.localizeSeries(&seriesItem); err != nil {
					results <- jobResult{err: err}
					return
				}

				select {
				case <-ctx.Done():
					return
				case results <- jobResult{
					index:  idx,
					series: seriesItem,
				}:
				}
			}
		}()
	}

	go func() {
		defer close(jobs)

		for i := range series {
			select {
			case <-ctx.Done():
				return
			case jobs <- i:
			}
		}
	}()

	go func() {
		workers.Wait()
		close(results)
	}()

	for result := range results {
		if result.err != nil {
			cancel()
			return result.err
		}

		series[result.index] = result.series
	}

	return nil
}

func (ls *LocalizerService) localizeSeries(series *common.Series) error {
	translated, err := ls.getLocalizedTVDBData(series.TvdbID)
	if err != nil {
		return err
	}
	if translated == nil {
		return nil
	}

	series.Title = translated.Name
	series.Overview = translated.Overview
	if translated.Language != "" {
		series.Language = translated.Language
	}

	return nil
}

func (ls *LocalizerService) getLocalizedTVDBData(tvdbID int) (*tvdb.TVDBSeriesExtended, error) {
	if cached, ok := ls.cache.Get(tvdbID); ok {
		translated := cached.GetInLang(ls.tlang)
		return &translated, nil
	}

	series, err := ls.tvdbc.GetExtendedInfoByID(tvdbID)
	if err != nil {
		if isNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	if series == nil {
		return nil, nil
	}

	ls.cache.Set(series.ID, *series)

	translated := series.GetInLang(ls.tlang)
	return &translated, nil
}

func (ls *LocalizerService) writeProviderError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	http.Error(w, "Error fetching data from provider", http.StatusBadGateway)
}

func (ls *LocalizerService) writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func extractIDFromPath(rawPath string) (int, error) {
	idStr := path.Base(rawPath)
	if idStr == "." || idStr == "/" || idStr == "" {
		return 0, errors.New("empty id")
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func isNotFoundError(err error) bool {
	return err != nil && err.Error() == "tvdb API error: status 404"
}
