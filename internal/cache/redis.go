package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedis(addr, password string, db int) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
		PoolSize: 20,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("gagal terhubung ke Redis: %w", err)
	}

	return client, nil
}

// Set menyimpan data ke Redis dengan batas waktu.
func Set(ctx context.Context, client *redis.Client, key string, value string, expiration time.Duration) error {
	return client.Set(ctx, key, value, expiration).Err()
}

// Get mengambil data dari Redis.
func Get(ctx context.Context, client *redis.Client, key string) (string, error) {
	return client.Get(ctx, key).Result()
}

// Delete menghapus data dari Redis.
func Delete(ctx context.Context, client *redis.Client, key string) error {
	return client.Del(ctx, key).Err()
}
