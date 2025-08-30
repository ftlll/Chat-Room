package main

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client
var ctx = context.Background()

func main() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	defer rdb.Close()

	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("Successfully connected to Redis!", pong)

	err = rdb.Set(ctx, "mykey", "hello from go-redis", 0).Err()
	if err != nil {
		panic(err)
	}

	val, err := rdb.Get(ctx, "mykey").Result()
	if err == redis.Nil {
		fmt.Println("mykey does not exist")
	} else if err != nil {
		panic(err)
	} else {
		fmt.Println("mykey:", val)
	}

	err = rdb.Incr(ctx, "mycounter").Err()
	if err != nil {
		panic(err)
	}
	counter, err := rdb.Get(ctx, "mycounter").Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("counter:", counter)

	err = rdb.LPush(ctx, "mylist", "apple", "banana", "cherry").Err()
	if err != nil {
		panic(err)
	}
	fruits, err := rdb.LRange(ctx, "mylist", 0, -1).Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("fruits in mylist:", fruits)
}
