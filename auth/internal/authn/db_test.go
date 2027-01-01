package authn_test

import (
	"context"
	"testing"

	"auth-svc/internal/authn"
	"auth-svc/internal/directory"
	"auth-svc/internal/directory/mock"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func authenticate(t *testing.T, user directory.User, stored, supplied string) (*authn.Identity, error) {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(stored), bcrypt.MinCost)
	require.NoError(t, err)
	user.Password = string(h)
	users := &mock.User{GetByUsernameFunc: func(context.Context, string) (*directory.User, error) { return &user, nil }}
	return authn.NewDBAuthenticator(&log.MockLogger{}, users).Authenticate(context.Background(), "an", supplied)
}

func TestDBAuthenticatorRejectsDefaultPassword(t *testing.T) {
	user := directory.User{ID: "1", Source: directory.UserSourceLocal, Status: directory.UserStatusActive}

	_, err := authenticate(t, user, directory.DefaultPassword, directory.DefaultPassword)

	assert.ErrorIs(t, err, authn.ErrInvalidCredential)
}

func TestDBAuthenticatorRejectsLDAPAccount(t *testing.T) {
	user := directory.User{ID: "1", Source: directory.UserSourceLDAP, Status: directory.UserStatusActive}

	_, err := authenticate(t, user, "some-password", "some-password")

	assert.ErrorIs(t, err, authn.ErrInvalidCredential)
}

func TestDBAuthenticatorFlagsForcedPasswordChange(t *testing.T) {
	user := directory.User{ID: "1", Source: directory.UserSourceLocal, Status: directory.UserStatusActive, MustChangePass: true}

	identity, err := authenticate(t, user, "some-password", "some-password")

	require.NoError(t, err)
	assert.True(t, identity.MustChangePassword)
}
