package redisdb

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background() // exported context
var Client *redis.Client

func InitRedis() {

	Client = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis server address
		Password: "",               // No password
		DB:       0,                // Default DB
	})

	// Test connection
	_, err := Client.Ping(Ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}

	log.Println("Redis Connected Successfully")
}
