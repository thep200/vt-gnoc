package directory

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type CreateUserInput struct {
	Email          string
	Username       string
	FullName       string
	Password       string
	Status         string
	MustChangePass bool
	DepartmentID   string
	RoleIDs        []string
}

type UpdateUserInput struct {
	ID       string
	Email    *string
	FullName *string
	Status   *string
}

func (s *Service) CreateUser(ctx context.Context, in CreateUserInput) (*User, error) {
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		return nil, fmt.Errorf("%w: username is required", ErrInvalidInput)
	}
	if in.Status == "" {
		in.Status = UserStatusActive
	}
	if err := validateStatus(in.Status); err != nil {
		return nil, err
	}

	hash, err := hashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	id, err := s.idgen.Gen()
	if err != nil {
		return nil, fmt.Errorf("generate user id: %w", err)
	}

	if err := s.users.Create(ctx, CreateUserParams{
		ID:             id,
		Email:          strings.TrimSpace(in.Email),
		Username:       in.Username,
		FullName:       strings.TrimSpace(in.FullName),
		Password:       hash,
		Status:         in.Status,
		MustChangePass: in.MustChangePass,
		DepartmentID:   in.DepartmentID,
		RoleIDs:        in.RoleIDs,
	}); err != nil {
		return nil, err
	}

	return s.users.GetByID(ctx, id)
}

func (s *Service) GetUser(ctx context.Context, id string) (*User, error) {
	return s.users.GetByID(ctx, id)
}

func (s *Service) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	return s.users.GetByUsername(ctx, username)
}

func (s *Service) ListUsers(ctx context.Context, limit, offset int, query string) (*Page[User], error) {
	params := listParams(limit, offset, query)
	items, total, err := s.users.List(ctx, params)
	if err != nil {
		return nil, err
	}
	return newPage(items, total, params), nil
}

func (s *Service) UpdateUser(ctx context.Context, in UpdateUserInput) (*User, error) {
	if in.Status != nil {
		if err := validateStatus(*in.Status); err != nil {
			return nil, err
		}
	}

	if err := s.users.Update(ctx, UpdateUserParams(in)); err != nil {
		return nil, err
	}

	return s.users.GetByID(ctx, in.ID)
}

func (s *Service) ResetPassword(ctx context.Context, id, newPassword string) error {
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(ctx, id, hash, true)
}

func (s *Service) ChangePassword(ctx context.Context, id, oldPassword, newPassword string) error {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if _, err := s.VerifyPassword(ctx, user.Username, oldPassword); err != nil {
		return err
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(ctx, id, hash, false)
}

func (s *Service) VerifyPassword(ctx context.Context, username, password string) (*User, error) {
	user, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidCredential
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredential
	}
	if user.Status != UserStatusActive {
		return nil, ErrUserInactive
	}
	user.Password = ""
	return user, nil
}

func (s *Service) DeleteUser(ctx context.Context, id string) error {
	if err := s.users.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *Service) AssignDepartment(ctx context.Context, userID, departmentID string) (*User, error) {
	if err := s.users.SetDepartment(ctx, userID, departmentID); err != nil {
		return nil, err
	}
	return s.users.GetByID(ctx, userID)
}

func (s *Service) AssignRoles(ctx context.Context, userID string, roleIDs []string) (*User, error) {
	if err := s.users.SetRoles(ctx, userID, roleIDs); err != nil {
		return nil, err
	}

	return s.users.GetByID(ctx, userID)
}

func (s *Service) GetUserPermissions(ctx context.Context, userID string) ([]string, error) {
	return s.users.ListPermissionCodes(ctx, userID)
}
