package redis

import (
	"context"
	"os"

	redis_client "github.com/redis/go-redis/v9"
)

var Client *redis_client.Client

func InitRedis() error {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	Client = redis_client.NewClient(&redis_client.Options{
		Addr: redisAddr,
	})

	return Client.Ping(context.Background()).Err()
}

func CloseRedis() error {
	if Client != nil {
		return Client.Close()
	}
	return nil
}
