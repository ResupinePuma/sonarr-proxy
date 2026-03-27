package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

const (
	defaultMongoURI        = ""
	defaultMongoDB         = "cache_db"
	defaultMongoCollection = "tvdb_series"
	defaultLRUCapacity     = 1000
	defaultHTTPPort        = 443
	defaultTargetLang      = "eng"

	defaultCertPath    = ""
	defaultCertKeyPath = ""
)

type Config struct {
	TVDBAPIKey     string
	TargetLanguage string

	MongoURI        string
	MongoDB         string
	MongoCollection string

	LRUCapacity int
	HTTPPort    string

	CertPath    string
	CertKeyPath string
}

func Load() *Config {
	cfg, err := load(os.Args[1:])
	if err != nil {
		panic(err)
	}

	return cfg
}

func load(args []string) (*Config, error) {
	fs := flag.NewFlagSet("skyhookproxy", flag.ContinueOnError)

	tvdbAPIKey := fs.String(
		"tvdb-api-key",
		getEnv("TVDB_API_KEY", ""),
		"TVDB API key. Also can be set via TVDB_API_KEY. Get on https://www.thetvdb.com/api-information",
	)
	targetLanguage := fs.String(
		"target-lang",
		getEnv("TARGET_LANG", defaultTargetLang),
		"Target localization language for titles and overviews. Also can be set via TARGET_LANG. Default: eng",
	)

	mongoURI := fs.String(
		"mongo-uri",
		getEnv("MONGO_URI", defaultMongoURI),
		"MongoDB connection URI. If empty, persistent Mongo cache is disabled. Also can be set via MONGO_URI. Example: mongodb://localhost:27017",
	)
	mongoDB := fs.String(
		"mongo-db",
		getEnv("MONGO_DB", defaultMongoDB),
		"MongoDB database name for cache storage. Also can be set via MONGO_DB.",
	)
	mongoCollection := fs.String(
		"mongo-collection",
		getEnv("MONGO_COLLECTION", defaultMongoCollection),
		"MongoDB collection name for cached TVDB series. Also can be set via MONGO_COLLECTION.",
	)

	lruCapacity := fs.Int(
		"lru-capacity",
		getEnvInt("LRU_CAPACITY", defaultLRUCapacity),
		"In-memory LRU cache capacity. Also can be set via LRU_CAPACITY.",
	)

	httpPort := fs.String(
		"http-port",
		getEnv("HTTP_PORT", fmt.Sprint(defaultHTTPPort)),
		"HTTP/TLS server port. Also can be set via HTTP_PORT.",
	)

	certPath := fs.String(
		"cert-path",
		getEnv("CERT_PATH", defaultCertPath),
		"Path to TLS certificate file. Also can be set via CERT_PATH.",
	)
	certKeyPath := fs.String(
		"cert-key-path",
		getEnv("CERT_KEY_PATH", defaultCertKeyPath),
		"Path to TLS private key file. Also can be set via CERT_KEY_PATH.",
	)

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	cfg := &Config{
		TVDBAPIKey:     *tvdbAPIKey,
		TargetLanguage: *targetLanguage,

		MongoURI:        *mongoURI,
		MongoDB:         *mongoDB,
		MongoCollection: *mongoCollection,

		LRUCapacity: *lruCapacity,
		HTTPPort:    *httpPort,

		CertPath:    *certPath,
		CertKeyPath: *certKeyPath,
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.TVDBAPIKey == "" {
		return fmt.Errorf("TVDB_API_KEY or -tvdb-api-key is required")
	}

	if c.LRUCapacity <= 0 {
		return fmt.Errorf("LRU_CAPACITY or -lru-capacity must be greater than 0")
	}

	if c.TargetLanguage == "" {
		return fmt.Errorf("TARGET_LANG or -target-lang is required")
	}

	if c.HTTPPort == "" {
		return fmt.Errorf("HTTP_PORT or -http-port is required")
	}

	if c.CertPath == "" {
		return fmt.Errorf("CERT_PATH or -cert-path is required")
	}

	if c.CertKeyPath == "" {
		return fmt.Errorf("CERT_KEY_PATH or -cert-key-path is required")
	}

	return nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		panic(fmt.Errorf("invalid value for %s: %w", key, err))
	}

	return parsed
}
