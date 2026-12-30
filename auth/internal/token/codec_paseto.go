package token

import (
	"context"

	"aidanwoods.dev/go-paseto"
)

type PasetoCodec struct {
	secretKey paseto.V4AsymmetricSecretKey
	publicKey paseto.V4AsymmetricPublicKey
	issuer    string
}

func NewPasetoCodec(privHex, pubHex, issuer string) (*PasetoCodec, error) {
	privKey, err := paseto.NewV4AsymmetricSecretKeyFromHex(privHex)
	if err != nil {
		return nil, err
	}

	pubKey, err := paseto.NewV4AsymmetricPublicKeyFromHex(pubHex)
	if err != nil {
		return nil, err
	}

	return &PasetoCodec{
		secretKey: privKey,
		publicKey: pubKey,
		issuer:    issuer,
	}, nil
}

var _ Codec = (*PasetoCodec)(nil)

func (c *PasetoCodec) Encode(ctx context.Context, claims *Claims) (string, error) {
	pt := paseto.NewToken()

	pt.SetIssuer(c.issuer)
	pt.SetSubject(claims.UserID)
	pt.SetIssuedAt(claims.IssuedAt)
	pt.SetJti(claims.ID)
	pt.SetExpiration(claims.ExpiresAt)
	pt.SetString("typ", claims.Typ)
	pt.SetString("scopes", claims.Scopes)
	pt.SetString("client_id", claims.ClientID)

	return pt.V4Sign(c.secretKey, nil), nil
}

func (c *PasetoCodec) Decode(ctx context.Context, token string) (*Claims, error) {
	parser := paseto.NewParser()

	parser.AddRule(
		paseto.IssuedBy(c.issuer),
		paseto.NotExpired(),
	)

	// Parse the token
	parsedToken, err := parser.ParseV4Public(c.publicKey, token, nil)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Extract claims
	jit, err := parsedToken.GetJti()
	if err != nil {
		return nil, ErrInvalidToken
	}
	typ, err := parsedToken.GetString("typ")
	if err != nil {
		return nil, ErrInvalidToken
	}
	sub, err := parsedToken.GetSubject()
	if err != nil {
		return nil, ErrInvalidToken
	}
	clientID, err := parsedToken.GetString("client_id")
	if err != nil {
		return nil, ErrInvalidToken
	}
	scopes, err := parsedToken.GetString("scopes")
	if err != nil {
		return nil, ErrInvalidToken
	}
	issuedAt, err := parsedToken.GetIssuedAt()
	if err != nil {
		return nil, ErrInvalidToken
	}
	exp, err := parsedToken.GetExpiration()
	if err != nil {
		return nil, ErrInvalidToken
	}

	return &Claims{
		ID:        jit,
		UserID:    sub,
		Typ:       typ,
		ClientID:  clientID,
		Scopes:    scopes,
		IssuedAt:  issuedAt,
		ExpiresAt: exp,
	}, nil
}
