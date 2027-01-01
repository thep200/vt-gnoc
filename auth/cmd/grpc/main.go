package main

import (
	"context"
	lognative "log"
	"os"

	grpclib "google.golang.org/grpc"

	"auth-svc/config"
	"auth-svc/gen/proto/authsvcpb"
	"auth-svc/internal/database"
	"auth-svc/internal/directory/postgres"
	"auth-svc/internal/org"
	"auth-svc/internal/token"
	transportgrpc "auth-svc/internal/transport/grpc"
	"auth-svc/internal/transport/grpc/interceptor"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"
)

const servicename = "auth-svc"

func main() {
	ctx := context.Background()

	if err := config.LoadEnv(ctx); err != nil {
		lognative.Printf("Error loading .env file: %+v", err)
	}
	mode := app.Str2Mode(os.Getenv("MODE"))

	cfg, err := (&config.ViperLoader{}).Load(ctx)
	if err != nil {
		lognative.Fatalf("Load config get error: %v", err)
	}
	cfg.Validate()

	logger := log.Load(ctx, servicename, cfg, mode.IsLocal())

	// Database connection
	db, err := database.NewAuth(ctx, logger, cfg)
	if err != nil {
		lognative.Fatalf("Failed to create auth_svc database pool: %v", err)
	}
	if err := db.Ping(ctx); err != nil {
		lognative.Fatalf("Failed to ping auth_svc database: %v", err)
	}

	secret := func() string { return cfg.App.InternalSecret }
	grpcServer := grpclib.NewServer(
		grpclib.ChainUnaryInterceptor(
			interceptor.UnaryRecover(),
			interceptor.UnaryInternalSecret(secret),
		),
		grpclib.ChainStreamInterceptor(
			interceptor.StreamRecover(),
			interceptor.StreamInternalSecret(secret),
		),
	)
	app.RegisterHealth(grpcServer)

	idGenerator := app.NewGoogleUUID()
	tokens := token.NewManager(
		token.NewJWTCodec(servicename, cfg.JWT.PrivateKey(), cfg.JWT.PublicKey()),
		token.NewStoreDB(db, logger), idGenerator, cfg)
	organisation := org.NewService(cfg.LDAP.OrgSync, org.NewLDAPSource(cfg.LDAP), db, idGenerator, logger)
	authsvcpb.RegisterAuthServiceServer(grpcServer,
		transportgrpc.NewAuthService(tokens, postgres.NewUser(logger, db), organisation, logger))

	server, err := transportgrpc.NewServer(cfg.GRPC.Port, grpcServer, cfg.GRPC.Reflectable)
	if err != nil {
		lognative.Fatalf("Failed to start gRPC server: %v", err)
	}
	syncCtx, stopSync := context.WithCancel(ctx)
	go organisation.RunPeriodically(syncCtx)
	server.RegisterShutdownCallback(
		func(context.Context) error { stopSync(); return nil },
		db.Close, logger.Close,
	)
	server.Serve(ctx)
}
