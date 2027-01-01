package delegation

import (
	"strings"
	"testing"
	"time"

	"service-request/gen/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var now = time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)

func at(d time.Duration) *time.Time { t := now.Add(d); return &t }

func TestCheckRejects(t *testing.T) {
	for name, in := range map[string]Input{
		"no delegate":      {EndsAt: at(time.Hour)},
		"oneself":          {DelegateID: "me", EndsAt: at(time.Hour)},
		"no end":           {DelegateID: "b"},
		"end in the past":  {DelegateID: "b", StartsAt: at(-2 * time.Hour), EndsAt: at(-time.Hour)},
		"end before start": {DelegateID: "b", StartsAt: at(2 * time.Hour), EndsAt: at(time.Hour)},
		"end equals start": {DelegateID: "b", StartsAt: at(time.Hour), EndsAt: at(time.Hour)},
		"more than a year": {DelegateID: "b", EndsAt: at(367 * 24 * time.Hour)},
		"reason too long":  {DelegateID: "b", EndsAt: at(time.Hour), Reason: strings.Repeat("á", maxReason+1)},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, _, err := check("me", in, now)
			assert.Error(t, err)
		})
	}
}

func TestCheckNeverBackdates(t *testing.T) {
	for _, startsAt := range []*time.Time{nil, at(-time.Hour)} {
		start, end, reason, err := check("me", Input{DelegateID: "b", StartsAt: startsAt, EndsAt: at(time.Hour), Reason: " nghỉ phép "}, now)
		require.NoError(t, err)
		assert.Equal(t, now, start)
		assert.Equal(t, *at(time.Hour), end)
		assert.Equal(t, "nghỉ phép", reason)
	}
}

func TestStatus(t *testing.T) {
	d := db.Delegation{StartsAt: now, EndsAt: now.Add(time.Hour)}
	assert.Equal(t, StatusUpcoming, status(d, now.Add(-time.Second)))
	assert.Equal(t, StatusActive, status(d, now))
	assert.Equal(t, StatusEnded, status(d, d.EndsAt))
	d.RevokedAt = &now
	assert.Equal(t, StatusRevoked, status(d, now))
}
