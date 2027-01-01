package authority

import (
	"context"
	"errors"
	"time"

	"auth-svc/config"
	"auth-svc/internal/authn"
	"auth-svc/internal/authz"
	"auth-svc/internal/directory"
	"auth-svc/internal/mfa"
	"auth-svc/internal/token"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"
)

var (
	ErrForbidden              = errors.New("forbidden")
	ErrPasswordChangeRequired = errors.New("password change required")
)

// AccountReader reads the current state of an account.
type AccountReader interface {
	GetByID(ctx context.Context, id string) (*directory.User, error)
}

type Service struct {
	tkmanager      *token.Manager
	authenticators []authn.Authenticator
	authorizer     authz.Authorizer
	mfaservice     *mfa.Service
	logger         log.Logger
	idgen          app.IDGenerator
	config         *config.Config
	accounts       AccountReader
}

func NewService(
	tkmanager *token.Manager,
	authorizer authz.Authorizer,
	logger log.Logger,
	mfaservice *mfa.Service,
	idgen app.IDGenerator,
	config *config.Config,
	accounts AccountReader,
	authenticators ...authn.Authenticator,
) *Service {
	return &Service{
		tkmanager:      tkmanager,
		authenticators: authenticators,
		authorizer:     authorizer,
		mfaservice:     mfaservice,
		logger:         logger,
		idgen:          idgen,
		config:         config,
		accounts:       accounts,
	}
}

type LoginPayload struct {
	Username string
	Password string
	ClientID string
}

func (p *LoginPayload) GetClientID() string {
	if p.ClientID == "" {
		return token.ClientIDDefault
	}
	return p.ClientID
}

func (s *Service) Login(ctx context.Context, p LoginPayload) (*token.Grant, error) {
	// Authenticate user with the provided authenticators
	var (
		user *authn.Identity
		err  error
	)
	for _, authenticator := range s.authenticators {
		user, err = authenticator.Authenticate(ctx, p.Username, p.Password)
		if err != nil {
			s.logger.Info(ctx, "Authenticator %T failed to authenticate user %s: %v", authenticator, p.Username, err)
			continue
		}
		break
	}
	if err != nil {
		return nil, err
	}

	if user.MustChangePassword {
		return &token.Grant{PasswordChangeRequired: true}, nil
	}

	// Check if MFA is enabled for the user then generate a challenge token if it is enabled
	mfaRecord, err := s.mfaservice.GetMFARecordByUserID(ctx, user.ID)
	if err != nil && !errors.Is(err, directory.ErrNotFound) {
		return nil, err
	}
	if mfaRecord != nil && mfaRecord.Enabled {
		return s.generateChallengeGrant(ctx, user.ID, p.GetClientID())
	}

	// Not activated yet: hand out a fresh secret on every login, so a QR code seen
	// during an abandoned setup is worthless afterwards.
	out, err := s.mfaservice.RestartSetup(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	grant, err := s.generateChallengeGrant(ctx, user.ID, p.GetClientID())
	if err != nil {
		return nil, err
	}
	grant.MFARequiredActivate = true
	grant.MFAOtpauthURL = out.CodeURI
	return grant, nil
}

func (s *Service) generateChallengeGrant(ctx context.Context, userID, clientID string) (*token.Grant, error) {
	opt := token.GenerateOptions{
		UserID:    userID,
		ClientID:  clientID,
		Scopes:    []string{token.ScopeChallenge},
		AccessTTL: time.Duration(s.config.JWT.ChallengeTokenExpirySeconds) * time.Second,
		TokenType: s.config.JWT.TokenType,
	}
	tkstr, err := s.tkmanager.GenerateChallengeToken(ctx, opt)
	if err != nil {
		return nil, err
	}

	return &token.Grant{
		MFAChallengeToken: tkstr,
	}, nil
}

func (s *Service) Authorize(ctx context.Context, tk string) (*token.Claims, error) {
	claims, err := s.tkmanager.Verify(ctx, tk)
	if err != nil {
		return nil, err
	}

	return claims, nil
}

func (s *Service) AuthorizeChallenge(ctx context.Context, tk string) (*token.Claims, error) {
	claims, err := s.tkmanager.VerifyChallengeToken(ctx, tk)
	if err != nil {
		return nil, err
	}

	return claims, nil
}

func (s *Service) AuthorizeRefreshTk(ctx context.Context, tk string) (*token.Claims, error) {
	claims, err := s.tkmanager.VerifyRefreshToken(ctx, tk)
	if err != nil {
		return nil, err
	}

	return claims, nil
}

// EnsureCanReceiveTokens must pass before an access token is issued outside Login:
// a challenge or refresh token may predate a password reset or a deactivation.
func (s *Service) EnsureCanReceiveTokens(ctx context.Context, userID string) error {
	user, err := s.accounts.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Status != directory.UserStatusActive {
		return directory.ErrUserInactive
	}
	if user.MustChangePass {
		return ErrPasswordChangeRequired
	}
	return nil
}

func (s *Service) Refresh(ctx context.Context, userID, tkID string) (*token.Grant, error) {
	if err := s.EnsureCanReceiveTokens(ctx, userID); err != nil {
		return nil, err
	}

	grant, err := s.tkmanager.Refresh(ctx, tkID)
	if err != nil {
		return nil, err
	}

	return grant, nil
}

func (s *Service) Allow(ctx context.Context, tk string, permission string) (bool, error) {
	claims, err := s.tkmanager.Verify(ctx, tk)
	if err != nil {
		return false, err
	}

	if ok := s.authorizer.CheckPermission(withSubject(ctx, claims.UserID), claims.UserID, permission); !ok {
		return false, err
	}

	return true, nil
}

func (s *Service) QuickAllow(ctx context.Context, userID string, permission string) (bool, error) {
	if ok := s.authorizer.CheckPermission(withSubject(ctx, userID), userID, permission); !ok {
		return false, nil
	}

	return true, nil
}

// withSubject attaches the authorization context the policy matcher requires;
// without it every non-super-admin and super-admin check alike is denied.
func withSubject(ctx context.Context, userID string) context.Context {
	return authz.WithAuthorizationContext(ctx, &authz.AuthorizationContext{
		UserID: userID,
		Hour:   time.Now().Hour(),
	})
}

func (s *Service) Logout(ctx context.Context, accessToken string) error {
	if err := s.tkmanager.Revoke(ctx, accessToken); err != nil {
		return err
	}

	return nil
}

func (s *Service) AuthorizeSuperAdmin(ctx context.Context, tk string) (*token.Claims, error) {
	claims, err := s.tkmanager.Verify(ctx, tk)
	if err != nil {
		return nil, err
	}

	if !s.authorizer.HasRole(ctx, claims.UserID, authz.RoleSuperAdmin) {
		return nil, ErrForbidden
	}

	return claims, nil
}
