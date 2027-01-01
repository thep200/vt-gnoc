package postgres

import (
	"context"
	"errors"
	"slices"

	"auth-svc/internal/directory"

	"auth-svc/gen/db/oauthqr"
	"auth-svc/internal/database"
	"auth-svc/pkg/log"
)

type UserDatabase struct {
	logger log.Logger
	db     *database.Auth
}

var _ directory.UserStore = (*UserDatabase)(nil)

func NewUser(logger log.Logger, db *database.Auth) *UserDatabase {
	return &UserDatabase{
		logger: logger,
		db:     db,
	}
}

func (r *UserDatabase) Create(ctx context.Context, in directory.CreateUserParams) error {
	err := r.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		mustChangePass := in.MustChangePass
		if err := q.InsertUser(ctx, oauthqr.InsertUserParams{
			ID:             in.ID,
			Email:          strPtr(in.Email),
			Username:       in.Username,
			FullName:       strPtr(in.FullName),
			Password:       in.Password,
			Status:         in.Status,
			MustChangePass: &mustChangePass,
			Source:         in.Source,
		}); err != nil {
			return err
		}
		if err := setDepartment(ctx, q, in.ID, in.DepartmentID); err != nil {
			return err
		}
		return setRoles(ctx, q, in.ID, in.RoleIDs)
	})
	if err != nil {
		r.logger.Error(ctx, "failed to create user", "username", in.Username, "error", err)
		return mapError(err)
	}

	return nil
}

func (r *UserDatabase) GetByID(ctx context.Context, id string) (*directory.User, error) {
	q := r.db.Querier()

	row, err := q.GetUserByID(ctx, id)
	if err != nil {
		if !errors.Is(mapError(err), directory.ErrNotFound) {
			r.logger.Error(ctx, "failed to get user by id", "id", id, "error", err)
		}
		return nil, mapError(err)
	}
	user := toUser(row)
	user.Password = ""

	department, err := q.GetUserDepartment(ctx, id)
	switch {
	case err == nil:
		d := toDepartment(department)
		user.Department = &d
	case !errors.Is(mapError(err), directory.ErrNotFound):
		r.logger.Error(ctx, "failed to get user department", "id", id, "error", err)
		return nil, mapError(err)
	}

	roles, err := q.ListRolesByUser(ctx, id)
	if err != nil {
		r.logger.Error(ctx, "failed to list user roles", "id", id, "error", err)
		return nil, mapError(err)
	}
	user.Roles = mapSlice(roles, toRole)
	user.IsSuperAdmin = slices.ContainsFunc(user.Roles, func(r directory.Role) bool { return r.ID == directory.RoleSuperAdmin })

	return &user, nil
}

func (r *UserDatabase) GetByUsername(ctx context.Context, username string) (*directory.User, error) {
	row, err := r.db.Querier().GetUserByUsername(ctx, username)
	if err != nil {
		if !errors.Is(mapError(err), directory.ErrNotFound) {
			r.logger.Error(ctx, "failed to get user by username", "username", username, "error", err)
		}
		return nil, mapError(err)
	}

	user := toUser(row)
	return &user, nil
}

func (r *UserDatabase) List(ctx context.Context, params directory.ListParams) ([]directory.User, int64, error) {
	q := r.db.Querier()

	query := likeQuery(params.Query)
	rows, err := q.ListUsers(ctx, oauthqr.ListUsersParams{Q: query, Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		r.logger.Error(ctx, "failed to list users", "error", err)
		return nil, 0, mapError(err)
	}
	total, err := q.CountUsers(ctx, query)
	if err != nil {
		r.logger.Error(ctx, "failed to count users", "error", err)
		return nil, 0, mapError(err)
	}

	users := mapSlice(rows, func(u oauthqr.ListUsersRow) directory.User {
		user := toUser(oauthqr.User{
			ID:             u.ID,
			Email:          u.Email,
			Username:       u.Username,
			FullName:       u.FullName,
			Status:         u.Status,
			MustChangePass: u.MustChangePass,
			CreatedAt:      u.CreatedAt,
			UpdatedAt:      u.UpdatedAt,
			Source:         u.Source,
		})
		user.IsSuperAdmin = u.IsSuperAdmin
		return user
	})
	return users, total, nil
}

func (r *UserDatabase) Update(ctx context.Context, in directory.UpdateUserParams) error {
	err := affected(r.db.Querier().UpdateUser(ctx, oauthqr.UpdateUserParams{
		ID:       in.ID,
		Email:    in.Email,
		FullName: in.FullName,
		Status:   in.Status,
	}))
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to update user", "id", in.ID, "error", err)
	}
	return err
}

