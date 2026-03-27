package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sonarrproxy/internal/config"
	"sonarrproxy/internal/service"
	"sonarrproxy/internal/services/cache"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	mongoConnectTimeout   = 10 * time.Second
	serverShutdownTimeout = 10 * time.Second
)

var cfg = config.Load()

func main() {

	var mognodb *mongo.Database
	if cfg.MongoURI != "" {
		mongoClient := mustConnectMongo(cfg.MongoURI)
		defer disconnectMongo(mongoClient)

		mongoClient.Database(cfg.MongoDB)
	}

	appCache := cache.NewMongoCache(
		mognodb,
		cfg.MongoCollection,
	)

	localizerService := service.NewLocalizerApi(
		cfg.TVDBAPIKey,
		appCache,
		cfg.TargetLanguage,
	)

	server := newHTTPServer(cfg.HTTPPort, localizerService)

	fmt.Printf("Skyhook Go Service started with TLS on port %s\n", cfg.HTTPPort)

	if err := serve(server); err != nil {
		log.Fatal(err)
	}
}

func mustConnectMongo(uri string) *mongo.Client {
	ctx, cancel := context.WithTimeout(context.Background(), mongoConnectTimeout)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	return client
}

func disconnectMongo(client *mongo.Client) {
	ctx, cancel := context.WithTimeout(context.Background(), serverShutdownTimeout)
	defer cancel()

	if err := client.Disconnect(ctx); err != nil {
		log.Printf("mongo disconnect error: %v", err)
	}
}

func newHTTPServer(port string, srv *service.LocalizerService) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/tvdb/search/en/", srv.SearchHandler)
	mux.HandleFunc("/v1/tvdb/shows/en/", srv.ShowHandler)

	return &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
}

func serve(server *http.Server) error {
	errCh := make(chan error, 1)

	go func() {
		if cfg.CertPath != "" && cfg.CertKeyPath != "" {
			errCh <- server.ListenAndServeTLS(cfg.CertPath, cfg.CertKeyPath)
		} else {
			errCh <- server.ListenAndServe()
		}
	}()

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-signalCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), serverShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}

		err := <-errCh
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
