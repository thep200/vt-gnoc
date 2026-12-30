package cache_test

import (
	"context"
	"testing"

	"auth-svc/config"
	"auth-svc/internal/cache"

	"github.com/stretchr/testify/assert"
)

func Test_Redis_Ping(t *testing.T) {
	ctx := context.Background()
	configLoader := &config.MockLoader{}
	config, _ := configLoader.Load(ctx)
	redisCacher, err := cache.NewRedis(ctx, config)
	if err != nil {
		t.Fatalf("failed to create redis client: %v", err)
	}

	assert.NotNil(t, redisCacher)
}

func Test_Redis_Del(t *testing.T) {
	ctx := context.Background()
	configLoader := &config.MockLoader{}
	config, _ := configLoader.Load(ctx)
	redisCacher, err := cache.NewRedis(ctx, config)
	if err != nil {
		t.Fatalf("failed to create redis client: %v", err)
	}

	err = redisCacher.Del(ctx, "nonexistent_key")
	assert.Nil(t, err)
}
