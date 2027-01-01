package main

import (
	"context"
	"io/fs"
	"os"

	"auth-svc/config"
	"auth-svc/internal/authn"
	"auth-svc/internal/authority"
	"auth-svc/internal/authz"
	"auth-svc/internal/authz/policy"
	"auth-svc/internal/cache"
	"auth-svc/internal/database"
	"auth-svc/internal/directory"
	"auth-svc/internal/directory/postgres"
	"auth-svc/internal/mfa"
	"auth-svc/internal/org"
	"auth-svc/internal/token"
	"auth-svc/internal/transport/http"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"
	"auth-svc/web"

	lognative "log"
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

	redis, err := cache.NewRedis(ctx, cfg)
	if err != nil {
		lognative.Fatalf("Failed to create redis client: %v", err)
	}

	logger := log.Load(ctx, servicename, cfg, mode.IsLocal())

	// Database connection
	db, err := database.NewAuth(ctx, logger, cfg)
	if err != nil {
		lognative.Fatalf("Failed to create auth_svc database pool: %v", err)
	}
	if err := db.Ping(ctx); err != nil {
		lognative.Fatalf("Failed to ping auth_svc database: %v", err)
	}

	ulidGenerator := app.NewOklogULID()
	uuidGenerator := app.NewGoogleUUID()
	responder := app.NewFbResponder(mode, logger, ulidGenerator)

	// RBAC Service
	mfastore := postgres.NewMFA(logger, db)
	userstore := postgres.NewUser(logger, db)
	rolestore := postgres.NewRole(logger, db)
	permissionStore := postgres.NewPermission(logger, db)
	departmentStore := postgres.NewDepartment(logger, db)
	policySource := policy.NewDirectorySource(logger, rolestore)
	ctxChecker := authz.NewCtxCheckerDB(userstore, logger)
	authorizer, err := authz.NewCasbin(ctx, logger, redis, policySource, ctxChecker.CheckFn)
	if err != nil {
		lognative.Fatalf("Failed to create casbin authorizer: %v", err)
	}
	dir := directory.NewService(
		logger,
		uuidGenerator,
		userstore,
		rolestore,
		permissionStore,
		departmentStore,
	)

	// Token Manager
	tkcodec := token.NewJWTCodec(servicename, cfg.JWT.PrivateKey(), cfg.JWT.PublicKey())
	tkstore := token.NewStoreDB(db, logger)
	tkmanager := token.NewManager(tkcodec, tkstore, uuidGenerator, cfg)

	// mfa
	mfaprovider := mfa.NewTOTP(servicename, redis)
	mfaservice := mfa.NewService(mfaprovider, logger, mfastore, userstore)

	// Authority Service
	dbAuthenticator := authn.NewDBAuthenticator(logger, userstore)
	ldapAuthenticator := authn.NewLDAPAuthenticator(cfg, logger, dir)
	authorityService := authority.NewService(
		tkmanager,
		authorizer,
		logger,
		mfaservice,
		ulidGenerator,
		cfg,
		userstore,
		ldapAuthenticator, dbAuthenticator,
	)

	// Handler
	healthHandler := app.NewHTTPHealthHandler()
	superAdminGuard := http.RequireSuperAdmin(authorityService)
	directoryHandler := http.NewDirectoryHandler(dir, responder, superAdminGuard, http.RequireSelf(authorityService), authorizer, logger)
	tokenAdminHandler := http.NewTokenAdminHandler(logger, tkmanager, tkstore, responder, superAdminGuard)
	authHandler := http.NewAuthHandler(logger, authorityService, mfaservice, responder, dir)
	mfaHandler := http.NewMFAHandler(cfg, logger, mfaservice, authorityService, tkmanager, responder)
	adminFiles, err := fs.Sub(web.Admin, "admin")
	if err != nil {
		lognative.Fatalf("Failed to load admin UI: %v", err)
	}
	adminHandler := http.NewAdminHandler(adminFiles)

	orgHandler := http.NewOrgHandler(
		org.NewService(cfg.LDAP.OrgSync, org.NewLDAPSource(cfg.LDAP), db, uuidGenerator, logger), responder, superAdminGuard)

	// HTTP Server
	server := http.NewServer(
		mode,
		cfg.HTTP.Port,
		logger,
		healthHandler, directoryHandler, orgHandler, tokenAdminHandler, authHandler, adminHandler, mfaHandler,
	)

	server.RegisterShutdownFunc(
		db.Close,
		redis.Close,
		logger.Close,
	)

	server.Serve(ctx)
}
