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

const userCacheTTL = 3 * time.Minute

func userKey(id string) string {
	return fmt.Sprintf("rbac:user:%s", id)
}

func userPermissionsKey(id string) string {
	return fmt.Sprintf("rbac:user_permissions:%s", id)
}

type UserCacheRepository struct {
	*postgres.UserDatabase
	cacher cache.Cacher
	logger log.Logger

	sg singleflight.Group
}

var _ directory.UserStore = (*UserCacheRepository)(nil)

func NewUserCacheRepository(logger log.Logger, cacher cache.Cacher, db *database.Auth) *UserCacheRepository {
	return &UserCacheRepository{
		UserDatabase: postgres.NewUser(logger, db),
		cacher:       cacher,
		logger:       logger,
	}
}

func (r *UserCacheRepository) GetByID(ctx context.Context, id string) (*directory.User, error) {
	return cache.Aside(
		ctx,
		fmt.Sprintf("GetByID(ctx, %s)", id),
		r.cacher,
		r.logger,
		&r.sg,
		func() (*directory.User, error) {
			return r.UserDatabase.GetByID(ctx, id)
		},
		userKey(id),
		userCacheTTL,
	)
}

func (r *UserCacheRepository) ListPermissionCodes(ctx context.Context, userID string) ([]string, error) {
	return cache.Aside(
		ctx,
		fmt.Sprintf("ListPermissionCodes(ctx, %s)", userID),
		r.cacher,
		r.logger,
		&r.sg,
		func() ([]string, error) {
			return r.UserDatabase.ListPermissionCodes(ctx, userID)
		},
		userPermissionsKey(userID),
		userCacheTTL,
	)
}

func (r *UserCacheRepository) Update(ctx context.Context, in directory.UpdateUserParams) error {
	if err := r.UserDatabase.Update(ctx, in); err != nil {
		return err
	}
	r.Invalidate(ctx, in.ID)
	return nil
}

func (r *UserCacheRepository) UpdatePassword(ctx context.Context, id, passwordHash string, mustChangePass bool) error {
	if err := r.UserDatabase.UpdatePassword(ctx, id, passwordHash, mustChangePass); err != nil {
		return err
	}
	r.Invalidate(ctx, id)
	return nil
}

func (r *UserCacheRepository) MarkAsLDAP(ctx context.Context, id, passwordHash string) error {
	if err := r.UserDatabase.MarkAsLDAP(ctx, id, passwordHash); err != nil {
		return err
	}
	r.Invalidate(ctx, id)
	return nil
}

func (r *UserCacheRepository) Delete(ctx context.Context, id string) error {
	if err := r.UserDatabase.Delete(ctx, id); err != nil {
		return err
	}
	r.Invalidate(ctx, id)
	return nil
}

func (r *UserCacheRepository) SetDepartment(ctx context.Context, userID, departmentID string) error {
	if err := r.UserDatabase.SetDepartment(ctx, userID, departmentID); err != nil {
		return err
	}
	r.Invalidate(ctx, userID)
	return nil
}

func (r *UserCacheRepository) SetRoles(ctx context.Context, userID string, roleIDs []string) error {
	if err := r.UserDatabase.SetRoles(ctx, userID, roleIDs); err != nil {
		return err
	}
	r.Invalidate(ctx, userID)
	return nil
}

// Invalidate is best effort: a failed delete only leaves stale data until TTL.
func (r *UserCacheRepository) Invalidate(ctx context.Context, userIDs ...string) {
	for _, id := range userIDs {
		for _, key := range []string{userKey(id), userPermissionsKey(id)} {
			if err := r.cacher.Del(ctx, key); err != nil {
				r.logger.Warn(ctx, "failed to invalidate user cache", "key", key, "error", err)
			}
		}
	}
}
