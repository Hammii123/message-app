
package config

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func ConnectRedis() error {

	err := godotenv.Load("../.env")
	if err != nil {
		return fmt.Errorf("error loading .env file: %w", err)
	}

	redisAddress := os.Getenv("REDIS_ADDR")

	if redisAddress == "" {
		redisAddress = "localhost:6379"
	}

	client := redis.NewClient(&redis.Options{
		Addr: redisAddress,
	})

	ctx := context.Background()

	_, err = client.Ping(ctx).Result()
	if err != nil {
		_ = client.Close()
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	RedisClient = client

	fmt.Println("Redis connected successfully!")

	return nil
}
