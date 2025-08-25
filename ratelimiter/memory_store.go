package ratelimiter

import (
	"context"
	"sync"
	"time"
)

// MemoryStore is an in-memory implementation of the Store interface.
type MemoryStore struct {
	mu         sync.Mutex
	tokens     map[string]float64
	lastRefill map[string]time.Time
}

// NewMemoryStore creates a new MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tokens:     make(map[string]float64),
		lastRefill: make(map[string]time.Time),
	}
}

// Take attempts to take a token from the bucket for the given key.
func (s *MemoryStore) Take(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	lastRefill, ok := s.lastRefill[key]
	if !ok {
		lastRefill = now
	}

	tokensToAdd := float64(now.Sub(lastRefill)) / float64(window) * float64(limit)
	currentTokens, ok := s.tokens[key]
	if !ok {
		currentTokens = float64(limit)
	}

	newTokens := currentTokens + tokensToAdd
	if newTokens > float64(limit) {
		newTokens = float64(limit)
	}

	if newTokens >= 1 {
		s.tokens[key] = newTokens - 1
		s.lastRefill[key] = now
		return true, 0, nil
	} else {
		// Calculate time until next token is available
		// This is the time it takes to generate 1 token
		retryAfter := time.Duration(float64(window) / float64(limit))
		return false, retryAfter, nil
	}
}
