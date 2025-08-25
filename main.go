package main

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/shrutsureja/rate-limiter-distributed/ratelimiter"
)

func main() {
	// Using the Redis store
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	store := ratelimiter.NewRedisStore(client)
	rl := ratelimiter.New(store, 10, time.Second)

	// Simulate some requests
	for i := 0; i < 20; i++ {
		fmt.Printf("Request %d\n", i+1)
		rl.Allow(context.Background(), "my-key", func() {
			fmt.Println("Request allowed")
		})
		time.Sleep(50 * time.Millisecond)
	}

	// Wait for the queued requests to be processed
	time.Sleep(2 * time.Second)
}
