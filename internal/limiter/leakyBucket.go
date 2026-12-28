package limiter

import (
	"context"
	"embed"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed redis_scripts/leaky_bucket.lua
var luaScriptLeakyBucket embed.FS

type LeakyBucket struct {
	rDB    *redis.Client
	script *redis.Script
}

func NewLeakyBucket(rDB *redis.Client) *LeakyBucket {
	content, err := luaScriptLeakyBucket.ReadFile("redis_scripts/leaky_bucket.lua")
	if err != nil {
		panic(err)
	}
	script := redis.NewScript(string(content))
	return &LeakyBucket{
		rDB:    rDB,
		script: script,
	}

}

func (l *LeakyBucket) AllowRedisRequest(ctx context.Context,
	key string,
	limit int64,
	window time.Duration) (LimiterResult, error) {

	if limit <= 0 || window <= 0 {
		return LimiterResult{}, fmt.Errorf("Limit and Window must be positive")
	}
	leakInterval := window.Milliseconds() / limit
	if leakInterval <= 0 {
		return LimiterResult{}, fmt.Errorf(
			"leak interval must be positive",
		)
	}
	//current timestamp in Milliseconds
	currentTimeStamp := time.Now().UnixMilli()

	result, error := l.script.Run(ctx, l.rDB, []string{key}, limit, leakInterval, currentTimeStamp).Result()
	if error != nil {
		return LimiterResult{}, fmt.Errorf("failed to execute leaky bucket script: %w",
			error)
	}
	values, ok := result.([]interface{})
	if !ok || len(values) != 3 {
		return LimiterResult{}, fmt.Errorf(
			"unexpected leaky bucket response: %v",
			result,
		)
	}
	allowed := values[0].(int64) == 1
	remaining := values[1].(int64)
	retryafter := values[2].(int64)
	return LimiterResult{
		Allowed:    allowed,
		Remaining:  remaining,
		RetryAfter: retryafter,
	}, nil

}
