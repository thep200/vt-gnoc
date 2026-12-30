package policy

import (
	"context"
	"fmt"

	"auth-svc/internal/directory"
	"auth-svc/pkg/log"
)

type directorySource struct {
	logger    log.Logger
	roleStore directory.RoleStore
}

func NewDirectorySource(logger log.Logger, roleRepo directory.RoleStore) *directorySource {
	return &directorySource{
		logger:    logger,
		roleStore: roleRepo,
	}
}

var _ Source = (*directorySource)(nil)

func (s *directorySource) GetPolicy(ctx context.Context) (*Policy, error) {
	rawPolicy, err := s.roleStore.GetPolicy(ctx)
	if err != nil {
		return nil, fmt.Errorf("get policy: %w", err)
	}

	userRoles := make([]UserRole, 0, len(rawPolicy.UserRole))
	rolePermissions := make([]RolePermission, 0, len(rawPolicy.RolePermission))

	for _, ur := range rawPolicy.UserRole {
		userRoles = append(userRoles, UserRole{
			UserID: ur.UserID,
			RoleID: ur.RoleID,
		})
	}
	for _, rp := range rawPolicy.RolePermission {
		rolePermissions = append(rolePermissions, RolePermission{
			RoleID:     rp.RoleID,
			Permission: rp.PermissionID,
		})
	}

	return &Policy{
		UserRole:       userRoles,
		RolePermission: rolePermissions,
	}, nil
}
