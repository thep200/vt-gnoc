package authority_test

import (
	"context"
	"testing"

	"auth-svc/internal/authn"
	"auth-svc/internal/authority"
	"auth-svc/internal/token"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Token manager and MFA service are nil on purpose: reaching either would panic.
func TestLoginIssuesNoTokenWhilePasswordMustChange(t *testing.T) {
	authenticator := &authn.MockAuthenticator{AuthenticateFunc: func(context.Context, string, string) (*authn.Identity, error) {
		return &authn.Identity{ID: "1", MustChangePassword: true}, nil
	}}
	svc := authority.NewService(nil, nil, &log.MockLogger{}, nil, nil, nil, nil, authenticator)

	grant, err := svc.Login(context.Background(), authority.LoginPayload{Username: "an", Password: "pw"})

	require.NoError(t, err)
	assert.Equal(t, &token.Grant{PasswordChangeRequired: true}, grant)
}
