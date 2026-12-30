package policy

import "context"

type Loader interface {
	Load(ctx context.Context) error
}

type MockLoader struct {
	LoadFunc func(ctx context.Context) error
}

var _ Loader = (*MockLoader)(nil)

func (m *MockLoader) Load(ctx context.Context) error {
	if m.LoadFunc != nil {
		return m.LoadFunc(ctx)
	}
	return nil
}
