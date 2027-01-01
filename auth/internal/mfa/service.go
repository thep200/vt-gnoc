package mfa

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"auth-svc/internal/directory"
	"auth-svc/pkg/log"
)

var (
	ErrMFAAlreadyEnabled      = errors.New("MFA is already enabled for this user")
	ErrMFACodeInvalid         = errors.New("invalid MFA code")
	ErrMFARecoveryCodeInvalid = errors.New("invalid MFA recovery code")
)

type Service struct {
	provider  Provider
	logger    log.Logger
	mfastore  directory.MFAStore
	userstore directory.UserStore
}

func NewService(provider Provider, logger log.Logger, mfastore directory.MFAStore, userstore directory.UserStore) *Service {
	return &Service{
		provider:  provider,
		logger:    logger,
		mfastore:  mfastore,
		userstore: userstore,
	}
}

func (s *Service) GetMFARecordByUserID(ctx context.Context, userID string) (*directory.MFARecord, error) {
	record, err := s.mfastore.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (s *Service) SetupMFA(ctx context.Context, userID string) (*SetupOutput, error) {
	// Get user information
	user, err := s.userstore.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Setup MFA using the provider
	inp := SetupInput{
		UserID:     userID,
		Identifier: cmp.Or(user.Email, user.Username),
	}
	out, err := s.provider.Setup(ctx, inp)
	if err != nil {
		return nil, err
	}

	// Store the MFA record in the database
	createMfaInp := directory.CreateMFAParams{
		UserID: userID,
		Method: string(out.Method),
		Secret: out.Secret,
	}
	if err := s.mfastore.Create(ctx, createMfaInp); err != nil {
		return nil, err
	}

	// Challenge the user to verify the MFA setup
	if err := s.ChallengeMFA(ctx, userID); err != nil {
		return nil, err
	}

	return out, nil
}

// RestartSetup replaces a setup that was never activated with a new secret.
func (s *Service) RestartSetup(ctx context.Context, userID string) (*SetupOutput, error) {
	record, err := s.mfastore.GetByUserID(ctx, userID)
	switch {
	case errors.Is(err, directory.ErrNotFound):
	case err != nil:
		return nil, err
	case record.Enabled:
		return nil, ErrMFAAlreadyEnabled
	default:
		if err := s.mfastore.Delete(ctx, userID); err != nil {
			return nil, err
		}
	}
	return s.SetupMFA(ctx, userID)
}

func (s *Service) ChallengeMFA(ctx context.Context, userID string) error {
	// Get the MFA record for the user
	record, err := s.mfastore.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	// Get user information
	user, err := s.userstore.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Challenge the user using the provider
	target := Target{
		UserID:    userID,
		Secret:    record.Secret,
		Recipient: user.Email,
	}
	if err := s.provider.Challenge(ctx, target); err != nil {
		return err
	}

	return nil
}

func (s *Service) ActivateMFA(ctx context.Context, userID, code string) ([]string, error) {
	// Verify the provided code using the provider
	valid, err := s.VerifyMFACode(ctx, userID, code)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, ErrMFACodeInvalid
	}

	// Update the MFA record to mark it as enabled and verified
	rawCode, hashedCode, err := GenerateRecoveryCodes()
	if err != nil {
		return nil, err
	}
	if err := s.mfastore.Enable(ctx, userID, hashedCode); err != nil {
		return nil, err
	}

	return rawCode, nil
}

func (s *Service) VerifyMFACode(ctx context.Context, userID string, code string) (bool, error) {
	// Get the MFA record for the user
	record, err := s.mfastore.GetByUserID(ctx, userID)
	if err != nil {
		return false, err
	}

	// Get user information
	user, err := s.userstore.GetByID(ctx, userID)
	if err != nil {
		return false, err
	}

	// Verify the provided code using the provider
	target := Target{
		UserID:    userID,
		Secret:    record.Secret,
		Recipient: user.Email,
	}
	valid, err := s.provider.Verify(ctx, target, code)
	if err != nil {
		return false, err
	}

	return valid, nil
}

func (s *Service) VerifyRecoveryCode(ctx context.Context, userID string, code string) (bool, error) {
	// Get the MFA record for the user
	record, err := s.mfastore.GetByUserID(ctx, userID)
	if err != nil {
		return false, err
	}

	// Check if the provided code matches any of the recovery codes
	ok := slices.Contains(record.RecoveryCodes, HashRecoveryCode(code))
	if !ok {
		return false, ErrMFACodeInvalid
	}

	// Delete the MFA record
	if err := s.mfastore.Delete(ctx, userID); err != nil {
		return false, err
	}

	return true, nil
}
