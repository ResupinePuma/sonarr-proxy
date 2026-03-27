package service

import (
	"sonarrproxy/internal/services/tvdb"
)

type ICache interface {
	Get(id int) (*tvdb.TVDBSeriesExtended, bool)
	Set(id int, se tvdb.TVDBSeriesExtended)
}

type cache struct {
}

func (c *cache) Get(id int) (*tvdb.TVDBSeriesExtended, bool) {
	return nil, false
}

func (c *cache) Set(int, tvdb.TVDBSeriesExtended) {}
