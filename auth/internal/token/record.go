package token

import (
	"errors"
	"strings"
	"time"
)

const (
	StatusActive  = "active"
	StatusRevoked = "revoked"
	StatusUsed    = "used"

	defaultListLimit = 20
	maxListLimit     = 100
)

var ErrTokenNotFound = errors.New("token not found")

type ListFilter struct {
	Query  string
	Status string
	UserID string
	Limit  int32
	Offset int32
}

func (f ListFilter) Normalized() ListFilter {
	if f.Limit <= 0 {
		f.Limit = defaultListLimit
	}
	if f.Limit > maxListLimit {
		f.Limit = maxListLimit
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	return f
}

type Record struct {
	ID                    string    `json:"id"`
	RefreshTokenID        string    `json:"refresh_token_id"`
	FamilyID              string    `json:"family_id"`
	UserID                string    `json:"user_id"`
	ClientID              string    `json:"client_id"`
	Scopes                []string  `json:"scopes"`
	Status                string    `json:"status"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	RefreshTokenUsedAt    time.Time `json:"refresh_token_used_at"`
	CreatedAt             time.Time `json:"created_at"`
}

type AdminRecord struct {
	Record

	Username string `json:"username"`
}

func (r Record) ScopesStr() string {
	return strings.Join(r.Scopes, ",")
}

func (r *Record) IsAccessTokenExpired() bool {
	return time.Now().After(r.AccessTokenExpiresAt)
}

func (r *Record) IsRefreshTokenExpired() bool {
	return time.Now().After(r.RefreshTokenExpiresAt)
}

func (r *Record) IsRefreshTokenUsed() bool {
	return !r.RefreshTokenUsedAt.IsZero()
}
