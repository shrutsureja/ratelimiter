# Rate Limiter Plan

This document outlines the plan for building the distributed rate limiter in Go.

## Phase 1: Project Structure and Core Components

- Create the basic directory and file structure for the project.
  - `ratelimiter/`: The main package directory.
    - `ratelimiter.go`: The core rate limiter logic.
    - `store.go`: Defines the `Store` interface for different storage backends.
    - `redis_store.go`: The Redis implementation of the `Store` interface.
    - `memory_store.go`: The in-memory implementation of the `Store` interface.
  - `main.go`: An example file to demonstrate the usage of the rate limiter.
  - `PLAN.md`: This file.

## Phase 2: Core Rate Limiter Logic

- Implement the core rate limiting logic in `ratelimiter.go`.
  - A `RateLimiter` struct that holds the configuration (e.g., requests per window, window size).
  - An `Allow()` method that checks if a request is allowed.
  - A queuing mechanism to hold requests that exceed the rate limit.

## Phase 3: Storage Implementations

- Implement the `Store` interface for both Redis and in-memory storage.
  - `redis_store.go`: This will use a Redis client to atomically increment a counter for each key.
  - `memory_store.go`: This will use a simple map to store the request counts in memory.

## Phase 4: Testing

- Write unit tests for the core logic and storage implementations to ensure they are working correctly.

## Phase 5: Example Usage

- Create a simple example in `main.go` that demonstrates how to:
  - Create a new rate limiter.
  - Use it to limit requests.
  - Show the queuing mechanism in action.
