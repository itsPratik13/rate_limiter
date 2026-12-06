package limiter

import (
	"context"
	"embed"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed redis/fixed_window.lua

var luaScript embed.FS

type FixedWindowLimiter struct {
	rDB   *redis.Client
	limit  int64 //max request
	window time.Duration
	script *redis.Script
}

func NewFixedWindowLimiter(rDB*redis.Client,limit int64,window time.Duration) *FixedWindowLimiter{
	//read the lua script 
	content,err:=luaScript.ReadFile("redis/fixed_window.lua")
	if err!=nil{
		panic(err)
	}
	script:=redis.NewScript(string(content))

	return &FixedWindowLimiter{
		rDB: rDB,
		limit: limit,
		window: window,
		script: script,
	}

}
func (l *FixedWindowLimiter) AllowRedisRequest(ctx context.Context,key string)(bool,error){
	count,err:=l.script.Run(ctx,l.rDB,[]string{key},int64(l.window.Seconds())).Int64()

	if err!=nil{
		return false,err
	}
	return count<=l.limit,nil

}
