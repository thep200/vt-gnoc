package token

import "time"

const (
	ClientIDDefault = "backend"

	ScopeDefault      = "*"
	ScopeChallenge    = "challenge"
	ScopeRefreshToken = "refresh"

	DefaultClaimTypAccess    = "access"
	DefaultClaimTypRefresh   = "refresh"
	DefaultClaimTypChallenge = "challenge"
)

type Claims struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	ClientID  string    `json:"client_id"`
	Typ       string    `json:"typ"`
	Scopes    string    `json:"scopes"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (c Claims) IsAccessToken() bool {
	return c.Typ == DefaultClaimTypAccess
}

func (c Claims) IsRefreshToken() bool {
	return c.Typ == DefaultClaimTypRefresh
}

func (c Claims) IsChallengeToken() bool {
	return c.Typ == DefaultClaimTypChallenge
}

func (c Claims) IsExpired() bool {
	return time.Now().After(c.ExpiresAt)
}
