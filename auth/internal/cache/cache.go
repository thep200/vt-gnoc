// Package cache provides an interface and utility functions for caching data, including support for sorted sets.
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"auth-svc/pkg/log"

	"golang.org/x/sync/singleflight"
)

type SortedSetKeyVal struct {
	Key   string
	Score int
	Rank  int
}

type Cacher interface {
	SetEx(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Existed(ctx context.Context, key string) (bool, error)
	Get(ctx context.Context, key string) ([]byte, error)
	Del(ctx context.Context, key string) error
}

func Aside[T any](
	ctx context.Context,
	operation string,
	cacher Cacher,
	logger log.Logger,
	sg *singleflight.Group,
	fn func() (T, error),
	key string,
	ttl time.Duration,
) (T, error) {
	val, err := cacher.Get(ctx, key)
	if err != nil {
		logger.Warn(ctx, fmt.Sprintf("[%s] get from cache err: %v", operation, err))
	}
	if len(val) != 0 {
		var cached T
		if err := json.Unmarshal(val, &cached); err == nil {
			return cached, nil
		}
	}

	var zero T
	result, err, _ := sg.Do(key, func() (interface{}, error) {
		data, err := fn()
		if err != nil {
			return zero, err
		}

		rv := reflect.ValueOf(data)
		if !rv.IsValid() || rv.IsZero() {
			return zero, err
		}

		go func() {
			ctxTimeout, cancel := context.WithTimeout(context.Background(), time.Second*5)
			defer cancel()

			marshaledData, err := json.Marshal(data)
			if err != nil {
				logger.Error(ctxTimeout, fmt.Sprintf("[%s] marshal for cache err: %v", operation, err))
				return
			}
			if err := cacher.SetEx(ctxTimeout, key, marshaledData, ttl); err != nil {
				logger.Error(ctxTimeout, fmt.Sprintf("[%s] set to cache err: %v", operation, err))
			}
		}()

		return data, nil
	})

	if err != nil {
		return zero, err
	}
	return result.(T), nil
}
