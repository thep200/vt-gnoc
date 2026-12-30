package token

import (
	"context"
	"crypto/rsa"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTCodec struct {
	issuer     string
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

func NewJWTCodec(secret string, privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey) *JWTCodec {
	return &JWTCodec{
		issuer:     secret,
		privateKey: privateKey,
		publicKey:  publicKey,
	}
}

var _ Codec = (*JWTCodec)(nil)

func (c *JWTCodec) Encode(ctx context.Context, claims *Claims) (string, error) {
	jwtClaims := &jwt.MapClaims{
		"jit":    claims.ID,
		"sub":    claims.UserID,
		"typ":    claims.Typ,
		"aud":    claims.ClientID,
		"iss":    string(c.issuer),
		"scopes": claims.Scopes,
		"iat":    claims.IssuedAt.Unix(),
		"exp":    claims.ExpiresAt.Unix(),
	}
	tken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwtClaims)
	tokenString, err := tken.SignedString(c.privateKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (c *JWTCodec) Decode(ctx context.Context, token string) (*Claims, error) {
	// Parse the token
	parsedToken, err := jwt.Parse(
		token,
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, jwt.ErrTokenInvalidClaims
			}
			return c.publicKey, nil
		},
		jwt.WithIssuer(string(c.issuer)),
	)
	if err != nil || !parsedToken.Valid {
		return nil, ErrInvalidToken
	}

	// Extract claims
	mapClaims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	return &Claims{
		ID:        mapClaims["jit"].(string),
		UserID:    mapClaims["sub"].(string),
		Typ:       mapClaims["typ"].(string),
		ClientID:  mapClaims["aud"].(string),
		Scopes:    mapClaims["scopes"].(string),
		IssuedAt:  time.Unix(int64(mapClaims["iat"].(float64)), 0),
		ExpiresAt: time.Unix(int64(mapClaims["exp"].(float64)), 0),
	}, nil
}
