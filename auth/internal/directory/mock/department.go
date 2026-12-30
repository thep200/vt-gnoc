package mock

import (
	"context"

	"auth-svc/internal/directory"
)

type Department struct {
	CreateFunc      func(ctx context.Context, department *directory.Department) error
	GetByIDFunc     func(ctx context.Context, id string) (*directory.Department, error)
	ListFunc        func(ctx context.Context, params directory.ListParams) ([]directory.Department, int64, error)
	UpdateFunc      func(ctx context.Context, in directory.UpdateDepartmentParams) error
	DeleteFunc      func(ctx context.Context, id string) error
	ListUserIDsFunc func(ctx context.Context, departmentID string) ([]string, error)
}

var _ directory.DepartmentStore = (*Department)(nil)

func (m *Department) Create(ctx context.Context, department *directory.Department) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, department)
	}
	return nil
}

func (m *Department) GetByID(ctx context.Context, id string) (*directory.Department, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &directory.Department{ID: id}, nil
}

func (m *Department) List(ctx context.Context, params directory.ListParams) ([]directory.Department, int64, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, params)
	}
	return nil, 0, nil
}

func (m *Department) Update(ctx context.Context, in directory.UpdateDepartmentParams) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, in)
	}
	return nil
}

func (m *Department) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *Department) ListUserIDs(ctx context.Context, departmentID string) ([]string, error) {
	if m.ListUserIDsFunc != nil {
		return m.ListUserIDsFunc(ctx, departmentID)
	}
	return nil, nil
}
