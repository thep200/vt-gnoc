package authn

import (
	"context"

	"auth-svc/internal/directory"
	"auth-svc/pkg/log"

	"golang.org/x/crypto/bcrypt"
)

type DBAuthenticator struct {
	logger   log.Logger
	userRepo directory.UserStore
}

func NewDBAuthenticator(logger log.Logger, userRepo directory.UserStore) *DBAuthenticator {
	return &DBAuthenticator{
		logger:   logger,
		userRepo: userRepo,
	}
}

var _ Authenticator = (*DBAuthenticator)(nil)

func (a *DBAuthenticator) Authenticate(ctx context.Context, username, password string) (*Identity, error) {
	if username == "" || password == "" {
		return nil, ErrInvalidCredential
	}

	if password == directory.DefaultPassword {
		return nil, ErrInvalidCredential
	}

	// Get user by username
	row, err := a.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	if row.Source == directory.UserSourceLDAP {
		return nil, ErrInvalidCredential
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(row.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredential
	}

	// Check if user is active
	if row.Status != directory.UserStatusActive {
		return nil, ErrUserInactive
	}

	return &Identity{
		ID:       row.ID,
		Username: row.Username,
		Email:    row.Email,

		MustChangePassword: row.MustChangePass,
	}, nil
}
