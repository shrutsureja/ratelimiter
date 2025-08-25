package ratelimiter

import (
	"context"
	"time"
)

// Store is the interface for storing rate limiter data.
type Store interface {
	// Take attempts to take a token from the bucket for the given key.
	// It returns true if a token was taken, and false otherwise.
	// It also returns the time to wait until the next token is available.
	Take(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error)
}
