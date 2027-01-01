package authority_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"auth-svc/config"
	"auth-svc/internal/authority"
	"auth-svc/internal/directory"
	"auth-svc/internal/directory/mock"
	"auth-svc/internal/token"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRefreshChecksAccountState(t *testing.T) {
	cfg, err := (&config.MockLoader{}).Load(context.Background())
	require.NoError(t, err)
	errStore := errors.New("store down")

	tests := []struct {
		name    string
		user    directory.User
		readErr error
		want    error
	}{
		{"active", directory.User{Status: directory.UserStatusActive}, nil, nil},
		{"password must change", directory.User{Status: directory.UserStatusActive, MustChangePass: true}, nil, authority.ErrPasswordChangeRequired},
		{"inactive", directory.User{Status: directory.UserStatusInactive}, nil, directory.ErrUserInactive},
		{"account unreadable", directory.User{}, errStore, errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rotated := false
			store := &token.MockStore{
				FindFunc: func(context.Context, string) (*token.Record, error) {
					return &token.Record{UserID: "1", Status: token.StatusActive, RefreshTokenExpiresAt: time.Now().Add(time.Hour)}, nil
				},
				RotateFunc: func(context.Context, string, *token.Record) error {
					rotated = true
					return nil
				},
			}
			users := &mock.User{GetByIDFunc: func(_ context.Context, id string) (*directory.User, error) {
				assert.Equal(t, "1", id)
				return &tc.user, tc.readErr
			}}
			codec := token.NewJWTCodec("test", cfg.JWT.PrivateKey(), cfg.JWT.PublicKey())
			tokens := token.NewManager(codec, store, app.NewGoogleUUID(), cfg)
			svc := authority.NewService(tokens, nil, &log.MockLogger{}, nil, nil, cfg, users)

			grant, err := svc.Refresh(context.Background(), "1", "refresh-id")

			require.ErrorIs(t, err, tc.want)
			assert.Equal(t, tc.want == nil, rotated)
			assert.Equal(t, tc.want == nil, grant != nil)
		})
	}
}
