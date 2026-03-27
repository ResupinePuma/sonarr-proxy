package cache

import (
	"context"
	"sonarrproxy/internal/services/tvdb"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	defaultLRUCapacity  = 1000
	defaultMongoTimeout = 2 * time.Second
)

type seriesCacheDoc struct {
	ID        int                     `bson:"_id"`
	Data      tvdb.TVDBSeriesExtended `bson:"data"`
	UpdatedAt time.Time               `bson:"updated_at"`
}

type MongoCache struct {
	collection *mongo.Collection
	lru        *LRUCache
	timeout    time.Duration
}

func NewMongoCache(db *mongo.Database, collectionName string) *MongoCache {
	cache := &MongoCache{
		lru:     NewLRU(defaultLRUCapacity),
		timeout: defaultMongoTimeout,
	}

	if db == nil || collectionName == "" {
		return cache
	}

	cache.collection = db.Collection(collectionName)
	cache.ensureIndexes()

	return cache
}

func (c *MongoCache) Get(id int) (*tvdb.TVDBSeriesExtended, bool) {
	if data, ok := c.lru.Get(id); ok {
		return data, true
	}

	if c.collection == nil {
		return nil, false
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	var doc seriesCacheDoc
	if err := c.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&doc); err != nil {
		return nil, false
	}

	c.lru.Set(id, doc.Data)

	return &doc.Data, true
}

func (c *MongoCache) Set(id int, series tvdb.TVDBSeriesExtended) {
	c.lru.Set(id, series)

	if c.collection == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	doc := seriesCacheDoc{
		ID:        id,
		Data:      series,
		UpdatedAt: time.Now(),
	}

	_, _ = c.collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": doc},
		options.Update().SetUpsert(true),
	)
}

func (c *MongoCache) ensureIndexes() {
	if c.collection == nil {
		return
	}

	_, _ = c.collection.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys: bson.D{{Key: "_id", Value: 1}},
		},
	)
}
