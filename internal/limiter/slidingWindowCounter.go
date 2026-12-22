package limiter

import (
	"context"
	"embed"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed redis_scripts/sliding_window_counter.lua
var luaScriptSlidingWindowCounter embed.FS

type SlidingWindowCounter struct {
	rDB    *redis.Client
	script *redis.Script
}

// create a new object with this constructor and read lua script
func NewSlidingWindowCounter(rDB *redis.Client) *SlidingWindowCounter {
	content, err := luaScriptSlidingWindowCounter.ReadFile("redis_scripts/sliding_window_counter.lua")
	if err != nil {
		panic(err)
	}
	script:=redis.NewScript(string(content))
	return &SlidingWindowCounter{
		rDB: rDB,
		script: script,
	}
}

func (l *SlidingWindowCounter) AllowRedisRequest(ctx context.Context,
	key string,
	limit int64,
	window time.Duration) (LimiterResult, error) {
		//check input params are valid
		if limit<=0 || window<=0{
			return LimiterResult{}, fmt.Errorf("Limit and Window must be positive")
		}
		//run redis script and get the result
		result,err:=l.script.Run(ctx,l.rDB,[]string{key},window.Milliseconds(),limit).Result()
		if err!=nil{
			return LimiterResult{},err
		}
		values,ok:=result.([]interface{})
		if !ok || len(values)!=4{
			return LimiterResult{}, fmt.Errorf("Type Assertion failed for the redis script")

		}
		count:=values[0].(int64)
		remaining:=values[1].(int64)
		retry:=values[2].(int64)
		estimatedCount:=values[3].(int64)

		log.Printf("Estimated count for this window is %d",estimatedCount)

		isRequestAllowed:=count==1
		return LimiterResult{
			Allowed: isRequestAllowed,
			RetryAfter: retry,
			Remaining: remaining,
			Limit: limit,

		},nil



}
