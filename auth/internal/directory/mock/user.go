package mock

import (
	"context"

	"auth-svc/internal/directory"
)

type User struct {
	CreateFunc              func(ctx context.Context, in directory.CreateUserParams) error
	GetByIDFunc             func(ctx context.Context, id string) (*directory.User, error)
	GetByUsernameFunc       func(ctx context.Context, username string) (*directory.User, error)
	ListFunc                func(ctx context.Context, params directory.ListParams) ([]directory.User, int64, error)
	UpdateFunc              func(ctx context.Context, in directory.UpdateUserParams) error
	UpdatePasswordFunc      func(ctx context.Context, id, passwordHash string, mustChangePass bool) error
	DeleteFunc              func(ctx context.Context, id string) error
	MarkAsLDAPFunc          func(ctx context.Context, id, passwordHash string) error
	SetDepartmentFunc       func(ctx context.Context, userID, departmentID string) error
	SetRolesFunc            func(ctx context.Context, userID string, roleIDs []string) error
	ListPermissionCodesFunc func(ctx context.Context, userID string) ([]string, error)
	InvalidateFunc          func(ctx context.Context, userIDs ...string)
}

var _ directory.UserStore = (*User)(nil)

func (m *User) Create(ctx context.Context, in directory.CreateUserParams) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, in)
	}
	return nil
}

func (m *User) GetByID(ctx context.Context, id string) (*directory.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &directory.User{ID: id}, nil
}

func (m *User) GetByUsername(ctx context.Context, username string) (*directory.User, error) {
	if m.GetByUsernameFunc != nil {
		return m.GetByUsernameFunc(ctx, username)
	}
	return &directory.User{Username: username}, nil
}

func (m *User) List(ctx context.Context, params directory.ListParams) ([]directory.User, int64, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, params)
	}
	return nil, 0, nil
}

func (m *User) Update(ctx context.Context, in directory.UpdateUserParams) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, in)
	}
	return nil
}

func (m *User) UpdatePassword(ctx context.Context, id, passwordHash string, mustChangePass bool) error {
	if m.UpdatePasswordFunc != nil {
		return m.UpdatePasswordFunc(ctx, id, passwordHash, mustChangePass)
	}
	return nil
}

func (m *User) MarkAsLDAP(ctx context.Context, id, passwordHash string) error {
	if m.MarkAsLDAPFunc != nil {
		return m.MarkAsLDAPFunc(ctx, id, passwordHash)
	}
	return nil
}

func (m *User) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *User) SetDepartment(ctx context.Context, userID, departmentID string) error {
	if m.SetDepartmentFunc != nil {
		return m.SetDepartmentFunc(ctx, userID, departmentID)
	}
	return nil
}

func (m *User) SetRoles(ctx context.Context, userID string, roleIDs []string) error {
	if m.SetRolesFunc != nil {
		return m.SetRolesFunc(ctx, userID, roleIDs)
	}
	return nil
}

func (m *User) ListPermissionCodes(ctx context.Context, userID string) ([]string, error) {
	if m.ListPermissionCodesFunc != nil {
		return m.ListPermissionCodesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *User) Invalidate(ctx context.Context, userIDs ...string) {
	if m.InvalidateFunc != nil {
		m.InvalidateFunc(ctx, userIDs...)
	}
}
