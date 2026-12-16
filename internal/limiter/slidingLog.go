package limiter

import (
	"context"
	"embed"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

//go:embed redis_scripts/sliding_window.lua
var luaScriptSlidingWindow embed.FS

type SlidingLogLimiter struct {
	rDB    *redis.Client
	script *redis.Script
}



func NewSlidingLogLimiter(rDB *redis.Client) *SlidingLogLimiter {
	content, err := luaScriptSlidingWindow.ReadFile("redis_scripts/sliding_window.lua")
	if err != nil {
		panic(err)
	}
	script := redis.NewScript(string(content))
	return &SlidingLogLimiter{
		rDB:    rDB,
		script: script,
	}
}

func (l *SlidingLogLimiter) AllowRedisRequest(ctx context.Context,
	key string,
	limit int64,
	window time.Duration) (LimiterResult, error) {
	//checking if input params are valid
	if limit <= 0 || window <= 0 {
		return LimiterResult{}, fmt.Errorf("Limit and window must be positive values")

	}
	//run the redis-script and get the results
	result, err := l.script.Run(ctx, l.rDB, []string{key + ":requests", key + ":sequence"}, window.Microseconds(), limit).Result()
	if err != nil {
		return LimiterResult{}, err
	}

	values, ok := result.([]interface{})
	if !ok || len(values) != 4 {
		return LimiterResult{}, fmt.Errorf("Type Assertion failed, invalid sliding log response ")
	}
	count := values[0].(int64)
	limitValue := values[1].(int64)
	remaining := values[2].(int64)
	retryAfter := values[3].(int64)

	isRequestAllowed := count == 1
	return LimiterResult{
		Allowed:    isRequestAllowed,
		RetryAfter: retryAfter,
		Limit:      limitValue,
		Remaining:  remaining,
	}, nil

}
