package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/Desmond-Doss/devops-showcase/app/backend/internal/store"
)

func handler(s store.Store) http.Handler {
	return New(s, http.NotFoundHandler(), slog.New(slog.NewTextHandler(io.Discard, nil)), prometheus.NewRegistry())
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestCreateThenRedirect(t *testing.T) {
	h := handler(store.NewMemory())
	w := do(h, "POST", "/api/links", `{"url":" https://example.com/a?b=c "}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: status %d, body %s", w.Code, w.Body)
	}
	var link store.Link
	if err := json.Unmarshal(w.Body.Bytes(), &link); err != nil || len(link.Code) != codeLength {
		t.Fatalf("create: got %+v, %v", link, err)
	}
	w = do(h, "GET", "/r/"+link.Code, "")
	if got := w.Header().Get("Location"); w.Code != http.StatusFound || got != "https://example.com/a?b=c" {
		t.Errorf("redirect: status %d, location %q", w.Code, got)
	}
	if w = do(h, "GET", "/api/links", ""); !strings.Contains(w.Body.String(), `"hits":1`) {
		t.Errorf("list should count the visit: %s", w.Body)
	}
}

func TestCreateRejectsBadInput(t *testing.T) {
	for body, want := range map[string]int{
		`nope`:                                 http.StatusBadRequest,
		`{"url":""}`:                           http.StatusUnprocessableEntity,
		`{"url":"javascript:alert(1)"}`:        http.StatusUnprocessableEntity,
		`{"url":"//example.com"}`:              http.StatusUnprocessableEntity,
		`{"url":"https://"}`:                   http.StatusUnprocessableEntity,
		`{"url":"` + strings.Repeat("a", 9000): http.StatusBadRequest,
	} {
		if w := do(handler(store.NewMemory()), "POST", "/api/links", body); w.Code != want {
			t.Errorf("body %.40q: status %d, want %d", body, w.Code, want)
		}
	}
}

func TestUnknownCode(t *testing.T) {
	if w := do(handler(store.NewMemory()), "GET", "/r/missing", ""); w.Code != http.StatusNotFound {
		t.Errorf("status %d, want 404", w.Code)
	}
}

type brokenDB struct{ *store.Memory }

func (brokenDB) Ping(context.Context) error { return errors.New("down") }

func TestReadinessFollowsDatabase(t *testing.T) {
	h := handler(brokenDB{store.NewMemory()})
	if w := do(h, "GET", "/readyz", ""); w.Code != http.StatusServiceUnavailable {
		t.Errorf("readyz: status %d, want 503", w.Code)
	}
	if w := do(h, "GET", "/healthz", ""); w.Code != http.StatusOK {
		t.Errorf("healthz: status %d, want 200", w.Code)
	}
}
