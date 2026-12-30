package directory

import (
	"context"
	"fmt"
	"strings"
)

type CreateDepartmentInput struct {
	Name        string
	Description string
}

type UpdateDepartmentInput struct {
	ID          string
	Name        *string
	Description *string
}

func (s *Service) CreateDepartment(ctx context.Context, in CreateDepartmentInput) (*Department, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: department name is required", ErrInvalidInput)
	}
	id, err := s.idgen.Gen()
	if err != nil {
		return nil, fmt.Errorf("generate department id: %w", err)
	}

	if err := s.departments.Create(ctx, &Department{
		ID:          id,
		Name:        name,
		Description: strings.TrimSpace(in.Description),
	}); err != nil {
		return nil, err
	}
	return s.departments.GetByID(ctx, id)
}

func (s *Service) GetDepartment(ctx context.Context, id string) (*Department, error) {
	return s.departments.GetByID(ctx, id)
}

func (s *Service) ListDepartments(ctx context.Context, limit, offset int, query string) (*Page[Department], error) {
	params := listParams(limit, offset, query)
	items, total, err := s.departments.List(ctx, params)
	if err != nil {
		return nil, err
	}
	return newPage(items, total, params), nil
}

func (s *Service) UpdateDepartment(ctx context.Context, in UpdateDepartmentInput) (*Department, error) {
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return nil, fmt.Errorf("%w: department name must not be empty", ErrInvalidInput)
	}
	if err := s.departments.Update(ctx, UpdateDepartmentParams(in)); err != nil {
		return nil, err
	}
	s.users.Invalidate(ctx, s.departmentUserIDs(ctx, in.ID)...)
	return s.departments.GetByID(ctx, in.ID)
}

func (s *Service) DeleteDepartment(ctx context.Context, id string) error {
	userIDs := s.departmentUserIDs(ctx, id)
	if err := s.departments.Delete(ctx, id); err != nil {
		return err
	}
	s.users.Invalidate(ctx, userIDs...)
	return nil
}

func (s *Service) departmentUserIDs(ctx context.Context, departmentID string) []string {
	ids, err := s.departments.ListUserIDs(ctx, departmentID)
	if err != nil {
		s.logger.Warn(ctx, "failed to list department users for cache invalidation", "department_id", departmentID, "error", err)
	}
	return ids
}
