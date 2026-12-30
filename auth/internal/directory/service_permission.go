package directory

import (
	"context"
	"fmt"
	"strings"
)

type CreatePermissionInput struct {
	Code        string
	Name        string
	Description string
}

type UpdatePermissionInput struct {
	ID          string
	Code        *string
	Name        *string
	Description *string
}

func (s *Service) CreatePermission(ctx context.Context, in CreatePermissionInput) (*Permission, error) {
	code, name := strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if code == "" || name == "" {
		return nil, fmt.Errorf("%w: permission code and name are required", ErrInvalidInput)
	}
	id, err := s.idgen.Gen()
	if err != nil {
		return nil, fmt.Errorf("generate permission id: %w", err)
	}

	permission := &Permission{
		ID:          id,
		Code:        code,
		Name:        name,
		Description: strings.TrimSpace(in.Description),
	}
	if err := s.permissions.Create(ctx, permission); err != nil {
		return nil, err
	}
	return s.permissions.GetByID(ctx, id)
}

func (s *Service) GetPermission(ctx context.Context, id string) (*Permission, error) {
	return s.permissions.GetByID(ctx, id)
}

func (s *Service) ListPermissions(ctx context.Context, limit, offset int, query string) (*Page[Permission], error) {
	params := listParams(limit, offset, query)
	items, total, err := s.permissions.List(ctx, params)
	if err != nil {
		return nil, err
	}
	return newPage(items, total, params), nil
}

func (s *Service) UpdatePermission(ctx context.Context, in UpdatePermissionInput) (*Permission, error) {
	if (in.Code != nil && strings.TrimSpace(*in.Code) == "") || (in.Name != nil && strings.TrimSpace(*in.Name) == "") {
		return nil, fmt.Errorf("%w: permission code and name must not be empty", ErrInvalidInput)
	}

	if err := s.permissions.Update(ctx, UpdatePermissionParams(in)); err != nil {
		return nil, err
	}
	if in.Code != nil {
		s.users.Invalidate(ctx, s.permissionUserIDs(ctx, in.ID)...)
	}
	return s.permissions.GetByID(ctx, in.ID)
}

func (s *Service) DeletePermission(ctx context.Context, id string) error {
	userIDs := s.permissionUserIDs(ctx, id)
	if err := s.permissions.Delete(ctx, id); err != nil {
		return err
	}
	s.users.Invalidate(ctx, userIDs...)

	return nil
}

func (s *Service) permissionUserIDs(ctx context.Context, permissionID string) []string {
	ids, err := s.permissions.ListUserIDs(ctx, permissionID)
	if err != nil {
		s.logger.Warn(ctx, "failed to list permission users for cache invalidation", "permission_id", permissionID, "error", err)
	}
	return ids
}
