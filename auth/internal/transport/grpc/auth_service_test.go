package grpc

import (
	"context"
	"testing"

	"auth-svc/gen/proto/authsvcpb"
	"auth-svc/internal/directory"
	"auth-svc/internal/directory/mock"
	"auth-svc/internal/token"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stubTokens struct{ err error }

func (s stubTokens) Verify(context.Context, string) (*token.Claims, error) {
	return &token.Claims{ID: "t", UserID: "u"}, s.err
}
func (s stubTokens) VerifyRefreshToken(context.Context, string) (*token.Claims, error) {
	return &token.Claims{ID: "r", UserID: "u"}, s.err
}
func (stubTokens) Refresh(context.Context, string) (*token.Grant, error) {
	return &token.Grant{AccessToken: "a2", RefreshToken: "r2"}, nil
}

func users(u directory.User, codes ...string) *mock.User {
	return &mock.User{
		GetByIDFunc: func(context.Context, string) (*directory.User, error) {
			if u.ID == "" {
				return nil, directory.ErrNotFound
			}
			return &u, nil
		},
		ListPermissionCodesFunc: func(context.Context, string) ([]string, error) { return codes, nil },
	}
}

func service(tokens TokenManager, u UserReader) *AuthService {
	return NewAuthService(tokens, u, nil, &log.MockLogger{})
}

func TestVerifyToken(t *testing.T) {
	active := directory.User{ID: "u", Status: directory.UserStatusActive}
	for name, tc := range map[string]struct {
		tokens stubTokens
		user   directory.User
		valid  bool
	}{
		"valid":         {user: active, valid: true},
		"revoked":       {tokens: stubTokens{token.ErrTokenRevoked}, user: active},
		"expired":       {tokens: stubTokens{token.ErrExpiredToken}, user: active},
		"disabled user": {user: directory.User{ID: "u", Status: directory.UserStatusInactive}},
		"deleted user":  {},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := service(tc.tokens, users(tc.user)).VerifyToken(context.Background(), &authsvcpb.VerifyTokenRequest{Token: "x"})
			require.NoError(t, err)
			assert.Equal(t, tc.valid, got.GetValid())
			assert.Equal(t, tc.valid, got.GetUserId() != "")
		})
	}
}

func TestRefreshTokenRefusesDisabledUser(t *testing.T) {
	_, err := service(stubTokens{}, users(directory.User{ID: "u", Status: directory.UserStatusInactive})).
		RefreshToken(context.Background(), &authsvcpb.RefreshTokenRequest{RefreshToken: "x"})
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

func TestCheckPermission(t *testing.T) {
	for name, tc := range map[string]struct {
		user  directory.User
		codes []string
		want  bool
	}{
		"granted":          {directory.User{ID: "u", Status: "active"}, []string{"sr:admin"}, true},
		"not granted":      {directory.User{ID: "u", Status: "active"}, []string{"other"}, false},
		"super admin":      {directory.User{ID: "u", Status: "active", IsSuperAdmin: true}, nil, true},
		"inactive granted": {directory.User{ID: "u", Status: "inactive", IsSuperAdmin: true}, []string{"sr:admin"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := service(stubTokens{}, users(tc.user, tc.codes...)).
				CheckPermission(context.Background(), &authsvcpb.CheckPermissionRequest{UserId: "u", Permission: "sr:admin"})
			require.NoError(t, err)
			assert.Equal(t, tc.want, got.GetHasPermission())
		})
	}
}
