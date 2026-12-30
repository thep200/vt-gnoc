package authz

import (
	"context"
	"slices"

	"auth-svc/internal/directory"
	"auth-svc/pkg/log"
)

type PermissionChecker struct {
	logger log.Logger
	users  directory.UserStore
}

var _ Authorizer = (*PermissionChecker)(nil)

func NewPermissionChecker(logger log.Logger, users directory.UserStore) *PermissionChecker {
	return &PermissionChecker{
		logger: logger,
		users:  users,
	}
}

func (c *PermissionChecker) CheckPermission(ctx context.Context, userID string, permission string) bool {
	if userID == "" || permission == "" {
		return false
	}
	codes, err := c.users.ListPermissionCodes(ctx, userID)
	if err != nil {
		c.logger.Error(ctx, "failed to load user permissions", "user_id", userID, "permission", permission, "error", err)
		return false
	}
	return slices.Contains(codes, permission)
}

func (c *PermissionChecker) HasRole(ctx context.Context, userID string, roleID string) bool {
	if userID == "" || roleID == "" {
		return false
	}
	user, err := c.users.GetByID(ctx, userID)
	if err != nil {
		c.logger.Error(ctx, "failed to load user roles", "user_id", userID, "role_id", roleID, "error", err)
		return false
	}
	if user.Status != directory.UserStatusActive {
		return false
	}
	return slices.ContainsFunc(user.Roles, func(r directory.Role) bool { return r.ID == roleID })
}
