// Command shortlink runs the link shortener.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/Desmond-Doss/devops-showcase/app/backend/internal/api"
	"github.com/Desmond-Doss/devops-showcase/app/backend/internal/store"
	"github.com/Desmond-Doss/devops-showcase/app/backend/internal/web"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("shutdown", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	links, closeStore, err := openStore(ctx, log)
	if err != nil {
		return err
	}
	defer closeStore()

	metrics := http.NewServeMux()
	metrics.Handle("GET /metrics", promhttp.Handler())
	servers := []*http.Server{
		newServer(":8080", api.New(links, web.Handler(), log, prometheus.DefaultRegisterer)),
		newServer(":9090", metrics), // separate port: never exposed through the gateway
	}
	failed := make(chan error, len(servers))
	for _, s := range servers {
		go func() {
			log.Info("listening", "addr", s.Addr)
			if err := s.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				failed <- err
			}
		}()
	}

	select {
	case err = <-failed:
	case <-ctx.Done():
		log.Info("draining")
	}
	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, s := range servers {
		err = errors.Join(err, s.Shutdown(drain))
	}
	return err
}

func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr: addr, Handler: h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func openStore(ctx context.Context, log *slog.Logger) (store.Store, func(), error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Warn("DATABASE_URL is not set: links are kept in memory")
		return store.NewMemory(), func() {}, nil
	}
	pg, err := store.NewPostgres(ctx, dsn)
	if err != nil {
		return nil, nil, err
	}
	migrate, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := pg.Migrate(migrate); err != nil {
		pg.Close()
		return nil, nil, err
	}
	return pg, pg.Close, nil
}
