# sonarrproxy / skyhookproxy

A lightweight HTTPS proxy that localizes `Skyhook Sonarr` responses using data from `TVDB`.

It is designed to stay compatible with the `skyhook.sonarr.tv` API shape while enriching series metadata with metadata on your native language.

---

## Features

- Compatible with `skyhook.sonarr.tv` request format
- Fetches base series data from Skyhook
- Enriches responses with localized `title` and `overview` from TVDB
- Uses in-memory LRU caching
- Supports optional MongoDB-backed persistent cache
- Runs over HTTPS with your own certificate
- Can be configured through both environment variables and CLI flags

---

## How it works

The service exposes two main endpoints:

- `GET /v1/tvdb/search/en/?term=<query>` — search series
- `GET /v1/tvdb/shows/en/<id>` — get a single series by TVDB ID

Request flow:

1. The service fetches base series data from Skyhook.
2. It looks for localized data in cache.
3. If the cache misses, it requests extended series data from TVDB.
4. It replaces `title` and `overview` with translated values for the target language.
5. It returns the localized response to the client.

---

## Configuration

The application supports two configuration sources:

- environment variables
- command-line flags

CLI flags take precedence because environment values are used as defaults and can be overridden at startup.

### Parameters

| Flag | Environment Variable | Default | Description |
|---|---|---:|---|
| `-tvdb-api-key` | `TVDB_API_KEY` | — | TVDB API key |
| `-target-lang` | `TARGET_LANG` | `eng` | Target localization language |
| `-mongo-uri` | `MONGO_URI` | — | MongoDB connection URI. If empty, the service runs without MongoDB. Example: `mongodb://localhost:27017` |
| `-mongo-db` | `MONGO_DB` | `cache_db` | MongoDB database name used for cache storage |
| `-mongo-collection` | `MONGO_COLLECTION` | `tvdb_series` | MongoDB collection name used for cached series |
| `-lru-capacity` | `LRU_CAPACITY` | `1000` | In-memory LRU cache size |
| `-http-port` | `HTTP_PORT` | `8080` | Server port. When certificate files are provided, the service runs over HTTPS |
| `-cert-path` | `CERT_PATH` | `./skyhook.sonarr.tv.crt` | Path to the TLS certificate file |
| `-cert-key-path` | `CERT_KEY_PATH` | `./skyhook.sonarr.tv.key` | Path to the TLS private key file |

---

## Required configuration

The following setting is required:

- `TVDB_API_KEY` or `-tvdb-api-key`

All other settings have defaults.

---

## Running the service

### Docker

```bash
bash ./generate-certs.sh
chmod +x ./01-startup.sh
docker compose -f compose.example.yml up -d