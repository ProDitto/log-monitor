package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RateLimitMiddleware creates a middleware for rate limiting based on tenant ID.
// It uses the token bucket algorithm implemented in Redis.
func RateLimitMiddleware(client *redis.Client, rps int, burst int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantID, ok := r.Context().Value(TenantIDKey).(uuid.UUID)
			if !ok {
				http.Error(w, "Internal Server Error: Tenant ID not found in context", http.StatusInternalServerError)
				return
			}

			key := fmt.Sprintf("rate_limit:%s", tenantID.String())

			// Using Redis TIME command to get server time for consistency
			now, err := client.Time(r.Context()).Result()
			if err != nil {
				http.Error(w, "Internal Server Error: Could not contact rate limiter", http.StatusInternalServerError)
				return
			}
			nowFloat := float64(now.Unix()) + float64(now.Nanosecond())/1e9

			// Using a Lua script for atomicity
			// KEYS[1]: the rate limit key for the tenant
			// ARGV[1]: rate (tokens per second)
			// ARGV[2]: capacity (burst size)
			// ARGV[3]: current timestamp (float)
			// ARGV[4]: requested tokens (usually 1)
			// Returns: 0 if allowed, 1 if denied
			script := `
                local key = KEYS[1]
                local rate = tonumber(ARGV[1])
                local capacity = tonumber(ARGV[2])
                local now = tonumber(ARGV[3])
                local requested = tonumber(ARGV[4])

                local res = redis.call('HGETALL', key)
                local last_tokens = tonumber(res[2])
                local last_refreshed = tonumber(res[4])

                if last_tokens == nil then
                    last_tokens = capacity
                    last_refreshed = now
                end

                local delta = math.max(0, now - last_refreshed)
                local filled_tokens = math.min(capacity, last_tokens + (delta * rate))
                
                if filled_tokens < requested then
                    return 1 -- Denied
                else
                    local new_tokens = filled_tokens - requested
                    redis.call('HSET', key, 'tokens', new_tokens, 'refreshed', now)
                    return 0 -- Allowed
                end
            `
			res, err := client.Eval(r.Context(), script, []string{key}, rps, burst, nowFloat, 1).Result()
			if err != nil {
				http.Error(w, "Internal Server Error: Rate limiter failed", http.StatusInternalServerError)
				return
			}

			if res.(int64) == 1 {
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

