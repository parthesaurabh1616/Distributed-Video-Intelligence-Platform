package redisstore

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Store holds live camera state in Redis with a short TTL.
type Store struct {
	client *redis.Client
}

func New(addr string) *Store {
	return &Store{
		client: redis.NewClient(&redis.Options{
			Addr:         addr,
			DialTimeout:  3 * time.Second,
			ReadTimeout:  1 * time.Second,
			WriteTimeout: 1 * time.Second,
		}),
	}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *Store) SetCameraState(ctx context.Context, cameraID string, threat bool) {
	val := "clear"
	if threat {
		val = "threat"
	}
	s.client.Set(ctx, fmt.Sprintf("cam:state:%s", cameraID), val, 30*time.Second)
}

func (s *Store) Close() error { return s.client.Close() }
