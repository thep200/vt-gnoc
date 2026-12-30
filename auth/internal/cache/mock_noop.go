package cache

import (
	"context"
	"errors"
	"time"
)

type MockNoop struct{}

var _ Cacher = (*MockNoop)(nil)

func (*MockNoop) SetEx(_ context.Context, _ string, _ interface{}, _ time.Duration) error {
	return nil
}

func (*MockNoop) Existed(_ context.Context, _ string) (bool, error) {
	return false, nil
}

func (*MockNoop) Get(_ context.Context, _ string) ([]byte, error) {
	return nil, errors.New("this is mock noop cache")
}

func (*MockNoop) Del(_ context.Context, _ string) error {
	return nil
}

func (*MockNoop) SortedSetAdd(_ context.Context, _ string, _ map[string]int) error {
	return nil
}

func (*MockNoop) SortedSetTopN(_ context.Context, _ string, _, _ int64) ([]SortedSetKeyVal, error) {
	return nil, nil
}

func (*MockNoop) SortedSetGetScore(_ context.Context, _, _ string) (SortedSetKeyVal, error) {
	return SortedSetKeyVal{}, nil
}

func (*MockNoop) Close(_ context.Context) error {
	return nil
}
