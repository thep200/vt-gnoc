package directory

import (
	"context"
	"errors"
	"time"
)

const (
	RoleSuperAdmin     = "super_admin"
	UserStatusActive   = "active"
	UserStatusInactive = "inactive"
)

var (
	ErrNotFound = errors.New("rbac: record not found")
	ErrConflict = errors.New("rbac: record already exists")
)

type ListParams struct {
	Limit  int32
	Offset int32
	Query  string
}

// Account sources.
const (
	UserSourceLocal = "local"
	UserSourceLDAP  = "ldap"
)

// DefaultPassword was given to every account auto-provisioned from LDAP by older
// releases. It is public knowledge, so it is never accepted as a local credential.
const DefaultPassword = "VTidc@!2026"

type User struct {
	ID             string      `json:"id"`
	Email          string      `json:"email"`
	Username       string      `json:"username"`
	FullName       string      `json:"full_name"`
	Password       string      `json:"password,omitempty"`
	Status         string      `json:"status"`
	Source         string      `json:"source"`
	MustChangePass bool        `json:"must_change_pass"`
	Department     *Department `json:"department,omitempty"`
	Roles          []Role      `json:"roles,omitempty"`
	IsSuperAdmin   bool        `json:"is_super_admin"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}
type CreateUserParams struct {
	ID             string
	Email          string
	Username       string
	FullName       string
	Password       string
	Status         string
	Source         string
	MustChangePass bool
	DepartmentID   string
	RoleIDs        []string
}
type UpdateUserParams struct {
	ID       string
	Email    *string
	FullName *string
	Status   *string
}
type UserStore interface {
	Create(ctx context.Context, in CreateUserParams) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	List(ctx context.Context, params ListParams) ([]User, int64, error)

	Update(ctx context.Context, in UpdateUserParams) error
	UpdatePassword(ctx context.Context, id, passwordHash string, mustChangePass bool) error
	Delete(ctx context.Context, id string) error

	SetDepartment(ctx context.Context, userID, departmentID string) error
	SetRoles(ctx context.Context, userID string, roleIDs []string) error

	ListPermissionCodes(ctx context.Context, userID string) ([]string, error)
	Invalidate(ctx context.Context, userIDs ...string)
	// MarkAsLDAP hands an account over to LDAP and replaces its password hash.
	MarkAsLDAP(ctx context.Context, id, passwordHash string) error
}

// Department represents a department entity in the system.
type Department struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ParentID    string    `json:"parent_id"`
	UnitType    string    `json:"unit_type"`
	Source      string    `json:"source"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}
type UpdateDepartmentParams struct {
	ID          string
	Name        *string
	Description *string
}
type DepartmentStore interface {
	Create(ctx context.Context, department *Department) error
	GetByID(ctx context.Context, id string) (*Department, error)
	List(ctx context.Context, params ListParams) ([]Department, int64, error)
	Update(ctx context.Context, in UpdateDepartmentParams) error
	Delete(ctx context.Context, id string) error
	ListUserIDs(ctx context.Context, departmentID string) ([]string, error)
}

// Permission represents a permission entity in the system.
type Permission struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
type UpdatePermissionParams struct {
	ID          string
	Code        *string
	Name        *string
	Description *string
}
type PermissionStore interface {
	Create(ctx context.Context, permission *Permission) error
	GetByID(ctx context.Context, id string) (*Permission, error)
	List(ctx context.Context, params ListParams) ([]Permission, int64, error)
	Update(ctx context.Context, in UpdatePermissionParams) error
	Delete(ctx context.Context, id string) error
	ListUserIDs(ctx context.Context, permissionID string) ([]string, error)
}

// Role represents a role entity in the system.
type Role struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `json:"permissions,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
}
type UpdateRoleParams struct {
	ID          string
	Name        *string
	Description *string
}
type Policy struct {
	RolePermission []struct {
		RoleID       string
		PermissionID string
	}
	UserRole []struct {
		UserID string
		RoleID string
	}
}
type RoleStore interface {
	Create(ctx context.Context, role *Role) error

	GetByID(ctx context.Context, id string) (*Role, error)
	List(ctx context.Context, params ListParams) ([]Role, int64, error)
	Update(ctx context.Context, in UpdateRoleParams) error
	Delete(ctx context.Context, id string) error

	ListPermissions(ctx context.Context, roleID string) ([]Permission, error)
	SetPermissions(ctx context.Context, roleID string, permissionIDs []string) error
	AddPermissions(ctx context.Context, roleID string, permissionIDs []string) error
	RemovePermissions(ctx context.Context, roleID string, permissionIDs []string) error
	ListUserIDs(ctx context.Context, roleID string) ([]string, error)

	GetPolicy(ctx context.Context) (*Policy, error)
}

// MFARecord represents a multi-factor authentication record for a user.
type MFARecord struct {
	UserID        string
	Secret        string
	Method        string
	Enabled       bool
	RecoveryCodes []string
	CreatedAt     time.Time
	VerifiedAt    *time.Time
}
type CreateMFAParams struct {
	UserID string
	Secret string
	Method string
}
type MFAStore interface {
	Create(ctx context.Context, in CreateMFAParams) error
	GetByUserID(ctx context.Context, userID string) (*MFARecord, error)
	UpdateRecoveryCodes(ctx context.Context, userID string, recoveryCodes []string) error
	Enable(ctx context.Context, userID string, recoveryCodes []string) error
	Delete(ctx context.Context, userID string) error
}