func (r *UserDatabase) UpdatePassword(ctx context.Context, id, passwordHash string, mustChangePass bool) error {
	err := affected(r.db.Querier().UpdateUserPassword(ctx, oauthqr.UpdateUserPasswordParams{
		ID:             id,
		Password:       passwordHash,
		MustChangePass: &mustChangePass,
	}))
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to update user password", "id", id, "error", err)
	}
	return err
}

func (r *UserDatabase) MarkAsLDAP(ctx context.Context, id, passwordHash string) error {
	err := affected(r.db.Querier().MarkUserAsLDAP(ctx, oauthqr.MarkUserAsLDAPParams{
		ID:       id,
		Password: passwordHash,
	}))
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to mark user as ldap", "id", id, "error", err)
	}
	return err
}

func (r *UserDatabase) Delete(ctx context.Context, id string) error {
	err := r.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if err := q.DeleteUserDepartments(ctx, id); err != nil {
			return err
		}
		if err := q.DeleteUserRoles(ctx, id); err != nil {
			return err
		}
		return affected(q.DeleteUser(ctx, id))
	})
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to delete user", "id", id, "error", err)
	}
	return mapError(err)
}

func (r *UserDatabase) SetDepartment(ctx context.Context, userID, departmentID string) error {
	err := r.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if _, err := q.GetUserByID(ctx, userID); err != nil {
			return mapError(err)
		}
		return setDepartment(ctx, q, userID, departmentID)
	})
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to set user department", "user_id", userID, "department_id", departmentID, "error", err)
	}
	return mapError(err)
}

func (r *UserDatabase) SetRoles(ctx context.Context, userID string, roleIDs []string) error {
	err := r.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if _, err := q.GetUserByID(ctx, userID); err != nil {
			return mapError(err)
		}
		return setRoles(ctx, q, userID, roleIDs)
	})
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to set user roles", "user_id", userID, "role_ids", roleIDs, "error", err)
	}
	return mapError(err)
}

func (r *UserDatabase) ListPermissionCodes(ctx context.Context, userID string) ([]string, error) {
	codes, err := r.db.Querier().ListPermissionCodesByUser(ctx, userID)
	if err != nil {
		r.logger.Error(ctx, "failed to list user permission codes", "user_id", userID, "error", err)
		return nil, mapError(err)
	}
	return codes, nil
}

func (*UserDatabase) Invalidate(context.Context, ...string) {}

// setDepartment enforces the 1-1 user/department rule on top of the N-N join table.
func setDepartment(ctx context.Context, q *oauthqr.Queries, userID, departmentID string) error {
	if err := q.DeleteUserDepartments(ctx, userID); err != nil {
		return err
	}
	if departmentID == "" {
		return nil
	}
	if _, err := q.GetDepartmentByID(ctx, departmentID); err != nil {
		return mapError(err)
	}
	return q.InsertUserDepartment(ctx, oauthqr.InsertUserDepartmentParams{
		UserID:       userID,
		DepartmentID: departmentID,
	})
}

func setRoles(ctx context.Context, q *oauthqr.Queries, userID string, roleIDs []string) error {
	if err := q.DeleteUserRoles(ctx, userID); err != nil {
		return err
	}
	ids := uniqueIDs(roleIDs)
	if len(ids) == 0 {
		return nil
	}
	count, err := q.CountRolesByIDs(ctx, ids)
	if err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return directory.ErrNotFound
	}
	return q.InsertUserRoles(ctx, oauthqr.InsertUserRolesParams{
		UserID:  userID,
		RoleIds: ids,
	})
}
