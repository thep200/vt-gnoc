package postgres

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"auth-svc/internal/directory"

	"auth-svc/gen/db/oauthqr"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const pgUniqueViolation = "23505"

func mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return directory.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return fmt.Errorf("%w: %s", directory.ErrConflict, pgErr.ConstraintName)
	}
	return err
}

func affected(rows int64, err error) error {
	if err != nil {
		return mapError(err)
	}
	if rows == 0 {
		return directory.ErrNotFound
	}
	return nil
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// likeQuery escapes LIKE wildcards so user input only matches literally; nil disables the filter.
func likeQuery(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	escaped := likeEscaper.Replace(s)
	return &escaped
}

func uniqueIDs(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func strVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func timeVal(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func toUser(u oauthqr.User) directory.User {
	return directory.User{
		ID:             u.ID,
		Email:          strVal(u.Email),
		Username:       u.Username,
		FullName:       strVal(u.FullName),
		Password:       u.Password,
		Status:         u.Status,
		Source:         u.Source,
		MustChangePass: u.MustChangePass != nil && *u.MustChangePass,
		CreatedAt:      timeVal(u.CreatedAt),
		UpdatedAt:      timeVal(u.UpdatedAt),
	}
}

func toRole(r oauthqr.Role) directory.Role {
	return directory.Role{
		ID:          r.ID,
		Name:        r.Name,
		Description: strVal(r.Description),
		CreatedAt:   r.CreatedAt.Time,
	}
}

func toPermission(p oauthqr.Permission) directory.Permission {
	return directory.Permission{
		ID:          p.ID,
		Code:        p.Code,
		Name:        p.Name,
		Description: strVal(p.Description),
		CreatedAt:   p.CreatedAt.Time,
	}
}

func toDepartment(d oauthqr.Department) directory.Department {
	return directory.Department{
		ID:          d.ID,
		Name:        d.Name,
		Description: strVal(d.Description),
		ParentID:    strVal(d.ParentID),
		UnitType:    d.UnitType,
		Source:      d.Source,
		IsActive:    d.IsActive,
		CreatedAt:   d.CreatedAt.Time,
	}
}

func mapSlice[S, D any](src []S, fn func(S) D) []D {
	out := make([]D, 0, len(src))
	for _, s := range src {
		out = append(out, fn(s))
	}
	return out
}
