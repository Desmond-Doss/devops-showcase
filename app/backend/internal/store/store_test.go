package store

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestMemory(t *testing.T) { contract(t, NewMemory()) }

// TestPostgres runs the same contract against a real database when one is given.
func TestPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pg, err := NewPostgres(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pg.Close)
	if err := pg.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.pool.Exec(t.Context(), "TRUNCATE links"); err != nil {
		t.Fatal(err)
	}
	contract(t, pg)
}

func contract(t *testing.T, s Store) {
	t.Helper()
	ctx := context.Background()
	for _, code := range []string{"one", "two"} {
		if _, err := s.Create(ctx, code, "https://example.com/"+code); err != nil {
			t.Fatalf("create %s: %v", code, err)
		}
	}
	if _, err := s.Create(ctx, "one", "https://example.org"); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate code: got %v, want ErrConflict", err)
	}
	if _, err := s.Visit(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing code: got %v, want ErrNotFound", err)
	}
	if l, err := s.Visit(ctx, "one"); err != nil || l.Hits != 1 || l.URL != "https://example.com/one" {
		t.Errorf("visit: got %+v, %v", l, err)
	}
	links, err := s.Recent(ctx, 1)
	if err != nil || len(links) != 1 || links[0].Code != "two" {
		t.Errorf("recent: got %+v, %v; want newest link only", links, err)
	}
}
