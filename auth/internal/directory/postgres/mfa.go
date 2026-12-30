package postgres

import (
	"context"

	"auth-svc/gen/db/oauthqr"
	"auth-svc/internal/database"
	"auth-svc/internal/directory"
	"auth-svc/pkg/log"
)

type MFADatabase struct {
	logger log.Logger
	db     *database.Auth
}

func NewMFA(logger log.Logger, db *database.Auth) *MFADatabase {
	return &MFADatabase{
		logger: logger,
		db:     db,
	}
}

var _ directory.MFAStore = (*MFADatabase)(nil)

func (r *MFADatabase) Create(ctx context.Context, in directory.CreateMFAParams) error {
	if _, err := r.db.Querier().CreateUserMFA(ctx, oauthqr.CreateUserMFAParams{
		UserID: in.UserID,
		Method: in.Method,
		Secret: &in.Secret,
	}); err != nil {
		return mapError(err)
	}
	return nil
}

func (r *MFADatabase) Delete(ctx context.Context, userID string) error {
	if _, err := r.db.Querier().DeleteUserMFA(ctx, userID); err != nil {
		return mapError(err)
	}
	return nil
}

func (r *MFADatabase) GetByUserID(ctx context.Context, userID string) (*directory.MFARecord, error) {
	row, err := r.db.Querier().GetUserMFA(ctx, userID)
	if err != nil {
		return nil, mapError(err)
	}

	return &directory.MFARecord{
		UserID:        row.UserID,
		Method:        row.Method,
		Secret:        *row.Secret,
		Enabled:       row.Enabled,
		RecoveryCodes: row.RecoveryCodes,
		CreatedAt:     row.CreatedAt.Time,
		VerifiedAt:    &row.VerifiedAt.Time,
	}, nil
}

func (r *MFADatabase) UpdateRecoveryCodes(ctx context.Context, userID string, recoveryCodes []string) error {
	if _, err := r.db.Querier().UpdateRecoveryCodes(ctx, oauthqr.UpdateRecoveryCodesParams{
		UserID:        userID,
		RecoveryCodes: recoveryCodes,
	}); err != nil {
		return mapError(err)
	}
	return nil
}

func (r *MFADatabase) Enable(ctx context.Context, userID string, recoveryCodes []string) error {
	if _, err := r.db.Querier().EnableUserMFA(ctx, oauthqr.EnableUserMFAParams{
		UserID:        userID,
		RecoveryCodes: recoveryCodes,
	}); err != nil {
		return mapError(err)
	}
	return nil
}
