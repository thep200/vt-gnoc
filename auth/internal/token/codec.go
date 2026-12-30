package token

import "context"

type Codec interface {
	Encode(ctx context.Context, claims *Claims) (string, error)
	Decode(ctx context.Context, token string) (*Claims, error)
}

type MockCodec struct {
	MockEncoded string
	MockClaims  *Claims
	MockErr     error
}

func (m *MockCodec) Encode(ctx context.Context, claims *Claims) (string, error) {
	return m.MockEncoded, m.MockErr
}

func (m *MockCodec) Decode(ctx context.Context, token string) (*Claims, error) {
	return m.MockClaims, m.MockErr
}
