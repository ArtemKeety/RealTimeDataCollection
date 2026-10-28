package database

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient() (*redis.Client, error) {
	opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		log.Printf("Redis failed: %v", err)
		return nil, err
	}
	client := redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Redis Ping failed: %v", err)
		_ = client.Close()
		return nil, err
	}
	log.Println("Redis connection established successfully.")
	return client, nil
}

func CloseRedisClient(r *redis.Client) {
	if err := r.Close(); err != nil {
		log.Fatalf("error with shutdown Redis %v", err)
		return
	}
	log.Println("Success shutdown Redis")
}
