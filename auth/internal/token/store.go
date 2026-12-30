package token

import (
	"context"
)

type Store interface {
	Create(ctx context.Context, record *Record) error
	Find(ctx context.Context, id string) (*Record, error)
	Revoke(ctx context.Context, id string) error
	Rotate(ctx context.Context, rfTokenID string, newRecord *Record) error
	List(ctx context.Context, filter ListFilter) ([]AdminRecord, int64, error)
}

type MockStore struct {
	CreateFunc func(ctx context.Context, record *Record) error
	FindFunc   func(ctx context.Context, id string) (*Record, error)
	RevokeFunc func(ctx context.Context, id string) error
	RotateFunc func(ctx context.Context, rfTokenID string, newRecord *Record) error
	ListFunc   func(ctx context.Context, filter ListFilter) ([]AdminRecord, int64, error)
}

var _ Store = (*MockStore)(nil)

func (m *MockStore) Create(ctx context.Context, record *Record) error {
	return m.CreateFunc(ctx, record)
}

func (m *MockStore) Find(ctx context.Context, id string) (*Record, error) {
	return m.FindFunc(ctx, id)
}

func (m *MockStore) Revoke(ctx context.Context, id string) error {
	return m.RevokeFunc(ctx, id)
}

func (m *MockStore) Rotate(ctx context.Context, rfTokenID string, newRecord *Record) error {
	return m.RotateFunc(ctx, rfTokenID, newRecord)
}

func (m *MockStore) List(ctx context.Context, filter ListFilter) ([]AdminRecord, int64, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, filter)
	}
	return nil, 0, nil
}
