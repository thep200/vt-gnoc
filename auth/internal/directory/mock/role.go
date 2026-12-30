package mock

import (
	"context"

	"auth-svc/internal/directory"
)

type Role struct {
	CreateFunc                      func(ctx context.Context, role *directory.Role) error
	GetByIDFunc                     func(ctx context.Context, id string) (*directory.Role, error)
	ListFunc                        func(ctx context.Context, params directory.ListParams) ([]directory.Role, int64, error)
	UpdateFunc                      func(ctx context.Context, in directory.UpdateRoleParams) error
	DeleteFunc                      func(ctx context.Context, id string) error
	ListPermissionsFunc             func(ctx context.Context, roleID string) ([]directory.Permission, error)
	SetPermissionsFunc              func(ctx context.Context, roleID string, permissionIDs []string) error
	AddPermissionsFunc              func(ctx context.Context, roleID string, permissionIDs []string) error
	RemovePermissionsFunc           func(ctx context.Context, roleID string, permissionIDs []string) error
	ListUserIDsFunc                 func(ctx context.Context, roleID string) ([]string, error)
	GetAllBindingRolePermissionFunc func(ctx context.Context) (*directory.Policy, error)
}

var _ directory.RoleStore = (*Role)(nil)

func (m *Role) Create(ctx context.Context, role *directory.Role) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, role)
	}
	return nil
}

func (m *Role) GetByID(ctx context.Context, id string) (*directory.Role, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &directory.Role{ID: id}, nil
}

func (m *Role) List(ctx context.Context, params directory.ListParams) ([]directory.Role, int64, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, params)
	}
	return nil, 0, nil
}

func (m *Role) Update(ctx context.Context, in directory.UpdateRoleParams) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, in)
	}
	return nil
}

func (m *Role) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *Role) ListPermissions(ctx context.Context, roleID string) ([]directory.Permission, error) {
	if m.ListPermissionsFunc != nil {
		return m.ListPermissionsFunc(ctx, roleID)
	}
	return nil, nil
}

func (m *Role) SetPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	if m.SetPermissionsFunc != nil {
		return m.SetPermissionsFunc(ctx, roleID, permissionIDs)
	}
	return nil
}

func (m *Role) AddPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	if m.AddPermissionsFunc != nil {
		return m.AddPermissionsFunc(ctx, roleID, permissionIDs)
	}
	return nil
}

func (m *Role) RemovePermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	if m.RemovePermissionsFunc != nil {
		return m.RemovePermissionsFunc(ctx, roleID, permissionIDs)
	}
	return nil
}

func (m *Role) ListUserIDs(ctx context.Context, roleID string) ([]string, error) {
	if m.ListUserIDsFunc != nil {
		return m.ListUserIDsFunc(ctx, roleID)
	}
	return nil, nil
}

func (m *Role) GetPolicy(ctx context.Context) (*directory.Policy, error) {
	if m.GetAllBindingRolePermissionFunc != nil {
		return m.GetAllBindingRolePermissionFunc(ctx)
	}
	return &directory.Policy{}, nil
}
