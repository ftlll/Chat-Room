package server

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func initRedis() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Test the connection
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Cannot connect to Redis: %v\n", err)
		panic(err)
	}
	fmt.Printf("Successfully connected to Redis! %s\n", pong)
	return rdb
}
