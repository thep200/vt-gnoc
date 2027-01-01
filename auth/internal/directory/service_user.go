package directory

import (
	"context"
	"crypto/rand"
	"encoding/base64"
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
		Source:         UserSourceLocal,
		MustChangePass: in.MustChangePass,
		DepartmentID:   in.DepartmentID,
		RoleIDs:        in.RoleIDs,
	}); err != nil {
		return nil, err
	}

	return s.users.GetByID(ctx, id)
}

// LDAPProfile is what the directory server knows about an account.
type LDAPProfile struct {
	Email    string
	Username string
	FullName string
}

// ProvisionLDAPUser creates the local shadow of an LDAP account. Its password is
// random and never disclosed, so only LDAP can authenticate it.
func (s *Service) ProvisionLDAPUser(ctx context.Context, in LDAPProfile) (*User, error) {
	username := strings.TrimSpace(in.Username)
	if username == "" {
		return nil, fmt.Errorf("%w: username is required", ErrInvalidInput)
	}
	hash, err := unusablePasswordHash()
	if err != nil {
		return nil, err
	}
	id, err := s.idgen.Gen()
	if err != nil {
		return nil, fmt.Errorf("generate user id: %w", err)
	}

	if err := s.users.Create(ctx, CreateUserParams{
		ID:       id,
		Email:    strings.TrimSpace(in.Email),
		Username: username,
		FullName: strings.TrimSpace(in.FullName),
		Password: hash,
		Status:   UserStatusActive,
		Source:   UserSourceLDAP,
	}); err != nil {
		return nil, err
	}

	return s.users.GetByID(ctx, id)
}

// ResolveLDAPUser maps an account that LDAP has just authenticated onto its local
// user. A local account is only handed to LDAP when an older release provisioned
// it (it still carries DefaultPassword); any other local account with the same
// username belongs to someone else and is refused.
func (s *Service) ResolveLDAPUser(ctx context.Context, in LDAPProfile) (*User, error) {
	user, err := s.users.GetByUsername(ctx, strings.TrimSpace(in.Username))
	if errors.Is(err, ErrNotFound) {
		return s.ProvisionLDAPUser(ctx, in)
	}
	if err != nil {
		return nil, err
	}

	if user.Source != UserSourceLDAP {
		if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(DefaultPassword)) != nil {
			return nil, ErrUsernameOwnedLocally
		}
		hash, err := unusablePasswordHash()
		if err != nil {
			return nil, err
		}
		if err := s.users.MarkAsLDAP(ctx, user.ID, hash); err != nil {
			return nil, err
		}
		user.Source = UserSourceLDAP
		user.MustChangePass = false
	}

	if user.Status != UserStatusActive {
		return nil, ErrUserInactive
	}
	s.refreshLDAPProfile(ctx, user, in)
	user.Password = ""
	return user, nil
}

// refreshLDAPProfile copies a changed name or email. A failure must not block the login.
func (s *Service) refreshLDAPProfile(ctx context.Context, user *User, in LDAPProfile) {
	email, fullName := strings.TrimSpace(in.Email), strings.TrimSpace(in.FullName)
	if (email == "" || email == user.Email) && (fullName == "" || fullName == user.FullName) {
		return
	}
	update := UpdateUserParams{ID: user.ID}
	if email != "" {
		update.Email = &email
	}
	if fullName != "" {
		update.FullName = &fullName
	}
	if err := s.users.Update(ctx, update); err != nil {
		s.logger.Warn(ctx, "failed to refresh ldap profile", "user_id", user.ID, "error", err)
		return
	}
	user.Email, user.FullName = FirstNonEmpty(email, user.Email), FirstNonEmpty(fullName, user.FullName)
}

// FirstNonEmpty returns the first argument that is not empty.
func FirstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// ChangeExpiredPassword is the only way past MustChangePass: the owner proves the
// current password of a local account and picks a new one.
func (s *Service) ChangeExpiredPassword(ctx context.Context, username, oldPassword, newPassword string) error {
	if oldPassword == DefaultPassword {
		return ErrInvalidCredential
	}
	user, err := s.users.GetByUsername(ctx, strings.TrimSpace(username))
	if errors.Is(err, ErrNotFound) {
		return ErrInvalidCredential
	}
	if err != nil {
		return err
	}
	if user.Source == UserSourceLDAP ||
		bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)) != nil {
		return ErrInvalidCredential
	}
	if user.Status != UserStatusActive {
		return ErrUserInactive
	}
	if !user.MustChangePass {
		return fmt.Errorf("%w: password change is not required for this account", ErrInvalidInput)
	}
	if newPassword == oldPassword {
		return fmt.Errorf("%w: new password must differ from the current one", ErrInvalidInput)
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(ctx, user.ID, hash, false)
}

func unusablePasswordHash() (string, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", fmt.Errorf("generate password: %w", err)
	}
	return hashPassword(base64.RawURLEncoding.EncodeToString(secret))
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
