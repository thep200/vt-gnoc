package token

import (
	"context"
	"strings"
)

type OpaqueCodec struct {
	prefix string
}

func NewOpaqueCodec(prefix string) *OpaqueCodec {
	return &OpaqueCodec{prefix: prefix}
}

var _ Codec = (*OpaqueCodec)(nil)

func (c *OpaqueCodec) Encode(_ context.Context, claims *Claims) (string, error) {
	return c.prefix + claims.ID, nil
}

func (c *OpaqueCodec) Decode(_ context.Context, token string) (*Claims, error) {
	if !strings.HasPrefix(token, c.prefix) {
		return nil, ErrInvalidToken
	}
	id := strings.TrimPrefix(token, c.prefix)
	return &Claims{ID: id}, nil
}
