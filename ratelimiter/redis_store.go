package ratelimiter

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisStore is a Redis implementation of the Store interface.
type RedisStore struct {
	client *redis.Client
}

// NewRedisStore creates a new RedisStore.
func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{client: client}
}

// Take attempts to take a token from the bucket for the given key.
func (s *RedisStore) Take(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	script := `
		local tokens_key = KEYS[1]
		local last_refill_key = KEYS[2]
		local limit = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local now = redis.call('time')
		local now_ms = (now[1] * 1000) + (now[2] / 1000)

		local last_refill_ms = redis.call('get', last_refill_key)
		if last_refill_ms == false then
			last_refill_ms = 0
		end
		last_refill_ms = tonumber(last_refill_ms)

		local tokens_to_add = math.floor(((now_ms - last_refill_ms) / window) * limit)
		local current_tokens = redis.call('get', tokens_key)
		if current_tokens == false then
			current_tokens = limit
		else
			current_tokens = tonumber(current_tokens)
		end

		local new_tokens = math.min(limit, current_tokens + tokens_to_add)

		if new_tokens >= 1 then
			redis.call('set', tokens_key, new_tokens - 1, 'PX', window)
			redis.call('set', last_refill_key, now_ms, 'PX', window)
			return {1, 0}
		else
			local next_refill_in_ms = window / limit
			return {0, next_refill_in_ms}
		end
	`
	res, err := s.client.Eval(ctx, script, []string{key, key + ":last_refill"}, limit, window.Milliseconds()).Result()
	if err != nil {
		return false, 0, err
	}

	result := res.([]interface{})
	allowed := result[0].(int64) == 1
	retry_after := time.Duration(result[1].(int64)) * time.Millisecond

	return allowed, retry_after, nil
}
