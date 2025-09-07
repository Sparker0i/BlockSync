package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	redis    *redis.Client
	requests int
	window   time.Duration
}

func NewRateLimiter(redisClient *redis.Client, requests int, windowSeconds int) *RateLimiter {
	return &RateLimiter{
		redis:    redisClient,
		requests: requests,
		window:   time.Duration(windowSeconds) * time.Second,
	}
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use IP address as the key, but prefer user ID if authenticated
		key := c.ClientIP()
		if userID, exists := c.Get("user_id"); exists {
			key = fmt.Sprintf("user:%v", userID)
		}

		// Create rate limit key
		rateLimitKey := fmt.Sprintf("rate_limit:%s", key)

		ctx := c.Request.Context()

		// Get current count
		current, err := rl.redis.Get(ctx, rateLimitKey).Int()
		if err != nil && err != redis.Nil {
			// If Redis is down, allow the request
			c.Next()
			return
		}

		if current >= rl.requests {
			// Rate limit exceeded
			c.Header("X-RateLimit-Limit", strconv.Itoa(rl.requests))
			c.Header("X-RateLimit-Remaining", "0")
			
			// Get TTL for reset time
			ttl, _ := rl.redis.TTL(ctx, rateLimitKey).Result()
			if ttl > 0 {
				c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))
			}
			
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"retry_after": int(ttl.Seconds()),
			})
			c.Abort()
			return
		}

		// Increment counter
		pipe := rl.redis.Pipeline()
		pipe.Incr(ctx, rateLimitKey)
		if current == 0 {
			// Set expiration only for new keys
			pipe.Expire(ctx, rateLimitKey, rl.window)
		}
		_, err = pipe.Exec(ctx)
		if err != nil {
			// If Redis operation fails, allow the request
			c.Next()
			return
		}

		// Set rate limit headers
		remaining := rl.requests - current - 1
		if remaining < 0 {
			remaining = 0
		}
		
		c.Header("X-RateLimit-Limit", strconv.Itoa(rl.requests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		
		c.Next()
	}
}

// UserBasedRateLimiter applies different limits based on subscription tier
func (rl *RateLimiter) UserBasedMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			// Apply default rate limit for non-authenticated users
			rl.Middleware()(c)
			return
		}

		// TODO: Get user subscription tier from database
		// For now, apply standard rate limit
		key := fmt.Sprintf("user:%v", userID)
		rateLimitKey := fmt.Sprintf("rate_limit:%s", key)

		ctx := c.Request.Context()

		current, err := rl.redis.Get(ctx, rateLimitKey).Int()
		if err != nil && err != redis.Nil {
			c.Next()
			return
		}

		// Apply tier-based limits
		requests := rl.requests
		// TODO: Adjust requests based on user tier
		// if userTier == "pro" { requests *= 5 }
		// if userTier == "enterprise" { requests *= 10 }

		if current >= requests {
			c.Header("X-RateLimit-Limit", strconv.Itoa(requests))
			c.Header("X-RateLimit-Remaining", "0")
			
			ttl, _ := rl.redis.TTL(ctx, rateLimitKey).Result()
			if ttl > 0 {
				c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))
			}
			
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"retry_after": int(ttl.Seconds()),
			})
			c.Abort()
			return
		}

		pipe := rl.redis.Pipeline()
		pipe.Incr(ctx, rateLimitKey)
		if current == 0 {
			pipe.Expire(ctx, rateLimitKey, rl.window)
		}
		pipe.Exec(ctx)

		remaining := requests - current - 1
		if remaining < 0 {
			remaining = 0
		}
		
		c.Header("X-RateLimit-Limit", strconv.Itoa(requests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		
		c.Next()
	}
}