package cache

import (
	"context"
	"errors"
	"sync"
	"time"
)

type MockMap struct {
	mapp map[string]interface{}
	mu   sync.RWMutex
}

var _ Cacher = (*MockMap)(nil)

func (m *MockMap) SetEx(_ context.Context, key string, value interface{}, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.mapp == nil {
		m.mapp = make(map[string]interface{})
	}
	m.mapp[key] = value
	return nil
}

func (m *MockMap) Existed(_ context.Context, key string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.mapp == nil {
		return false, nil
	}
	_, ok := m.mapp[key]
	return ok, nil
}

func (m *MockMap) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.mapp == nil {
		return nil, errors.New("key not found")
	}
	val, ok := m.mapp[key]
	if !ok {
		return nil, errors.New("key not found")
	}
	strVal, ok := val.([]byte)
	if !ok {
		return nil, errors.New("type assertion to []byte failed")
	}
	return strVal, nil
}

func (m *MockMap) Del(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.mapp == nil {
		return nil
	}
	delete(m.mapp, key)
	return nil
}

func (m *MockMap) SortedSetAdd(_ context.Context, key string, members map[string]int) error {
	return nil
}

func (m *MockMap) SortedSetTopN(_ context.Context, key string, min, max int64) ([]SortedSetKeyVal, error) {
	return nil, nil
}

func (m *MockMap) SortedSetGetScore(_ context.Context, key, member string) (SortedSetKeyVal, error) {
	return SortedSetKeyVal{}, nil
}

func (*MockMap) Close(_ context.Context) error {
	return nil
}
