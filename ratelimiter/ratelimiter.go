package ratelimiter

import (
	"context"
	"time"
)

// queuedRequest holds information about a request that needs to be retried.
type queuedRequest struct {
	ctx        context.Context
	key        string
	fn         func()
	retryAfter time.Duration
}

// RateLimiter is a distributed rate limiter that uses a store to keep track of request counts.
type RateLimiter struct {
	store  Store
	limit  int
	window time.Duration
	queue  chan queuedRequest
}

// New creates a new RateLimiter.
func New(store Store, limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		store:  store,
		limit:  limit,
		window: window,
		queue:  make(chan queuedRequest, limit*2), // Buffered channel to prevent blocking
	}
	go rl.processQueue()
	return rl
}

// Allow checks if a request is allowed for a given key.
// If the request is not allowed, it will be queued and retried later.
func (rl *RateLimiter) Allow(ctx context.Context, key string, fn func()) {
	allowed, retryAfter, err := rl.store.Take(ctx, key, rl.limit, rl.window)
	if err != nil {
		// Handle error, maybe log it
		return
	}

	if allowed {
		go fn()
	} else {
		// Queue the request for retry
		rl.queue <- queuedRequest{
			ctx:        ctx,
			key:        key,
			fn:         fn,
			retryAfter: retryAfter,
		}
	}
}

// processQueue continuously processes queued requests.
func (rl *RateLimiter) processQueue() {
	for req := range rl.queue {
		// Wait for the calculated retryAfter duration
		time.Sleep(req.retryAfter)
		// Re-attempt the request by calling Allow again
		rl.Allow(req.ctx, req.key, req.fn)
	}
}