package authz

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"auth-svc/internal/authz/policy"
	"auth-svc/internal/cache"
	"auth-svc/pkg/log"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
)

const (
	casbinPolicyVersionKey = "casbin:policy_version"
)

type Casbin struct {
	logger     log.Logger
	cacher     cache.Cacher
	enforcer   *casbin.SyncedEnforcer
	version    int
	mu         sync.RWMutex
	ctxCheckFn func(args ...any) (any, error)
}

func NewCasbin(
	ctx context.Context,
	logger log.Logger,
	cacher cache.Cacher,
	source policy.Source,
	ctxCheckFn func(args ...any,
	) (any, error),
) (*Casbin, error) {
	// Init casbin version on cache
	currVersion := 1
	if err := cacher.SetEx(ctx, casbinPolicyVersionKey, currVersion, 0*time.Second); err != nil {
		return nil, err
	}

	// New model and enforcer
	m, err := model.NewModelFromString(casbinModel)
	if err != nil {
		return nil, err
	}

	// New adapter
	adapter := &rbacAdapter{source: source}
	enforcer, err := casbin.NewSyncedEnforcer(m, adapter)
	if err != nil {
		return nil, err
	}

	// Load policy
	if err := enforcer.LoadPolicy(); err != nil {
		return nil, err
	}

	// Add funcion
	enforcer.AddFunction("ctxCheck", ctxCheckFn)

	return &Casbin{
		logger:   logger,
		enforcer: enforcer,
		cacher:   cacher,
		version:  currVersion,
	}, nil
}

func (c *Casbin) IsNeedReload(ctx context.Context) bool {
	// Get remote version from cache
	currVersion, err := c.cacher.Get(ctx, casbinPolicyVersionKey)
	if err != nil {
		c.logger.Error(ctx, "failed to get remote version from cache", "error", err)
		return true
	}

	// Convert remoteVersion to int
	currVersionInt, err := strconv.Atoi(string(currVersion))
	if err != nil {
		c.logger.Error(ctx, "failed to convert remote version to int", "error", err)
		return true
	}

	// Compare local version with remote version
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.version > currVersionInt {
		c.logger.Warn(ctx, "local version is greater than remote version, need to reload", "local_version", c.version, "remote_version", currVersionInt)
		return true
	}

	return false
}

var (
	_ Authorizer    = (*Casbin)(nil)
	_ policy.Loader = (*Casbin)(nil)
)

func (c *Casbin) CheckPermission(ctx context.Context, userID string, permission string) bool {
	if userID == "" || permission == "" {
		return false
	}

	// Check if need to reload policy
	if ok := c.IsNeedReload(ctx); ok {
		if err := c.Load(ctx); err != nil {
			c.logger.Error(ctx, "failed to reload casbin policy", "error", err)
			return false
		}
	}

	// Get auth context
	authctx := GetAuthorizationContext(ctx)
	if authctx == nil {
		return false
	}

	// Check permission
	ok, err := c.enforcer.Enforce("user:"+userID, permission, authctx)
	if err != nil {
		c.logger.Error(ctx, "failed to check permission", "error", err)
		return false
	}
	return ok
}

func (c *Casbin) HasRole(ctx context.Context, userID string, roleID string) bool {
	if userID == "" || roleID == "" {
		return false
	}

	// Check if need to reload policy
	if ok := c.IsNeedReload(ctx); ok {
		if err := c.Load(ctx); err != nil {
			c.logger.Error(ctx, "failed to reload casbin policy", "error", err)
			return false
		}
	}

	// Check role
	ok, err := c.enforcer.HasRoleForUser("user:"+userID, "role:"+roleID)
	if err != nil {
		c.logger.Error(ctx, "failed to check role", "error", err)
		return false
	}
	return ok
}

func (c *Casbin) Load(ctx context.Context) error {
	// Load policy from source
	if err := c.enforcer.LoadPolicy(); err != nil {
		return fmt.Errorf("failed to load policy: %w", err)
	}

	// Increment version
	currentVersion, err := c.cacher.Get(ctx, casbinPolicyVersionKey)
	if err != nil {
		return fmt.Errorf("failed to get current version from cache: %w", err)
	}

	// Convert currentVersion to int
	currentVersionInt, err := strconv.Atoi(string(currentVersion))
	if err != nil {
		return fmt.Errorf("failed to convert current version to int: %w", err)
	}

	// Increment version
	c.mu.Lock()
	defer c.mu.Unlock()
	c.version = currentVersionInt + 1
	if err := c.cacher.SetEx(ctx, casbinPolicyVersionKey, c.version, 0*time.Second); err != nil {
		c.version = currentVersionInt
		return fmt.Errorf("failed to set new version to cache: %w. Old version: %d", err, currentVersionInt)
	}
	c.logger.Info(ctx, "casbin policy version incremented", "new_version", c.version)

	return nil
}
