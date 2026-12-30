package mfa

import (
	"context"
	"fmt"
	"strings"
	"time"

	"auth-svc/internal/cache"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const (
	Period      = 30
	Digits      = otp.DigitsSix
	UsedCodeTTL = 60 * time.Second
)

type TOTP struct {
	issuer string
	cacher cache.Cacher
}

func NewTOTP(issuer string, cacher cache.Cacher) *TOTP {
	return &TOTP{
		issuer: issuer,
		cacher: cacher,
	}
}

var _ Provider = (*TOTP)(nil)

func (t *TOTP) Name() string {
	return string(MethodTOTP)
}

func (t *TOTP) Setup(ctx context.Context, input SetupInput) (*SetupOutput, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      t.issuer,
		AccountName: input.Identifier,
		Period:      Period,
		Digits:      Digits,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return nil, err
	}

	return &SetupOutput{
		Method:  MethodTOTP,
		Secret:  key.Secret(),
		CodeURI: key.URL(),
	}, nil
}

func (t *TOTP) Challenge(ctx context.Context, target Target) error {
	// TOTP does not require a challenge step, as the user generates the code using their authenticator app.
	// Email or SMS-based MFA would require sending a code to the user
	return nil
}

func (t *TOTP) Verify(ctx context.Context, target Target, code string) (bool, error) {
	// Check code length
	code = strings.TrimSpace(code)
	if len(code) != int(Digits) {
		return false, nil
	}

	// Check used codes
	replayKey := fmt.Sprintf("mfa:totp:replay:%s:%s", target.UserID, code)
	used, err := t.cacher.Get(ctx, replayKey)
	if err != nil {
		return false, err
	}
	if used != nil {
		return false, nil
	}

	// validate the TOTP code
	validateOpts := totp.ValidateOpts{
		Period:    Period,
		Skew:      1,
		Digits:    Digits,
		Algorithm: otp.AlgorithmSHA1,
	}
	valid, err := totp.ValidateCustom(code, target.Secret, time.Now().UTC(), validateOpts)
	if err != nil || !valid {
		return false, err
	}

	// Mark the code as used
	err = t.cacher.SetEx(ctx, replayKey, true, UsedCodeTTL)
	if err != nil {
		return false, err
	}

	return true, nil
}
