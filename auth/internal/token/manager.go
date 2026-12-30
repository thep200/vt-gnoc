package token

import (
	"context"
	"strings"
	"time"

	"auth-svc/config"
	"auth-svc/pkg/app"
)

type Manager struct {
	codec       Codec
	store       Store
	config      *config.Config
	idGenerator app.IDGenerator
}

func NewManager(codec Codec, store Store, idGenerator app.IDGenerator, config *config.Config) *Manager {
	return &Manager{
		codec:       codec,
		store:       store,
		idGenerator: idGenerator,
		config:      config,
	}
}

type GenerateOptions struct {
	UserID     string
	ClientID   string
	Scopes     []string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	TokenType  string
}

func (g GenerateOptions) ScopesStr() string {
	return strings.Join(g.Scopes, ",")
}

func (m *Manager) GenerateChallengeToken(ctx context.Context, opt GenerateOptions) (string, error) {
	// Setup claims
	now := time.Now()
	tokenID, err := m.idGenerator.Gen()
	if err != nil {
		return "", err
	}
	claims := &Claims{
		ID:        tokenID,
		UserID:    opt.UserID,
		Typ:       DefaultClaimTypChallenge,
		ClientID:  opt.ClientID,
		Scopes:    opt.ScopesStr(),
		IssuedAt:  now,
		ExpiresAt: now.Add(m.config.JWT.GetChallengeTokenExpiry()),
	}

	// Encode claims to token
	token, err := m.codec.Encode(ctx, claims)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (m *Manager) Generate(ctx context.Context, opt GenerateOptions) (*Grant, error) {
	// Setup
	now := time.Now()

	// Generate access token
	acctkID, err := m.idGenerator.Gen()
	if err != nil {
		return nil, err
	}
	accclaim := &Claims{
		ID:        acctkID,
		UserID:    opt.UserID,
		Typ:       DefaultClaimTypAccess,
		ClientID:  opt.ClientID,
		Scopes:    opt.ScopesStr(),
		IssuedAt:  now,
		ExpiresAt: now.Add(opt.AccessTTL),
	}
	acctk, err := m.codec.Encode(ctx, accclaim)
	if err != nil {
		return nil, err
	}

	// Generate refresh token
	reftokenID, err := m.idGenerator.Gen()
	if err != nil {
		return nil, err
	}
	refclaim := &Claims{
		ID:        reftokenID,
		UserID:    opt.UserID,
		Typ:       DefaultClaimTypRefresh,
		ClientID:  opt.ClientID,
		Scopes:    ScopeRefreshToken,
		IssuedAt:  now,
		ExpiresAt: now.Add(opt.RefreshTTL),
	}
	reftk, err := m.codec.Encode(ctx, refclaim)
	if err != nil {
		return nil, err
	}

	// Generate family ID for refresh token
	familyID, err := m.idGenerator.Gen()
	if err != nil {
		return nil, err
	}

	// Create record and save
	record := &Record{
		ID:                    acctkID,
		RefreshTokenID:        reftokenID,
		FamilyID:              familyID,
		UserID:                opt.UserID,
		ClientID:              opt.ClientID,
		Scopes:                opt.Scopes,
		Status:                StatusActive,
		AccessTokenExpiresAt:  accclaim.ExpiresAt,
		RefreshTokenExpiresAt: now.Add(opt.RefreshTTL),
	}
	if err := m.store.Create(ctx, record); err != nil {
		return nil, err
	}

	return &Grant{
		AccessToken:  acctk,
		RefreshToken: reftk,
		ExpiresAt:    accclaim.ExpiresAt,
		TokenType:    opt.TokenType,
	}, nil
}

func (m *Manager) Verify(ctx context.Context, token string) (*Claims, error) {
	// Decode token to claims
	claims, err := m.codec.Decode(ctx, token)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if !claims.IsAccessToken() {
		return nil, ErrInvalidClaim
	}
	if claims.IsExpired() {
		return nil, ErrExpiredToken
	}

	// Check if token is revoked
	record, err := m.store.Find(ctx, claims.ID)
	if err != nil || record.Status != StatusActive {
		return nil, ErrTokenRevoked
	}

	return &Claims{
		ID:        claims.ID,
		UserID:    claims.UserID,
		Typ:       claims.Typ,
		ClientID:  claims.ClientID,
		Scopes:    claims.Scopes,
		IssuedAt:  claims.IssuedAt,
		ExpiresAt: claims.ExpiresAt,
	}, nil
}

func (m *Manager) VerifyRefreshToken(ctx context.Context, token string) (*Claims, error) {
	claims, err := m.codec.Decode(ctx, token)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if !claims.IsRefreshToken() {
		return nil, ErrInvalidClaim
	}
	if claims.IsExpired() {
		return nil, ErrRefreshTokenExpired
	}

	// Check if token is revoked
	record, err := m.store.Find(ctx, claims.ID)
	if err != nil || record.Status != StatusActive {
		return nil, ErrTokenRevoked
	}

	return &Claims{
		ID:        claims.ID,
		UserID:    claims.UserID,
		ClientID:  claims.ClientID,
		Typ:       claims.Typ,
		Scopes:    claims.Scopes,
		IssuedAt:  claims.IssuedAt,
		ExpiresAt: claims.ExpiresAt,
	}, nil
}

func (m *Manager) VerifyChallengeToken(ctx context.Context, token string) (*Claims, error) {
	claims, err := m.codec.Decode(ctx, token)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if !claims.IsChallengeToken() {
		return nil, ErrInvalidClaim
	}
	if claims.IsExpired() {
		return nil, ErrExpiredToken
	}

	return &Claims{
		UserID:    claims.UserID,
		ClientID:  claims.ClientID,
		Typ:       claims.Typ,
		Scopes:    claims.Scopes,
		IssuedAt:  claims.IssuedAt,
		ExpiresAt: claims.ExpiresAt,
	}, nil
}

func (m *Manager) Revoke(ctx context.Context, token string) error {
	claims, err := m.codec.Decode(ctx, token)
	if err != nil {
		return ErrInvalidToken
	}
	if claims.IsExpired() {
		return ErrExpiredToken
	}

	return m.store.Revoke(ctx, claims.ID)
}

func (m *Manager) Refresh(ctx context.Context, rfTkID string) (*Grant, error) {
	// Find and validate the refresh token
	record, err := m.store.Find(ctx, rfTkID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Prevent replay attacks
	if record.IsRefreshTokenUsed() {
		if err := m.store.Revoke(ctx, record.FamilyID); err != nil {
			return nil, err
		}
		return nil, ErrTokenFamilyRevoked
	}
	if record.IsRefreshTokenExpired() {
		return nil, ErrRefreshTokenExpired
	}
	if record.Status != StatusActive {
		return nil, ErrTokenRevoked
	}

	// Generate new access token
	now := time.Now()
	newAccTkID, err := m.idGenerator.Gen()
	if err != nil {
		return nil, err
	}
	newAccTkClaim := &Claims{
		ID:        newAccTkID,
		UserID:    record.UserID,
		Typ:       DefaultClaimTypAccess,
		ClientID:  record.ClientID,
		Scopes:    record.ScopesStr(),
		IssuedAt:  now,
		ExpiresAt: now.Add(m.config.JWT.GetAccessTokenExpiry()),
	}
	newToken, err := m.codec.Encode(ctx, newAccTkClaim)
	if err != nil {
		return nil, err
	}

	// Generate new refresh token
	newRfTkID, err := m.idGenerator.Gen()
	if err != nil {
		return nil, err
	}
	newRfTkClaim := &Claims{
		ID:        newRfTkID,
		UserID:    record.UserID,
		Typ:       DefaultClaimTypRefresh,
		ClientID:  record.ClientID,
		Scopes:    ScopeRefreshToken,
		IssuedAt:  now,
		ExpiresAt: now.Add(m.config.JWT.GetRefreshTokenExpiry()),
	}
	newRefTk, err := m.codec.Encode(ctx, newRfTkClaim)
	if err != nil {
		return nil, err
	}

	// Create new record and rotate the old one
	newRecord := &Record{
		ID:                    newAccTkID,
		RefreshTokenID:        newRfTkID,
		FamilyID:              record.FamilyID,
		UserID:                record.UserID,
		ClientID:              record.ClientID,
		Scopes:                record.Scopes,
		Status:                StatusActive,
		AccessTokenExpiresAt:  newAccTkClaim.ExpiresAt,
		RefreshTokenExpiresAt: now.Add(m.config.JWT.GetRefreshTokenExpiry()),
	}
	if err := m.store.Rotate(ctx, rfTkID, newRecord); err != nil {
		return nil, err
	}

	return &Grant{
		AccessToken:  newToken,
		RefreshToken: newRefTk,
		ExpiresAt:    newAccTkClaim.ExpiresAt,
		TokenType:    m.config.JWT.GetTokenType(),
	}, nil
}

func (m *Manager) List(ctx context.Context, filter ListFilter) ([]AdminRecord, int64, error) {
	return m.store.List(ctx, filter.Normalized())
}
