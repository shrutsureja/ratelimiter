# Rate Limiter

This is custom distributed rate limiter implementation using Redis.

The purpose to build this to mimic some part for the lib [rate-limiter-flexible](https://www.npmjs.com/package/rate-limiter-flexible) and use it for rewriting some part of the application from node to go.

# Implementation Details

The package stores the rate limit information in Redis, it stores the token limit in the redis and we have a queue function which then processes the requests based on the rate limit. If the limit is exceeded, the requests stored in a buffered queue are delayed and processed once the rate limit allows. If the queue is full, the requests waits in the queue until there is space available.