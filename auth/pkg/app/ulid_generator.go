package app

import (
	"crypto/rand"
	"io"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

type ulidOklog struct {
	entropy io.Reader
	mu      sync.Mutex
}

var _ IDGenerator = (*ulidOklog)(nil)

func NewOklogULID() *ulidOklog {
	return &ulidOklog{
		entropy: ulid.Monotonic(rand.Reader, 0),
	}
}

func (u *ulidOklog) Gen() (string, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	id, err := ulid.New(ulid.Timestamp(time.Now()), u.entropy)
	if err != nil {
		return "", err
	}
	return id.String(), nil
}
