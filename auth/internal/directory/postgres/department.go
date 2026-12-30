package postgres

import (
	"context"
	"errors"

	"auth-svc/internal/directory"

	"auth-svc/gen/db/oauthqr"
	"auth-svc/internal/database"
	"auth-svc/pkg/log"
)

type DepartmentDatabase struct {
	logger log.Logger
	db     *database.Auth
}

var _ directory.DepartmentStore = (*DepartmentDatabase)(nil)

func NewDepartment(logger log.Logger, db *database.Auth) *DepartmentDatabase {
	return &DepartmentDatabase{
		logger: logger,
		db:     db,
	}
}

func (r *DepartmentDatabase) Create(ctx context.Context, department *directory.Department) error {
	if err := r.db.Querier().InsertDepartment(ctx, oauthqr.InsertDepartmentParams{
		ID:          department.ID,
		Name:        department.Name,
		Description: strPtr(department.Description),
	}); err != nil {
		r.logger.Error(ctx, "failed to create department", "name", department.Name, "error", err)
		return mapError(err)
	}
	return nil
}

func (r *DepartmentDatabase) GetByID(ctx context.Context, id string) (*directory.Department, error) {
	row, err := r.db.Querier().GetDepartmentByID(ctx, id)
	if err != nil {
		if !errors.Is(mapError(err), directory.ErrNotFound) {
			r.logger.Error(ctx, "failed to get department by id", "id", id, "error", err)
		}
		return nil, mapError(err)
	}
	department := toDepartment(row)
	return &department, nil
}

func (r *DepartmentDatabase) List(ctx context.Context, params directory.ListParams) ([]directory.Department, int64, error) {
	q := r.db.Querier()

	query := likeQuery(params.Query)
	rows, err := q.ListDepartments(ctx, oauthqr.ListDepartmentsParams{Q: query, Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		r.logger.Error(ctx, "failed to list departments", "error", err)
		return nil, 0, mapError(err)
	}
	total, err := q.CountDepartments(ctx, query)
	if err != nil {
		r.logger.Error(ctx, "failed to count departments", "error", err)
		return nil, 0, mapError(err)
	}

	return mapSlice(rows, toDepartment), total, nil
}

func (r *DepartmentDatabase) Update(ctx context.Context, in directory.UpdateDepartmentParams) error {
	err := affected(r.db.Querier().UpdateDepartment(ctx, oauthqr.UpdateDepartmentParams{
		ID:          in.ID,
		Name:        in.Name,
		Description: in.Description,
	}))
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to update department", "id", in.ID, "error", err)
	}
	return err
}

func (r *DepartmentDatabase) Delete(ctx context.Context, id string) error {
	err := r.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if err := q.DeleteDepartmentUsers(ctx, id); err != nil {
			return err
		}
		return affected(q.DeleteDepartment(ctx, id))
	})
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		r.logger.Error(ctx, "failed to delete department", "id", id, "error", err)
	}
	return mapError(err)
}

func (r *DepartmentDatabase) ListUserIDs(ctx context.Context, departmentID string) ([]string, error) {
	ids, err := r.db.Querier().ListUserIDsByDepartment(ctx, departmentID)
	if err != nil {
		r.logger.Error(ctx, "failed to list department user ids", "department_id", departmentID, "error", err)
		return nil, mapError(err)
	}
	return ids, nil
}
