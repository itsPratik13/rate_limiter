package limiter

import (
	"context"
	"embed"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed redis_scripts/fixed_window.lua

var luaScript embed.FS

type FixedWindowLimiter struct {
	rDB    *redis.Client
	
	script *redis.Script
}
type FixedWindowLimiterResult struct {
	Allowed    bool
	RetryAfter int64
	Remaining  int64
	Limit      int64
}

func NewFixedWindowLimiter(rDB *redis.Client) *FixedWindowLimiter {
	//read the lua script
	content, err := luaScript.ReadFile("redis_scripts/fixed_window.lua")
	if err != nil {
		panic(err)
	}
	script := redis.NewScript(string(content))

	return &FixedWindowLimiter{
		rDB:    rDB,
		script: script,
	}

}
func (l *FixedWindowLimiter) AllowRedisRequest(ctx context.Context, key string,limit int64,window time.Duration) (FixedWindowLimiterResult, error) {
	result, err := l.script.Run(ctx, l.rDB, []string{key},window.Seconds(),limit).Result()

	if err != nil {
		return FixedWindowLimiterResult{
			Allowed: false,
			RetryAfter: 0,
			Remaining: 0,
			
		}, err
	}
	//return count <= l.limit, nil
	values := result.([]interface{})
	count := values[0].(int64)
	remaining := values[1].(int64)
	ttl := values[2].(int64)
	allowed := count <= limit

	return FixedWindowLimiterResult{
		Allowed:    allowed,
		Limit: limit,
		Remaining:  remaining,
		RetryAfter: ttl,
	},nil

}
