package authz

import "context"

// Context checker
type ctxKey struct{}

type AuthorizationContext struct {
	UserID   string
	ClientIP string
	Hour     int
}

func WithAuthorizationContext(ctx context.Context, authCtx *AuthorizationContext) context.Context {
	return context.WithValue(ctx, ctxKey{}, authCtx)
}

func GetAuthorizationContext(ctx context.Context) *AuthorizationContext {
	if authCtx, ok := ctx.Value(ctxKey{}).(*AuthorizationContext); ok {
		return authCtx
	}
	return nil
}

// CtxChecker checker function interface
type CtxChecker interface {
	CheckFn(args ...any) (any, error)
}

type MockCtxChecker struct{}

var _ CtxChecker = (*MockCtxChecker)(nil)

func (m *MockCtxChecker) CheckFn(args ...any) (any, error) {
	return true, nil
}

func CheckAuthorizationContextFn(args ...any) (any, error) {
	return nil, nil
}
