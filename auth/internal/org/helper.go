package org

import (
	"context"
	"errors"

	"auth-svc/gen/db/oauthqr"
	"auth-svc/internal/directory"

	"github.com/jackc/pgx/v5"
)

func findUnit(ctx context.Context, q *oauthqr.Queries, id string) (oauthqr.Department, error) {
	unit, err := q.GetDepartmentByID(ctx, id)
	return unit, notFound(err)
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return directory.ErrNotFound
	}
	return err
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func values(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}
