package mfa_test

import (
	"context"
	"testing"

	"auth-svc/internal/directory"
	"auth-svc/internal/mfa"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	userID    = "u1"
	validTOTP = "123456"
)

type provider struct{ mfa.Provider }

func (provider) Verify(_ context.Context, _ mfa.Target, code string) (bool, error) {
	return code == validTOTP, nil
}

type users struct{ directory.UserStore }

func (users) GetByID(context.Context, string) (*directory.User, error) {
	return &directory.User{ID: userID}, nil
}

// store holds the MFA record of one user.
type store struct {
	directory.MFAStore
	record *directory.MFARecord
}

func (s *store) GetByUserID(context.Context, string) (*directory.MFARecord, error) {
	if s.record == nil {
		return nil, directory.ErrNotFound
	}
	return s.record, nil
}

func (s *store) Enable(_ context.Context, _ string, codes []string) error {
	s.record.Enabled, s.record.RecoveryCodes = true, codes
	return nil
}

func (s *store) Delete(context.Context, string) error {
	s.record = nil
	return nil
}

func activate(t *testing.T) (*mfa.Service, *store, []string) {
	t.Helper()
	st := &store{record: &directory.MFARecord{UserID: userID}}
	svc := mfa.NewService(provider{}, &log.MockLogger{}, st, users{})
	codes, err := svc.ActivateMFA(context.Background(), userID, validTOTP)
	require.NoError(t, err)
	return svc, st, codes
}

func TestActivateIssuesSixDistinctCodesAndStoresHashes(t *testing.T) {
	_, st, codes := activate(t)

	require.Len(t, codes, 6)
	distinct := map[string]bool{}
	for i, code := range codes {
		distinct[code] = true
		assert.Equal(t, mfa.HashRecoveryCode(code), st.record.RecoveryCodes[i])
		assert.NotContains(t, st.record.RecoveryCodes, code)
	}
	assert.Len(t, distinct, 6)
	assert.Len(t, st.record.RecoveryCodes, 6)
}

func TestActivateWithWrongCodeIssuesNothing(t *testing.T) {
	st := &store{record: &directory.MFARecord{UserID: userID}}
	svc := mfa.NewService(provider{}, &log.MockLogger{}, st, users{})

	codes, err := svc.ActivateMFA(context.Background(), userID, "000000")

	assert.ErrorIs(t, err, mfa.ErrMFACodeInvalid)
	assert.Empty(t, codes)
	assert.False(t, st.record.Enabled)
}

func TestAnyRecoveryCodeRemovesMFAAndTheWholeSet(t *testing.T) {
	for i := range 6 {
		svc, st, codes := activate(t)

		ok, err := svc.VerifyRecoveryCode(context.Background(), userID, codes[i])
		require.NoError(t, err)
		assert.True(t, ok)
		assert.Nil(t, st.record)

		for _, code := range codes {
			ok, err := svc.VerifyRecoveryCode(context.Background(), userID, code)
			assert.Error(t, err)
			assert.False(t, ok)
		}
	}
}

func TestWrongRecoveryCodeKeepsMFA(t *testing.T) {
	svc, st, _ := activate(t)

	for _, code := range []string{"", "zzzz-zzzz"} {
		ok, err := svc.VerifyRecoveryCode(context.Background(), userID, code)
		assert.ErrorIs(t, err, mfa.ErrMFACodeInvalid)
		assert.False(t, ok)
	}
	require.NotNil(t, st.record)
	assert.True(t, st.record.Enabled)
	assert.Len(t, st.record.RecoveryCodes, 6)
}
