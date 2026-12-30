package token_test

import (
	"context"
	"testing"

	"auth-svc/config"
	"auth-svc/internal/token"
	"auth-svc/pkg/app"

	"aidanwoods.dev/go-paseto"
)

func Test_Generate(t *testing.T) {
	// Load config
	ctx := context.Background()
	configLoader := &config.MockLoader{}
	cfg, err := configLoader.Load(ctx)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Inject codec
	// opaqueCodec := token.NewOpaqueCodec("test-prefix-")

	// codec := token.NewJWTCodec("test-app", cfg.JWT.PrivateKey(), cfg.JWT.PublicKey())
	// if err != nil {
	// 	t.Fatal(err)
	// }

	privateKey := paseto.NewV4AsymmetricSecretKey()
	publicKeyHex := privateKey.Public().ExportHex()
	privateKeyHex := privateKey.ExportHex()
	codec, err := token.NewPasetoCodec(privateKeyHex, publicKeyHex, "test-app")
	if err != nil {
		t.Fatalf("Failed to create PASETO codec: %v", err)
	}

	uuidGenerator := app.NewGoogleUUID()
	mockStore := &token.MockStore{
		CreateFunc: func(ctx context.Context, record *token.Record) error {
			return nil
		},
		RevokeFunc: func(ctx context.Context, id string) error {
			return nil
		},
		RotateFunc: func(ctx context.Context, rfTokenID string, newRecord *token.Record) error {
			return nil
		},
		FindFunc: func(ctx context.Context, id string) (*token.Record, error) {
			return &token.Record{
				ID: id,
			}, nil
		},
	}

	manager := token.NewManager(codec, mockStore, uuidGenerator, cfg)
	options := token.GenerateOptions{
		UserID:   "user123",
		ClientID: "client456",
		Scopes:   []string{"read", "write"},
	}

	grant, err := manager.Generate(context.Background(), options)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if grant.AccessToken == "" {
		t.Errorf("Expected non-empty access token")
	}
}
