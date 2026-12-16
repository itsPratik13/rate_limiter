package redis

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient() *redis.Client{
	rDB:=redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		Password: "",
		DB: 0,
	})
	ctx:=context.Background()
	err:=rDB.Ping(ctx).Err()
	if err!=nil{
		log.Fatal("Failed to connect to redis: ",err)
	}
	log.Println("Redis connected successfully")
	return rDB

}