package cache_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"auth-svc/internal/cache"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"golang.org/x/sync/singleflight"
)

type testData struct {
	ID   int
	Name string
}

func Test_Aside_HIT(t *testing.T) {
	ctx := context.Background()
	cacher := &cache.MockMap{}
	logger := &log.MockLogger{}
	sg := &singleflight.Group{}

	expected := testData{ID: 1, Name: "Test"}
	cachedData, _ := json.Marshal(expected)

	cacher.SetEx(ctx, "test_key", string(cachedData), 10)

	result, err := cache.Aside(
		ctx,
		"Test_Aside_HIT",
		cacher,
		logger,
		sg,
		func() (testData, error) { return expected, nil },
		"test_key",
		10,
	)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	assert.Equal(t, expected, result)
	assert.Equal(t, 1, expected.ID)
	assert.Equal(t, "Test", expected.Name)

	tryFromCache, err := cacher.Get(ctx, "test_key")
	if err != nil {
		t.Fatalf("Expected no error when getting from cache, got %v", err)
	}
	var fromCache testData
	_ = json.Unmarshal([]byte(tryFromCache), &fromCache)
	assert.Equal(t, expected, fromCache)
}

func Test_Aside_Singleflight(t *testing.T) {
	var (
		ctx    = context.Background()
		cacher = &cache.MockMap{}
		logger = &log.MockLogger{}
		sg     = &singleflight.Group{}

		callCount       int
		numOfGoroutines = 5
		wg              sync.WaitGroup
		errs            = make([]error, 0, 5)
		results         = make([]testData, 0, 5)
	)

	for i := 0; i < numOfGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			result, err := cache.Aside(
				ctx,
				"Test_Aside_Singleflight",
				cacher,
				logger,
				sg,
				func() (testData, error) {
					callCount++
					time.Sleep(10 * time.Millisecond)
					return testData{ID: 1, Name: "Singleflight"}, nil
				},
				"singleflight_key",
				10,
			)
			if err != nil {
				errs = append(errs, err)
				return
			}
			results = append(results, result)
		}()
	}

	wg.Wait()

	if len(errs) > 0 || len(results) != numOfGoroutines {
		t.Fatalf("Expected no errors, got %v", errs)
	}

	assert.Equal(t, 1, callCount)
}
