package authority_test

import (
	"context"
	"testing"

	"auth-svc/internal/authority"
	"auth-svc/internal/authz"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuickAllowSuppliesAuthorizationContext(t *testing.T) {
	authorizer := &authz.MockAuthorizer{CheckPermissionFunc: func(ctx context.Context, userID, _ string) bool {
		got := authz.GetAuthorizationContext(ctx)
		return got != nil && got.UserID == userID
	}}
	svc := authority.NewService(nil, authorizer, &log.MockLogger{}, nil, nil, nil, nil)

	allowed, err := svc.QuickAllow(context.Background(), "1", "sr:admin")

	require.NoError(t, err)
	assert.True(t, allowed)
}
