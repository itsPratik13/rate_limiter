package main

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/itsPratik13/rate_limiter/internal/limiter"
	"github.com/itsPratik13/rate_limiter/internal/limiter/redis"
)

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "server is working fine"})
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
func RedisBlockRequests(l *limiter.FixedWindowLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "rate_limit:" + c.ClientIP()
		result, err := l.AllowRedisRequest(c.Request.Context(), key)
		if err != nil {
			log.Println("Rate limiter error:", err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"message": "rate limiter error",
			})
			return
		}
		c.Writer.Header().Set("X-Rate-Limit",strconv.FormatInt(result.Limit,10))
		c.Writer.Header().Set("X-Retry-After",strconv.FormatInt(result.RetryAfter,10))
		c.Writer.Header().Set("X-Remaining-Request",strconv.FormatInt(result.Remaining,10))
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
	router.Use(Logger())
	rdb := redis.NewRedisClient()
	defer rdb.Close()
	tokenBucket := limiter.NewLimiter(5, 1)
	redisFixedWindow:=limiter.NewFixedWindowLimiter(rdb,5,10*time.Second)

	router.GET("/tokenBucket", BlockRequests(tokenBucket), health)
	router.GET("/fixedWindow", RedisBlockRequests(redisFixedWindow), health)
	router.Run(":3000")
}
