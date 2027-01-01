package token

import (
	"errors"
	"time"
)

var (
	ErrInvalidToken        = errors.New("invalid token")
	ErrExpiredToken        = errors.New("expired token")
	ErrRefreshTokenExpired = errors.New("refresh token expired")
	ErrInvalidClaim        = errors.New("invalid claim")
	ErrTokenRevoked        = errors.New("token revoked")
	ErrTokenFamilyRevoked  = errors.New("token family revoked")
)

type Grant struct {
	AccessToken         string    `json:"access_token,omitempty"`
	RefreshToken        string    `json:"refresh_token,omitempty"`
	TokenType           string    `json:"token_type,omitempty"`
	ExpiresAt           time.Time `json:"expires_at,omitzero"`
	MFARequiredActivate bool      `json:"mfa_required_activate,omitempty"`
	MFAOtpauthURL       string    `json:"mfa_otpauth_url,omitempty"`
	MFAChallengeToken   string    `json:"mfa_challenge_token,omitempty"`

	// PasswordChangeRequired is returned alone: no token is issued until the
	// password has been replaced.
	PasswordChangeRequired bool `json:"password_change_required,omitempty"`
}
