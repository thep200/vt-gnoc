package postgres

import (
	"context"
	"errors"

	"auth-svc/internal/directory"

	"auth-svc/gen/db/oauthqr"
	"auth-svc/internal/database"
	"auth-svc/pkg/log"
)

type RoleDatabase struct {
	logger log.Logger
	db     *database.Auth
}

var _ directory.RoleStore = (*RoleDatabase)(nil)

func NewRole(logger log.Logger, db *database.Auth) *RoleDatabase {
	return &RoleDatabase{
		logger: logger,
		db:     db,
	}
}

func (r *RoleDatabase) Create(ctx context.Context, role *directory.Role) error {
	if err := r.db.Querier().InsertRole(ctx, oauthqr.InsertRoleParams{
		ID:          role.ID,
		Name:        role.Name,
		Description: strPtr(role.Description),
	}); err != nil {
		r.logger.Error(ctx, "failed to create role", "name", role.Name, "error", err)
		return mapError(err)
	}
	return nil
}

func (r *RoleDatabase) GetByID(ctx context.Context, id string) (*directory.Role, error) {
	q := r.db.Querier()

	row, err := q.GetRoleByID(ctx, id)
	if err != nil {
		if !errors.Is(mapError(err), directory.ErrNotFound) {
			r.logger.Error(ctx, "failed to get role by id", "id", id, "error", err)
		}
		return nil, mapError(err)
	}
	role := toRole(row)

	permissions, err := q.ListPermissionsByRole(ctx, id)
	if err != nil {
		r.logger.Error(ctx, "failed to list role permissions", "id", id, "error", err)
		return nil, mapError(err)
	}
	role.Permissions = mapSlice(permissions, toPermission)

	return &role, nil
}

func (r *RoleDatabase) List(ctx context.Context, params directory.ListParams) ([]directory.Role, int64, error) {
	q := r.db.Querier()

	query := likeQuery(params.Query)
	rows, err := q.ListRoles(ctx, oauthqr.ListRolesParams{Q: query, Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		r.logger.Error(ctx, "failed to list roles", "error", err)
		return nil, 0, mapError(err)
	}
	total, err := q.CountRoles(ctx, query)
	if err != nil {
		r.logger.Error(ctx, "failed to count roles", "error", err)
		return nil, 0, mapError(err)
	}

	return mapSlice(rows, toRole), total, nil
}

func (r *RoleDatabase) Update(ctx context.Context, in directory.UpdateRoleParams) error {
	err := affected(r.db.Querier().UpdateRole(ctx, oauthqr.UpdateRoleParams{
		ID:          in.ID,
		Name:        in.Name,
		Description: in.Description,
	}))
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to update role", "id", in.ID, "error", err)
	}
	return err
}

func (r *RoleDatabase) Delete(ctx context.Context, id string) error {
	err := r.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if err := q.DeleteRolePermissions(ctx, id); err != nil {
			return err
		}
		if err := q.DeleteRoleUsers(ctx, id); err != nil {
			return err
		}
		return affected(q.DeleteRole(ctx, id))
	})
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to delete role", "id", id, "error", err)
	}
	return mapError(err)
}

func (r *RoleDatabase) ListPermissions(ctx context.Context, roleID string) ([]directory.Permission, error) {
	q := r.db.Querier()

	if _, err := q.GetRoleByID(ctx, roleID); err != nil {
		return nil, mapError(err)
	}
	rows, err := q.ListPermissionsByRole(ctx, roleID)
	if err != nil {
		r.logger.Error(ctx, "failed to list role permissions", "role_id", roleID, "error", err)
		return nil, mapError(err)
	}
	return mapSlice(rows, toPermission), nil
}

func (r *RoleDatabase) SetPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	return r.changePermissions(ctx, "set", roleID, permissionIDs, func(q *oauthqr.Queries, ids []string) error {
		if err := q.DeleteRolePermissions(ctx, roleID); err != nil {
			return err
		}
		return insertRolePermissions(ctx, q, roleID, ids)
	})
}

func (r *RoleDatabase) AddPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	return r.changePermissions(ctx, "add", roleID, permissionIDs, func(q *oauthqr.Queries, ids []string) error {
		return insertRolePermissions(ctx, q, roleID, ids)
	})
}

func (r *RoleDatabase) RemovePermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	return r.changePermissions(ctx, "remove", roleID, permissionIDs, func(q *oauthqr.Queries, ids []string) error {
		if len(ids) == 0 {
			return nil
		}
		return q.RemoveRolePermissions(ctx, oauthqr.RemoveRolePermissionsParams{
			RoleID:        roleID,
			PermissionIds: ids,
		})
	})
}

func (r *RoleDatabase) ListUserIDs(ctx context.Context, roleID string) ([]string, error) {
	ids, err := r.db.Querier().ListUserIDsByRole(ctx, roleID)
	if err != nil {
		r.logger.Error(ctx, "failed to list role user ids", "role_id", roleID, "error", err)
		return nil, mapError(err)
	}
	return ids, nil
}

func (r *RoleDatabase) GetPolicy(ctx context.Context) (*directory.Policy, error) {
	q := r.db.Querier()

	rolePermissions, err := q.ListAllRolePermissions(ctx)
	if err != nil {
		r.logger.Error(ctx, "failed to list all role permissions", "error", err)
		return nil, mapError(err)
	}

	userRoles, err := q.ListAllActiveUserRoles(ctx)
	if err != nil {
		r.logger.Error(ctx, "failed to list all user roles", "error", err)
		return nil, mapError(err)
	}

	binding := &directory.Policy{
		RolePermission: make([]struct {
			RoleID       string
			PermissionID string
		}, len(rolePermissions)),
		UserRole: make([]struct {
			UserID string
			RoleID string
		}, len(userRoles)),
	}

	for i, rp := range rolePermissions {
		binding.RolePermission[i].RoleID = rp.RoleID
		binding.RolePermission[i].PermissionID = rp.PermissionCode
	}

	for i, ur := range userRoles {
		binding.UserRole[i].UserID = ur.UserID
		binding.UserRole[i].RoleID = ur.RoleID
	}

	return binding, nil
}

func (r *RoleDatabase) changePermissions(
	ctx context.Context,
	operation string,
	roleID string,
	permissionIDs []string,
	fn func(q *oauthqr.Queries, ids []string) error,
) error {
	ids := uniqueIDs(permissionIDs)
	err := r.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if _, err := q.GetRoleByID(ctx, roleID); err != nil {
			return mapError(err)
		}
		return fn(q, ids)
	})
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to "+operation+" role permissions", "role_id", roleID, "permission_ids", ids, "error", err)
	}
	return mapError(err)
}

func insertRolePermissions(ctx context.Context, q *oauthqr.Queries, roleID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	count, err := q.CountPermissionsByIDs(ctx, ids)
	if err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return directory.ErrNotFound
	}
	return q.InsertRolePermissions(ctx, oauthqr.InsertRolePermissionsParams{
		RoleID:        roleID,
		PermissionIds: ids,
	})
}
