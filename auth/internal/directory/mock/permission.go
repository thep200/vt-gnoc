package mock

import (
	"context"

	"auth-svc/internal/directory"
)

type Permission struct {
	CreateFunc      func(ctx context.Context, permission *directory.Permission) error
	GetByIDFunc     func(ctx context.Context, id string) (*directory.Permission, error)
	ListFunc        func(ctx context.Context, params directory.ListParams) ([]directory.Permission, int64, error)
	UpdateFunc      func(ctx context.Context, in directory.UpdatePermissionParams) error
	DeleteFunc      func(ctx context.Context, id string) error
	ListUserIDsFunc func(ctx context.Context, permissionID string) ([]string, error)
}

var _ directory.PermissionStore = (*Permission)(nil)

func (m *Permission) Create(ctx context.Context, permission *directory.Permission) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, permission)
	}
	return nil
}

func (m *Permission) GetByID(ctx context.Context, id string) (*directory.Permission, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &directory.Permission{ID: id}, nil
}

func (m *Permission) List(ctx context.Context, params directory.ListParams) ([]directory.Permission, int64, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, params)
	}
	return nil, 0, nil
}

func (m *Permission) Update(ctx context.Context, in directory.UpdatePermissionParams) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, in)
	}
	return nil
}

func (m *Permission) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *Permission) ListUserIDs(ctx context.Context, permissionID string) ([]string, error) {
	if m.ListUserIDsFunc != nil {
		return m.ListUserIDsFunc(ctx, permissionID)
	}
	return nil, nil
}
