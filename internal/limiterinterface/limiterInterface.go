package limiterinterface

import (
	"context"
	"time"

	"github.com/itsPratik13/rate_limiter/internal/limiter"
)

type RateLimiterInterface interface {
	AllowRedisRequest(
		ctx context.Context,
		key string,
		limit int64,
		window time.Duration,
	)(limiter.LimiterResult,error)

	
}
type SlidingLogInterface interface{
	AllowSlidingLog(
		ctx context.Context,
		key string,
		limit int64,
		window time.Duration,
	)(limiter.LimiterResult,error)
}