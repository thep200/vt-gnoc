package mfa

import "context"

type Mock struct{}

func (m *Mock) Name() string {
	return "mock"
}

func (m *Mock) Setup(ctx context.Context, input SetupInput) (SetupOutput, error) {
	return SetupOutput{
		Method:  MethodTOTP,
		Secret:  "mock-secret",
		CodeURI: "mock-qrcode-uri",
	}, nil
}

func (m *Mock) Challenge(ctx context.Context, target Target) error {
	return nil
}

func (m *Mock) Verify(ctx context.Context, target Target, code string) (bool, error) {
	return true, nil
}
