package policy

import "context"

type UserRole struct {
	UserID string
	RoleID string
}

type RolePermission struct {
	RoleID     string
	Permission string
}

type Policy struct {
	RolePermission []RolePermission
	UserRole       []UserRole
}
type Source interface {
	GetPolicy(ctx context.Context) (*Policy, error)
}

type MockSource struct {
	GetPolicyFunc func(ctx context.Context) (*Policy, error)
}

var _ Source = (*MockSource)(nil)

func (m *MockSource) GetPolicy(ctx context.Context) (*Policy, error) {
	if m.GetPolicyFunc != nil {
		return m.GetPolicyFunc(ctx)
	}
	return &Policy{}, nil
}
