// Package store persists short links.
package store

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned when a code has no link.
var ErrNotFound = errors.New("link not found")

// ErrConflict is returned when a code is already taken.
var ErrConflict = errors.New("code already exists")

// Link is a short code pointing at a target URL.
type Link struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	Hits      int64     `json:"hits"`
	CreatedAt time.Time `json:"createdAt"`
}

// Store is implemented by Postgres in production and Memory in tests.
type Store interface {
	Create(ctx context.Context, code, url string) (Link, error)
	// Visit returns the link and counts one hit.
	Visit(ctx context.Context, code string) (Link, error)
	Recent(ctx context.Context, limit int) ([]Link, error)
	Ping(ctx context.Context) error
}
