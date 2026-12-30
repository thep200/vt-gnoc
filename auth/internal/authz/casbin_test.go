package authz_test

import (
	"context"
	"testing"

	"auth-svc/config"
	"auth-svc/internal/authz"
	"auth-svc/internal/authz/policy"
	"auth-svc/internal/cache"
	"auth-svc/pkg/log"
)

func Test_CheckPermission(t *testing.T) {
	ctx := context.Background()

	configloader := &config.MockLoader{}
	config, err := configloader.Load(ctx)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	cacher, err := cache.NewRedis(ctx, config)
	if err != nil {
		t.Fatalf("Failed to create Redis cache: %v", err)
	}
	// cacher := &cache.MockMap{}
	logger := &log.MockLogger{}
	policySouce := &policy.MockSource{
		GetPolicyFunc: func(ctx context.Context) (*policy.Policy, error) {
			return &policy.Policy{
				RolePermission: []policy.RolePermission{
					{RoleID: "admin", Permission: "read"},
					{RoleID: "admin", Permission: "write"},
					{RoleID: "user", Permission: "read"},
				},
				UserRole: []policy.UserRole{
					{UserID: "1", RoleID: "admin"},
					{UserID: "2", RoleID: "user"},
				},
			}, nil
		},
	}

	ctx = authz.WithAuthorizationContext(ctx, &authz.AuthorizationContext{
		UserID: "1",
	})
	ctxCheckerMock := &authz.MockCtxChecker{}
	casbin, err := authz.NewCasbin(ctx, logger, cacher, policySouce, ctxCheckerMock.CheckFn)
	if err != nil {
		t.Fatalf("Failed to create Casbin: %v", err)
	}

	ok := casbin.CheckPermission(ctx, "1", "read")
	if !ok {
		t.Errorf("Expected permission check to be true, got false")
	}
}

func Test_HasRole(t *testing.T) {
	ctx := context.Background()
	configloader := &config.MockLoader{}
	config, err := configloader.Load(ctx)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	cacher, err := cache.NewRedis(ctx, config)
	if err != nil {
		t.Fatalf("Failed to create Redis cache: %v", err)
	}
	logger := &log.MockLogger{}
	policySource := &policy.MockSource{
		GetPolicyFunc: func(ctx context.Context) (*policy.Policy, error) {
			return &policy.Policy{
				UserRole: []policy.UserRole{
					{UserID: "1", RoleID: "admin"},
				},
			}, nil
		},
	}

	ctxCheckerMock := &authz.MockCtxChecker{}
	casbin, err := authz.NewCasbin(ctx, logger, cacher, policySource, ctxCheckerMock.CheckFn)
	if err != nil {
		t.Fatalf("Failed to create Casbin: %v", err)
	}

	ok := casbin.HasRole(ctx, "1", "admin")
	if !ok {
		t.Errorf("Expected user 1 to have role admin, got false")
	}
}
