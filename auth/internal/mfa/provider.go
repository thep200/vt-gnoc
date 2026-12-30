package mfa

import (
	"context"
)

type Method string

const (
	MethodTOTP  Method = "totp"
	MethodSMS   Method = "sms"
	MethodEmail Method = "email"
)

type SetupInput struct {
	UserID     string
	Identifier string // e.g., phone number or email address
}

type SetupOutput struct {
	Method  Method
	Secret  string
	CodeURI string
}

type Target struct {
	UserID    string
	Secret    string
	Recipient string // e.g., phone number or email address
}

type Provider interface {
	Name() string

	Setup(ctx context.Context, input SetupInput) (*SetupOutput, error)

	Challenge(ctx context.Context, target Target) error

	Verify(ctx context.Context, target Target, code string) (bool, error)
}
