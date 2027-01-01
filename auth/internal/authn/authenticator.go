package authn

import (
	"context"
	"errors"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user is inactive")
	ErrInvalidCredential  = errors.New("invalid username or password")
)

type Identity struct {
	ID       string
	Username string
	Email    string

	// MustChangePassword blocks token issuance until the password is replaced.
	MustChangePassword bool
}

type Authenticator interface {
	Authenticate(ctx context.Context, username string, password string) (*Identity, error)
}

type MockAuthenticator struct {
	AuthenticateFunc func(ctx context.Context, username string, password string) (*Identity, error)
}

var _ Authenticator = (*MockAuthenticator)(nil)

func (m *MockAuthenticator) Authenticate(ctx context.Context, username string, password string) (*Identity, error) {
	if m.AuthenticateFunc != nil {
		return m.AuthenticateFunc(ctx, username, password)
	}
	return &Identity{Username: username}, nil
}
