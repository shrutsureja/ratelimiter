package ratelimiter

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
)

func TestRateLimiter_MemoryStore(t *testing.T) {
	store := NewMemoryStore()
	rl := New(store, 10, time.Second)

	// Allow 10 requests immediately
	allowedCount := 0
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		rl.Allow(context.Background(), "test-key", func() {
			allowedCount++
			wg.Done()
		})
	}
	wg.Wait()
	assert.Equal(t, 10, allowedCount)

	// Next 10 requests should be queued and processed over time
	queuedCount := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		rl.Allow(context.Background(), "test-key", func() {
			queuedCount++
			wg.Done()
		})
	}

	// Wait for all queued requests to be processed
	time.Sleep(time.Second * 2)
	wg.Wait()
	assert.Equal(t, 10, queuedCount)
}

func TestRateLimiter_RedisStore(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	// Ensure Redis is clean before starting the test
	client.FlushDB(context.Background()).Err()

	store := NewRedisStore(client)
	rl := New(store, 10, time.Second)

	// Allow 10 requests immediately
	allowedCount := 0
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		rl.Allow(context.Background(), "test-key-redis", func() {
			allowedCount++
			wg.Done()
		})
	}
	wg.Wait()
	assert.Equal(t, 10, allowedCount)

	// Next 10 requests should be queued and processed over time
	queuedCount := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		rl.Allow(context.Background(), "test-key-redis", func() {
			queuedCount++
			wg.Done()
		})
	}

	// Wait for all queued requests to be processed
	time.Sleep(time.Second * 2)
	wg.Wait()
	assert.Equal(t, 10, queuedCount)
}