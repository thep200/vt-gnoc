package directory_test

import (
	"context"
	"errors"
	"testing"

	"auth-svc/internal/directory"
	"auth-svc/internal/directory/mock"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type fixedID struct{}

func (fixedID) Gen() (string, error) { return "id-1", nil }

func newService(users directory.UserStore) *directory.Service {
	return directory.NewService(&log.MockLogger{}, fixedID{}, users, nil, nil, nil)
}

func hashOf(t *testing.T, password string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	return string(h)
}

func storedUser(u directory.User) func(context.Context, string) (*directory.User, error) {
	return func(context.Context, string) (*directory.User, error) {
		c := u
		return &c, nil
	}
}

func TestCreateUserUsesUserStore(t *testing.T) {
	var created directory.CreateUserParams
	s := newService(&mock.User{CreateFunc: func(_ context.Context, in directory.CreateUserParams) error {
		created = in
		return nil
	}})

	_, err := s.CreateUser(context.Background(), directory.CreateUserInput{Username: "an", Password: "long-enough-1"})

	require.NoError(t, err)
	assert.Equal(t, directory.UserSourceLocal, created.Source)
}

func TestCreateUserRejectsDefaultPassword(t *testing.T) {
	s := newService(&mock.User{})

	_, err := s.CreateUser(context.Background(), directory.CreateUserInput{Username: "an", Password: directory.DefaultPassword})

	assert.ErrorIs(t, err, directory.ErrInvalidInput)
}

func TestResolveLDAPUserProvisionsMissingAccount(t *testing.T) {
	var created directory.CreateUserParams
	s := newService(&mock.User{
		GetByUsernameFunc: func(context.Context, string) (*directory.User, error) { return nil, directory.ErrNotFound },
		CreateFunc: func(_ context.Context, in directory.CreateUserParams) error {
			created = in
			return nil
		},
	})

	_, err := s.ResolveLDAPUser(context.Background(), directory.LDAPProfile{Username: "an"})

	require.NoError(t, err)
	assert.Equal(t, directory.UserSourceLDAP, created.Source)
	assert.False(t, created.MustChangePass)
	assert.Error(t, bcrypt.CompareHashAndPassword([]byte(created.Password), []byte(directory.DefaultPassword)))
}

func TestResolveLDAPUserDoesNotProvisionOnStoreError(t *testing.T) {
	boom := errors.New("db down")
	s := newService(&mock.User{
		GetByUsernameFunc: func(context.Context, string) (*directory.User, error) { return nil, boom },
		CreateFunc: func(context.Context, directory.CreateUserParams) error {
			t.Fatal("must not create")
			return nil
		},
	})

	_, err := s.ResolveLDAPUser(context.Background(), directory.LDAPProfile{Username: "an"})

	assert.ErrorIs(t, err, boom)
}

func TestResolveLDAPUserRefusesLocalAccount(t *testing.T) {
	s := newService(&mock.User{
		GetByUsernameFunc: storedUser(directory.User{ID: "1", Source: directory.UserSourceLocal, Password: hashOf(t, "own-password"), Status: directory.UserStatusActive}),
		MarkAsLDAPFunc: func(context.Context, string, string) error {
			t.Fatal("must not take over a local account")
			return nil
		},
	})

	_, err := s.ResolveLDAPUser(context.Background(), directory.LDAPProfile{Username: "admin"})

	assert.ErrorIs(t, err, directory.ErrUsernameOwnedLocally)
}

func TestResolveLDAPUserAdoptsLegacyProvisionedAccount(t *testing.T) {
	var newHash string
	s := newService(&mock.User{
		GetByUsernameFunc: storedUser(directory.User{ID: "1", Source: directory.UserSourceLocal, Password: hashOf(t, directory.DefaultPassword), Status: directory.UserStatusActive, MustChangePass: true}),
		MarkAsLDAPFunc: func(_ context.Context, _ string, hash string) error {
			newHash = hash
			return nil
		},
	})

	user, err := s.ResolveLDAPUser(context.Background(), directory.LDAPProfile{Username: "an"})

	require.NoError(t, err)
	assert.Equal(t, directory.UserSourceLDAP, user.Source)
	assert.Empty(t, user.Password)
	assert.Error(t, bcrypt.CompareHashAndPassword([]byte(newHash), []byte(directory.DefaultPassword)))
}

func TestResolveLDAPUserRejectsInactive(t *testing.T) {
	s := newService(&mock.User{GetByUsernameFunc: storedUser(directory.User{ID: "1", Source: directory.UserSourceLDAP, Status: directory.UserStatusInactive})})

	_, err := s.ResolveLDAPUser(context.Background(), directory.LDAPProfile{Username: "an"})

	assert.ErrorIs(t, err, directory.ErrUserInactive)
}

func TestChangeExpiredPassword(t *testing.T) {
	expired := directory.User{ID: "1", Source: directory.UserSourceLocal, Password: hashOf(t, "old-password"), Status: directory.UserStatusActive, MustChangePass: true}

	cases := []struct {
		name    string
		user    directory.User
		old     string
		next    string
		wantErr error
	}{
		{"success", expired, "old-password", "new-password", nil},
		{"wrong old password", expired, "nope-nope", "new-password", directory.ErrInvalidCredential},
		{"same password", expired, "old-password", "old-password", directory.ErrInvalidInput},
		{"too short", expired, "old-password", "short", directory.ErrInvalidInput},
		{"retired default as new", expired, "old-password", directory.DefaultPassword, directory.ErrInvalidInput},
		{"retired default as old", expired, directory.DefaultPassword, "new-password", directory.ErrInvalidCredential},
		{"not required", func() directory.User { u := expired; u.MustChangePass = false; return u }(), "old-password", "new-password", directory.ErrInvalidInput},
		{"ldap account", func() directory.User { u := expired; u.Source = directory.UserSourceLDAP; return u }(), "old-password", "new-password", directory.ErrInvalidCredential},
		{"inactive", func() directory.User { u := expired; u.Status = directory.UserStatusInactive; return u }(), "old-password", "new-password", directory.ErrUserInactive},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			updated := false
			s := newService(&mock.User{
				GetByUsernameFunc: storedUser(tc.user),
				UpdatePasswordFunc: func(_ context.Context, _ string, _ string, mustChange bool) error {
					updated = true
					assert.False(t, mustChange)
					return nil
				},
			})

			err := s.ChangeExpiredPassword(context.Background(), "an", tc.old, tc.next)

			assert.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantErr == nil, updated)
		})
	}
}
