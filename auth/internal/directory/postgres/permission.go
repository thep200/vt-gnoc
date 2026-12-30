package postgres

import (
	"context"
	"errors"

	"auth-svc/internal/directory"

	"auth-svc/gen/db/oauthqr"
	"auth-svc/internal/database"
	"auth-svc/pkg/log"
)

type PermissionDatabase struct {
	logger log.Logger
	db     *database.Auth
}

var _ directory.PermissionStore = (*PermissionDatabase)(nil)

func NewPermission(logger log.Logger, db *database.Auth) *PermissionDatabase {
	return &PermissionDatabase{
		logger: logger,
		db:     db,
	}
}

func (r *PermissionDatabase) Create(ctx context.Context, permission *directory.Permission) error {
	if err := r.db.Querier().InsertPermission(ctx, oauthqr.InsertPermissionParams{
		ID:          permission.ID,
		Code:        permission.Code,
		Name:        permission.Name,
		Description: strPtr(permission.Description),
	}); err != nil {
		r.logger.Error(ctx, "failed to create permission", "code", permission.Code, "error", err)
		return mapError(err)
	}
	return nil
}

func (r *PermissionDatabase) GetByID(ctx context.Context, id string) (*directory.Permission, error) {
	row, err := r.db.Querier().GetPermissionByID(ctx, id)
	if err != nil {
		if !errors.Is(mapError(err), directory.ErrNotFound) {
			r.logger.Error(ctx, "failed to get permission by id", "id", id, "error", err)
		}
		return nil, mapError(err)
	}
	permission := toPermission(row)
	return &permission, nil
}

func (r *PermissionDatabase) List(ctx context.Context, params directory.ListParams) ([]directory.Permission, int64, error) {
	q := r.db.Querier()

	query := likeQuery(params.Query)
	rows, err := q.ListPermissions(ctx, oauthqr.ListPermissionsParams{Q: query, Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		r.logger.Error(ctx, "failed to list permissions", "error", err)
		return nil, 0, mapError(err)
	}
	total, err := q.CountPermissions(ctx, query)
	if err != nil {
		r.logger.Error(ctx, "failed to count permissions", "error", err)
		return nil, 0, mapError(err)
	}

	return mapSlice(rows, toPermission), total, nil
}

func (r *PermissionDatabase) Update(ctx context.Context, in directory.UpdatePermissionParams) error {
	err := affected(r.db.Querier().UpdatePermission(ctx, oauthqr.UpdatePermissionParams{
		ID:          in.ID,
		Code:        in.Code,
		Name:        in.Name,
		Description: in.Description,
	}))
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to update permission", "id", in.ID, "error", err)
	}
	return err
}

func (r *PermissionDatabase) Delete(ctx context.Context, id string) error {
	err := r.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if err := q.DeletePermissionRoles(ctx, id); err != nil {
			return err
		}
		return affected(q.DeletePermission(ctx, id))
	})
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to delete permission", "id", id, "error", err)
	}
	return mapError(err)
}

func (r *PermissionDatabase) ListUserIDs(ctx context.Context, permissionID string) ([]string, error) {
	ids, err := r.db.Querier().ListUserIDsByPermission(ctx, permissionID)
	if err != nil {
		r.logger.Error(ctx, "failed to list permission user ids", "permission_id", permissionID, "error", err)
		return nil, mapError(err)
	}
	return ids, nil
}
