package directory

import (
	"context"
	"fmt"
	"strings"
)

type CreateRoleInput struct {
	Name          string
	Description   string
	PermissionIDs []string
}

type UpdateRoleInput struct {
	ID          string
	Name        *string
	Description *string
}

func (s *Service) CreateRole(ctx context.Context, in CreateRoleInput) (*Role, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: role name is required", ErrInvalidInput)
	}
	id, err := s.idgen.Gen()
	if err != nil {
		return nil, fmt.Errorf("generate role id: %w", err)
	}

	if err := s.roles.Create(ctx, &Role{
		ID:          id,
		Name:        name,
		Description: strings.TrimSpace(in.Description),
	}); err != nil {
		return nil, err
	}
	if len(in.PermissionIDs) > 0 {
		if err := s.roles.SetPermissions(ctx, id, in.PermissionIDs); err != nil {
			if delErr := s.roles.Delete(ctx, id); delErr != nil {
				s.logger.Error(ctx, "failed to rollback created role", "id", id, "error", delErr)
			}
			return nil, err
		}
	}

	return s.roles.GetByID(ctx, id)
}

func (s *Service) GetRole(ctx context.Context, id string) (*Role, error) {
	return s.roles.GetByID(ctx, id)
}

func (s *Service) ListRoles(ctx context.Context, limit, offset int, query string) (*Page[Role], error) {
	params := listParams(limit, offset, query)
	items, total, err := s.roles.List(ctx, params)
	if err != nil {
		return nil, err
	}
	return newPage(items, total, params), nil
}

func (s *Service) UpdateRole(ctx context.Context, in UpdateRoleInput) (*Role, error) {
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return nil, fmt.Errorf("%w: role name must not be empty", ErrInvalidInput)
	}

	if err := s.roles.Update(ctx, UpdateRoleParams(in)); err != nil {
		return nil, err
	}

	s.invalidateRoleUsers(ctx, in.ID)

	return s.roles.GetByID(ctx, in.ID)
}

func (s *Service) DeleteRole(ctx context.Context, id string) error {
	if id == systemRoleSuperAdmin {
		return fmt.Errorf("%w: system role %q cannot be deleted", ErrInvalidInput, id)
	}
	userIDs := s.roleUserIDs(ctx, id)
	if err := s.roles.Delete(ctx, id); err != nil {
		return err
	}

	s.users.Invalidate(ctx, userIDs...)

	return nil
}

func (s *Service) GetRolePermissions(ctx context.Context, roleID string) ([]Permission, error) {
	return s.roles.ListPermissions(ctx, roleID)
}

// SetRolePermissions replaces all permissions of a role.
func (s *Service) SetRolePermissions(ctx context.Context, roleID string, permissionIDs []string) ([]Permission, error) {
	return s.changeRolePermissions(ctx, roleID, permissionIDs, s.roles.SetPermissions)
}

func (s *Service) AddRolePermissions(ctx context.Context, roleID string, permissionIDs []string) ([]Permission, error) {
	return s.changeRolePermissions(ctx, roleID, permissionIDs, s.roles.AddPermissions)
}

func (s *Service) RemoveRolePermissions(ctx context.Context, roleID string, permissionIDs []string) ([]Permission, error) {
	return s.changeRolePermissions(ctx, roleID, permissionIDs, s.roles.RemovePermissions)
}

func (s *Service) changeRolePermissions(
	ctx context.Context,
	roleID string,
	permissionIDs []string,
	fn func(ctx context.Context, roleID string, permissionIDs []string) error,
) ([]Permission, error) {
	if err := fn(ctx, roleID, permissionIDs); err != nil {
		return nil, err
	}
	s.invalidateRoleUsers(ctx, roleID)

	return s.roles.ListPermissions(ctx, roleID)
}

func (s *Service) invalidateRoleUsers(ctx context.Context, roleID string) {
	s.users.Invalidate(ctx, s.roleUserIDs(ctx, roleID)...)
}

func (s *Service) roleUserIDs(ctx context.Context, roleID string) []string {
	ids, err := s.roles.ListUserIDs(ctx, roleID)
	if err != nil {
		s.logger.Warn(ctx, "failed to list role users for cache invalidation", "role_id", roleID, "error", err)
	}
	return ids
}
