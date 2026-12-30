package authz

import "context"

const RoleSuperAdmin = "super_admin"

type Authorizer interface {
	HasRole(ctx context.Context, userID string, roleID string) bool
	CheckPermission(ctx context.Context, userID string, permission string) bool
}

type MockAuthorizer struct {
	HasRoleFunc         func(ctx context.Context, userID string, roleID string) bool
	CheckPermissionFunc func(ctx context.Context, userID string, permission string) bool
}

var _ Authorizer = (*MockAuthorizer)(nil)

func (m *MockAuthorizer) CheckPermission(ctx context.Context, userID string, permission string) bool {
	if m.CheckPermissionFunc != nil {
		return m.CheckPermissionFunc(ctx, userID, permission)
	}
	return false
}

func (m *MockAuthorizer) HasRole(ctx context.Context, userID string, roleID string) bool {
	if m.HasRoleFunc != nil {
		return m.HasRoleFunc(ctx, userID, roleID)
	}
	return false
}
