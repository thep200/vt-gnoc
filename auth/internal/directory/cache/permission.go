package cache

import (
	"context"
	"fmt"
	"time"

	"auth-svc/internal/directory"
	"auth-svc/internal/directory/postgres"

	"auth-svc/internal/cache"
	"auth-svc/internal/database"
	"auth-svc/pkg/log"

	"golang.org/x/sync/singleflight"
)

const permissionCacheTTL = 10 * time.Minute

func permissionKey(id string) string {
	return fmt.Sprintf("rbac:permission:%s", id)
}

type PermissionCacheRepository struct {
	*postgres.PermissionDatabase
	cacher cache.Cacher
	logger log.Logger

	sg singleflight.Group
}

var _ directory.PermissionStore = (*PermissionCacheRepository)(nil)

func NewPermissionCacheRepository(logger log.Logger, cacher cache.Cacher, db *database.Auth) *PermissionCacheRepository {
	return &PermissionCacheRepository{
		PermissionDatabase: postgres.NewPermission(logger, db),
		cacher:             cacher,
		logger:             logger,
	}
}

func (r *PermissionCacheRepository) GetByID(ctx context.Context, id string) (*directory.Permission, error) {
	return cache.Aside(
		ctx,
		fmt.Sprintf("GetByID(ctx, %s)", id),
		r.cacher,
		r.logger,
		&r.sg,
		func() (*directory.Permission, error) {
			return r.PermissionDatabase.GetByID(ctx, id)
		},
		permissionKey(id),
		permissionCacheTTL,
	)
}

func (r *PermissionCacheRepository) Update(ctx context.Context, in directory.UpdatePermissionParams) error {
	if err := r.PermissionDatabase.Update(ctx, in); err != nil {
		return err
	}
	r.invalidate(ctx, in.ID)
	return nil
}

func (r *PermissionCacheRepository) Delete(ctx context.Context, id string) error {
	if err := r.PermissionDatabase.Delete(ctx, id); err != nil {
		return err
	}
	r.invalidate(ctx, id)
	return nil
}

func (r *PermissionCacheRepository) invalidate(ctx context.Context, id string) {
	if err := r.cacher.Del(ctx, permissionKey(id)); err != nil {
		r.logger.Warn(ctx, "failed to invalidate permission cache", "key", permissionKey(id), "error", err)
	}
}
