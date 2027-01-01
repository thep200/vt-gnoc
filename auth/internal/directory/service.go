package directory

import (
	"errors"
	"fmt"

	"auth-svc/pkg/app"
	"auth-svc/pkg/log"

	"golang.org/x/crypto/bcrypt"
)

const (
	defaultLimit         = 20
	maxLimit             = 100
	minPasswordLength    = 8
	systemRoleSuperAdmin = "super_admin"
)

var (
	ErrInvalidInput      = errors.New("rbac: invalid input")
	ErrInvalidCredential = errors.New("rbac: invalid credential")
	ErrUserInactive      = errors.New("rbac: user is inactive")

	ErrUsernameOwnedLocally = errors.New("rbac: username belongs to a local account")
)

type Page[T any] struct {
	Items  []T   `json:"items"`
	Total  int64 `json:"total"`
	Limit  int32 `json:"limit"`
	Offset int32 `json:"offset"`
}

type Service struct {
	logger      log.Logger
	idgen       app.IDGenerator
	users       UserStore
	roles       RoleStore
	permissions PermissionStore
	departments DepartmentStore
}

func NewService(
	logger log.Logger,
	idgen app.IDGenerator,
	users UserStore,
	roles RoleStore,
	permissions PermissionStore,
	departments DepartmentStore,
) *Service {
	return &Service{
		logger:      logger,
		idgen:       idgen,
		users:       users,
		roles:       roles,
		permissions: permissions,
		departments: departments,
	}
}

func validateStatus(status string) error {
	switch status {
	case UserStatusActive, UserStatusInactive:
		return nil
	default:
		return fmt.Errorf("%w: status must be %q or %q", ErrInvalidInput, UserStatusActive, UserStatusInactive)
	}
}

func hashPassword(password string) (string, error) {
	if len(password) < minPasswordLength {
		return "", fmt.Errorf("%w: password must be at least %d characters", ErrInvalidInput, minPasswordLength)
	}
	if password == DefaultPassword {
		return "", fmt.Errorf("%w: password is the retired default password", ErrInvalidInput)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return "", fmt.Errorf("%w: password is too long", ErrInvalidInput)
		}
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func listParams(limit, offset int, query string) ListParams {
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if offset < 0 {
		offset = 0
	}
	return ListParams{Limit: int32(limit), Offset: int32(offset), Query: query}
}

func newPage[T any](items []T, total int64, params ListParams) *Page[T] {
	if items == nil {
		items = []T{}
	}
	return &Page[T]{
		Items:  items,
		Total:  total,
		Limit:  params.Limit,
		Offset: params.Offset,
	}
}
