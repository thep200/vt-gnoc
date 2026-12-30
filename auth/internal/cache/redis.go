package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"auth-svc/config"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	config *config.Config
	client *redis.Client
}

var _ Cacher = (*Redis)(nil)

func NewRedis(ctx context.Context, config *config.Config) (*Redis, error) {
	r := &Redis{
		config: config,
	}

	if err := r.createClient(ctx); err != nil {
		return nil, fmt.Errorf("failed to create redis client: %w", err)
	}

	return r, nil
}

func (r *Redis) prefix() string {
	return fmt.Sprintf("%s-%s:", r.config.App.Mode, r.config.App.Name)
}

func (r *Redis) rKey(key string) string {
	return fmt.Sprintf("%s%s", r.prefix(), key)
}

func (r *Redis) createClient(ctx context.Context) error {
	cfg := r.config.Redis
	dial := time.Duration(cfg.DialTimeout) * time.Second
	read := time.Duration(cfg.ReadTimeout) * time.Second
	write := time.Duration(cfg.WriteTimeout) * time.Second
	pool := time.Duration(cfg.PoolTimeout) * time.Second

	if nodes := cfg.SentinelNodes(); len(nodes) > 0 {
		r.client = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:       cfg.SentinelMaster,
			SentinelAddrs:    nodes,
			SentinelPassword: cfg.SentinelPassword,
			DB:               0,
			Username:         cfg.Username,
			Password:         cfg.Password,
			PoolSize:         cfg.PoolSize,
			MinIdleConns:     cfg.MinIdleConns,
			MaxRetries:       cfg.MaxRetries,
			DialTimeout:      dial,
			ReadTimeout:      read,
			WriteTimeout:     write,
			PoolTimeout:      pool,
		})

		return r.client.Ping(ctx).Err()
	}

	r.client = redis.NewClient(&redis.Options{
		DB:           0,
		Addr:         cfg.Host + ":" + cfg.Port,
		Username:     cfg.Username,
		Password:     cfg.Password,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		MaxRetries:   cfg.MaxRetries,
		DialTimeout:  dial,
		ReadTimeout:  read,
		WriteTimeout: write,
		PoolTimeout:  pool,
	})

	return r.client.Ping(ctx).Err()
}

func (r *Redis) Del(ctx context.Context, key string) error {
	return r.client.Del(ctx, r.rKey(key)).Err()
}

func (r *Redis) SetEx(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	if value == nil {
		return nil
	}
	err := r.client.Set(ctx, r.rKey(key), value, expiration).Err()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	return nil
}

func (r *Redis) Existed(ctx context.Context, key string) (bool, error) {
	val, err := r.client.Exists(ctx, r.rKey(key)).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return val == 1, nil
}

func (r *Redis) Get(ctx context.Context, key string) ([]byte, error) {
	val, err := r.client.Get(ctx, r.rKey(key)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []byte(val), nil
}

func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *Redis) Close(_ context.Context) error {
	if r.client != nil {
		return r.client.Close()
	}
	return nil
}
