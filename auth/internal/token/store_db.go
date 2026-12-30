package token

import (
	"context"
	"errors"
	"strings"
	"time"

	"auth-svc/gen/db/oauthqr"
	"auth-svc/internal/database"
	"auth-svc/pkg/log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type StoreDB struct {
	db     *database.Auth
	logger log.Logger
}

func NewStoreDB(db *database.Auth, logger log.Logger) *StoreDB {
	return &StoreDB{
		db:     db,
		logger: logger,
	}
}

var _ Store = (*StoreDB)(nil)

func (s *StoreDB) Create(ctx context.Context, record *Record) error {
	params := oauthqr.InsertTokenParams{
		ID:             record.ID,
		UserID:         record.UserID,
		ClientID:       record.ClientID,
		RefreshTokenID: record.RefreshTokenID,
		FamilyID:       record.FamilyID,
		Status:         record.Status,
		Scopes:         record.Scopes,
		AccessExpiresAt: pgtype.Timestamptz{
			Time:  record.AccessTokenExpiresAt,
			Valid: true,
		},
		RefreshExpiresAt: pgtype.Timestamptz{
			Time:  record.RefreshTokenExpiresAt,
			Valid: true,
		},
	}

	if _, err := s.db.Querier().InsertToken(ctx, params); err != nil {
		return err
	}

	return nil
}

// Find retrieves a token record from the database by ID.
// ID can be ID or RefreshTokenID
func (s *StoreDB) Find(ctx context.Context, id string) (*Record, error) {
	row, err := s.db.Querier().FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, err
	}

	return &Record{
		ID:                    row.ID,
		UserID:                row.UserID,
		ClientID:              row.ClientID,
		RefreshTokenID:        row.RefreshTokenID,
		FamilyID:              row.FamilyID,
		Scopes:                row.Scopes,
		Status:                row.Status,
		AccessTokenExpiresAt:  row.AccessExpiresAt.Time,
		RefreshTokenExpiresAt: row.RefreshExpiresAt.Time,
		RefreshTokenUsedAt:    row.RefreshTokenUsedAt.Time,
		CreatedAt:             row.CreatedAt.Time,
	}, nil
}

// Revoke marks a token as revoked in the database.
// ID can be ID, RefreshTokenID, or FamilyID
func (s *StoreDB) Revoke(ctx context.Context, id string) error {
	if _, err := s.db.Querier().RevokeToken(ctx, id); err != nil {
		return err
	}
	return nil
}

func (s *StoreDB) Rotate(ctx context.Context, oldRefreshTokenID string, newRecord *Record) error {
	// Context timeout
	ctxTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Arquire a connection
	conn, err := s.db.Pool().Acquire(ctxTimeout)
	if err != nil {
		return err
	}
	defer conn.Release()

	// Transaction
	tx, err := conn.Begin(ctxTimeout)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctxTimeout)

	// Querier with Tx
	txQuerier := s.db.Querier().WithTx(tx)

	// Revoke the old record
	if _, err := txQuerier.RevokeToken(ctx, oldRefreshTokenID); err != nil {
		return err
	}

	// Mark the refresh token as used
	if _, err := txQuerier.MarkRefreshTokenUsed(ctx, oldRefreshTokenID); err != nil {
		return err
	}

	// Create the new record
	if _, err := txQuerier.InsertToken(ctx, oauthqr.InsertTokenParams{
		ID:             newRecord.ID,
		UserID:         newRecord.UserID,
		ClientID:       newRecord.ClientID,
		RefreshTokenID: newRecord.RefreshTokenID,
		Status:         StatusActive,
		FamilyID:       newRecord.FamilyID,
		Scopes:         newRecord.Scopes,
		AccessExpiresAt: pgtype.Timestamptz{
			Time:  newRecord.AccessTokenExpiresAt,
			Valid: true,
		},
		RefreshExpiresAt: pgtype.Timestamptz{
			Time:  newRecord.RefreshTokenExpiresAt,
			Valid: true,
		},
	}); err != nil {
		return err
	}

	// Commit the transaction
	if err := tx.Commit(ctxTimeout); err != nil {
		return err
	}

	return nil
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func optional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func (s *StoreDB) List(ctx context.Context, filter ListFilter) ([]AdminRecord, int64, error) {
	q := s.db.Querier()

	query := optional(filter.Query)
	if query != nil {
		escaped := likeEscaper.Replace(*query)
		query = &escaped
	}
	status, userID := optional(filter.Status), optional(filter.UserID)

	rows, err := q.ListTokens(ctx, oauthqr.ListTokensParams{
		Q:      query,
		Status: status,
		UserID: userID,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
	if err != nil {
		s.logger.Error(ctx, "failed to list tokens", "error", err)
		return nil, 0, err
	}
	total, err := q.CountTokens(ctx, oauthqr.CountTokensParams{Q: query, Status: status, UserID: userID})
	if err != nil {
		s.logger.Error(ctx, "failed to count tokens", "error", err)
		return nil, 0, err
	}

	records := make([]AdminRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, AdminRecord{
			Record: Record{
				ID:                    row.ID,
				FamilyID:              row.FamilyID,
				RefreshTokenID:        row.RefreshTokenID,
				UserID:                row.UserID,
				ClientID:              row.ClientID,
				Scopes:                row.Scopes,
				Status:                row.Status,
				AccessTokenExpiresAt:  row.AccessExpiresAt.Time,
				RefreshTokenExpiresAt: row.RefreshExpiresAt.Time,
				RefreshTokenUsedAt:    row.RefreshTokenUsedAt.Time,
				CreatedAt:             row.CreatedAt.Time,
			},
			Username: row.Username,
		})
	}
	return records, total, nil
}
