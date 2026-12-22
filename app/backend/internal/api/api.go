// Package api exposes the HTTP interface of the link shortener.
package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/Desmond-Doss/devops-showcase/app/backend/internal/store"
)

const (
	codeLength  = 7
	maxBody     = 8 << 10
	maxURL      = 2048
	recentLimit = 20
)

type server struct {
	store store.Store
	log   *slog.Logger
}

// New returns the public handler. Metrics are registered with reg.
func New(s store.Store, ui http.Handler, log *slog.Logger, reg prometheus.Registerer) http.Handler {
	srv := &server{store: s, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", srv.create)
	mux.HandleFunc("GET /api/links", srv.recent)
	mux.HandleFunc("GET /r/{code}", srv.redirect)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /readyz", srv.ready)
	mux.Handle("GET /", ui)
	return instrument(mux, log, reg)
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&in); err != nil {
		fail(w, http.StatusBadRequest, "body must be JSON with a url field")
		return
	}
	target, ok := normalize(in.URL)
	if !ok {
		fail(w, http.StatusUnprocessableEntity, "url must be an absolute http or https address")
		return
	}
	for range 3 { // a collision is unlikely; retry instead of failing
		link, err := s.store.Create(r.Context(), newCode(), target)
		if errors.Is(err, store.ErrConflict) {
			continue
		}
		if err != nil {
			s.internal(w, "create link", err)
			return
		}
		reply(w, http.StatusCreated, link)
		return
	}
	s.internal(w, "create link", store.ErrConflict)
}

func (s *server) recent(w http.ResponseWriter, r *http.Request) {
	links, err := s.store.Recent(r.Context(), recentLimit)
	if err != nil {
		s.internal(w, "list links", err)
		return
	}
	reply(w, http.StatusOK, links)
}

func (s *server) redirect(w http.ResponseWriter, r *http.Request) {
	link, err := s.store.Visit(r.Context(), r.PathValue("code"))
	if errors.Is(err, store.ErrNotFound) {
		fail(w, http.StatusNotFound, "no such link")
		return
	}
	if err != nil {
		s.internal(w, "visit link", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store") // keep the hit counter honest
	http.Redirect(w, r, link.URL, http.StatusFound)
}

func (s *server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		fail(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) internal(w http.ResponseWriter, action string, err error) {
	s.log.Error(action, "error", err)
	fail(w, http.StatusInternalServerError, "internal error")
}

func normalize(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || len(raw) > maxURL || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", false
	}
	return u.String(), true
}

func newCode() string { return strings.ToLower(rand.Text()[:codeLength]) }

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client is gone if this fails
}

func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func instrument(mux *http.ServeMux, log *slog.Logger, reg prometheus.Registerer) http.Handler {
	duration := promauto.With(reg).NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "Time spent serving HTTP requests.",
		Buckets: prometheus.DefBuckets,
	}, []string{"route", "status"})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		_, route := mux.Handler(r) // the pattern, not the path, keeps label cardinality low
		if route == "" {
			route = "unmatched"
		}
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		mux.ServeHTTP(rec, r)
		elapsed := time.Since(start)
		duration.WithLabelValues(route, strconv.Itoa(rec.status)).Observe(elapsed.Seconds())
		if route != "GET /healthz" && route != "GET /readyz" {
			log.Info("request", "method", r.Method, "route", route, "status", rec.status, "ms", elapsed.Milliseconds())
		}
	})
}
