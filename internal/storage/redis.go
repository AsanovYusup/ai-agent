package storage

import (
	"context"
	"os"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client
var Ctx = context.Background()

func InitRedis() {
	password := os.Getenv("REDIS_INSTANCE_PASSWORD")
	if password == "null" {
		password = ""
	}

	Redis = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_INSTANCE_HOST") + ":" + os.Getenv("REDIS_INSTANCE_PORT"),
		Password: password,
		DB:       0,
	})
}
