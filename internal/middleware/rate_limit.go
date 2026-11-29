package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var rateLimitScript = redis.NewScript(`
    local current = redis.call("INCR", KEYS[1])

    if current == 1 then
        redis.call("PEXPIRE", KEYS[1], ARGV[1])
    end

    local ttl = redis.call("PTTL", KEYS[1])

    return {current, ttl}
`)

func RateLimit(redisClient *redis.Client, keyPrefix string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "rate_limit:" + keyPrefix + ":" + c.ClientIP()

		result, err := rateLimitScript.Run(
			c.Request.Context(),
			redisClient,
			[]string{key},
			window.Milliseconds(),
		).Slice()

		if err != nil {
			slog.Error("rate limit redis error", "error", err)

			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"message": "service temporarily unavailable",
			})
			return
		}

		count := result[0].(int64)
		ttl := result[1].(int64)

		if count > int64(limit) {
			retryAfter := int64(math.Ceil(float64(ttl) / 1000))

			c.Header("Retry-After", strconv.FormatInt(retryAfter, 10))

			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"message": "too many requests",
			})
			return
		}

		c.Next()
	}
}

func RateLimitByEmail(redisClient *redis.Client, keyPrefix string, limit int, window time.Duration, secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Next()
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewReader(body))

		var payload struct {
			Email string `json:"email"`
		}

		if err := json.Unmarshal(body, &payload); err != nil {
			c.Next()
			return
		}

		email := strings.ToLower(strings.TrimSpace(payload.Email))
		if email == "" {
			c.Next()
			return
		}

		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(email))

		emailHash := hex.EncodeToString(mac.Sum(nil))
		key := "rate_limit:" + keyPrefix + ":" + emailHash

		result, err := rateLimitScript.Run(
			c.Request.Context(),
			redisClient,
			[]string{key},
			window.Milliseconds(),
		).Slice()

		if err != nil {
			slog.Error("rate limit redis error", "error", err)

			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"message": "service temporarily unavailable",
			})
			return
		}

		count := result[0].(int64)
		ttl := result[1].(int64)

		if count > int64(limit) {
			retryAfter := int64(math.Ceil(float64(ttl) / 1000))

			c.Header("Retry-After", strconv.FormatInt(retryAfter, 10))

			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"message": "too many requests",
			})
			return
		}

		c.Next()
	}
}

func RateLimitByUser(redisClient *redis.Client, keyPrefix string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)

		key := "rate_limit:" + keyPrefix + ":" + userID

		result, err := rateLimitScript.Run(
			c.Request.Context(),
			redisClient,
			[]string{key},
			window.Milliseconds(),
		).Slice()

		if err != nil {
			slog.Error("rate limit redis error", "error", err)

			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"message": "service temporarily unavailable",
			})
			return
		}

		count := result[0].(int64)
		ttl := result[1].(int64)

		if count > int64(limit) {
			retryAfter := int64(math.Ceil(float64(ttl) / 1000))

			c.Header("Retry-After", strconv.FormatInt(retryAfter, 10))

			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"message": "too many requests",
			})
			return
		}

		c.Next()
	}
}
