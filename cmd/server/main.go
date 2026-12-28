package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/itsPratik13/rate_limiter/config"
	"github.com/itsPratik13/rate_limiter/internal/limiter"
	"github.com/itsPratik13/rate_limiter/internal/limiterinterface"

	"github.com/itsPratik13/rate_limiter/internal/limiter/rules"
)

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "server is working fine",
		"port":    os.Getenv("PORT"),
	})
}
func SlidingLog(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "You are on Sliding Log Rate Limiter route"})
}
func SlidingWindowCounter(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "You are on Sliding Window Rate Limiter route"})
}
func FixedWindow(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "You are on Fixed Window Rate Limiter route"})
}
func LeakyBucket(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "You are on Leaky Bucket Limiter route"})

}
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// before the request comes
		log.Println("Request:", c.Request.Method, c.Request.URL.Path)

		c.Next()
		log.Println("Response: ", c.Writer.Status())
	}

}
func BlockRequests(l *limiter.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.AllowRequest() {
			c.AbortWithStatusJSON(429, gin.H{"messsage": "too many requests"})
			return
		}
		c.Next()
	}
}
func RedisBlockRequests(l limiterinterface.RateLimiterInterface, m *rules.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		allRules := m.GetRules()
		var matchedRule *rules.Rule
		for i := range allRules {
			if allRules[i].Route == c.Request.URL.Path {
				matchedRule = &allRules[i]
				break
			}

		}
		if matchedRule == nil {
			c.AbortWithStatusJSON(500, gin.H{
				"message": "no rate limit rule found",
			})
			return
		}
		limit := int64(matchedRule.Limit)
		window, errorfound := time.ParseDuration(matchedRule.Window)
		if errorfound != nil {
			log.Println("Invalid window:", errorfound)
			c.AbortWithStatusJSON(500, gin.H{
				"message": "invalid rate limit configuration",
			})
			return
		}
		var key string
		switch matchedRule.KeyType {
		case "ip":
			key = "rate_limit:" + matchedRule.Route + ":" + c.ClientIP()
			log.Printf(
				"ClientIP=%s | Route=%s | RedisKey=%s",
				c.ClientIP(),
				matchedRule.Route,
				key,
			)

		default:
			c.AbortWithStatusJSON(500, gin.H{
				"message": "unsupported key type",
			})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		result, err := l.AllowRedisRequest(ctx, key, limit, window)
		if err != nil {
			log.Println("Rate limiter error:", err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"message": "rate limiter error",
			})
			return
		}
		c.Writer.Header().Set("X-Rate-Limit", strconv.FormatInt(result.Limit, 10))
		c.Writer.Header().Set("X-Retry-After", strconv.FormatInt(result.RetryAfter, 10))
		c.Writer.Header().Set("X-Remaining-Request", strconv.FormatInt(result.Remaining, 10))
		if !result.Allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"message": "too many requests",
			})
			return
		}

		c.Next()

	}
}

func main() {
	router := gin.Default()
	//trust local reverse proxy we setup
	ok := router.SetTrustedProxies([]string{
		"127.0.0.1",
		"::1",
	})
	if ok != nil {
		log.Fatal(ok)
	}
	router.Use(Logger())
	rdb := redis.NewRedisClient()
	defer rdb.Close()
	manager, err := rules.CreateManager("../../config/rules.yaml")
	if err != nil {
		log.Fatal(err)
	}
	stop := make(chan struct{})
	defer close(stop)
	err = manager.StartReloadWorker(5*time.Second, stop)
	if err != nil {
		log.Fatal(err)
	}
	// check if we are using correct interface during compilation
	var _ limiterinterface.RateLimiterInterface = (*limiter.FixedWindowLimiter)(nil)
	var _ limiterinterface.RateLimiterInterface = (*limiter.LeakyBucket)(nil)
	var _ limiterinterface.RateLimiterInterface = (*limiter.SlidingLogLimiter)(nil)
	var _ limiterinterface.RateLimiterInterface = (*limiter.SlidingWindowCounter)(nil)

	//tokenBucket := limiter.NewLimiter(5, 1)
	redisFixedWindow := limiter.NewFixedWindowLimiter(rdb)
	redisSlidingLog := limiter.NewSlidingLogLimiter(rdb)
	redisSlidingWindowCounter := limiter.NewSlidingWindowCounter(rdb)
	redisLeakyBucket := limiter.NewLeakyBucket(rdb)

	router.GET("/health",health)
	//router.GET("/tokenBucket", BlockRequests(tokenBucket), health)
	router.GET("/fixedWindow", RedisBlockRequests(redisFixedWindow, manager), FixedWindow)
	router.GET("/slidingLog", RedisBlockRequests(redisSlidingLog, manager), SlidingLog)
	router.GET("/slidingWindowCounter", RedisBlockRequests(redisSlidingWindowCounter, manager), SlidingWindowCounter)
	router.GET("/leakyBucket", RedisBlockRequests(redisLeakyBucket, manager), LeakyBucket)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"

	}
	router.Run(":" + port)
}
