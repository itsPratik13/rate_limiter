package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/itsPratik13/rate_limiter/internal/limiter"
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
			c.AbortWithStatusJSON(429,gin.H{"messsage":"too many requests"})
			return
		}
		c.Next()
	}
}
func main() {
	router := gin.Default()

	router.Use(Logger())
	tokenBucket := limiter.NewLimiter(5, 1)

	router.GET("/health", BlockRequests(tokenBucket), health)
	router.Run(":3000")
}
