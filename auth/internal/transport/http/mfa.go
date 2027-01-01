package http

import (
	"errors"
	"time"

	"auth-svc/config"
	"auth-svc/internal/authority"
	"auth-svc/internal/mfa"
	"auth-svc/internal/token"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"

	"github.com/gofiber/fiber/v3"
)

type MFAHandler struct {
	config    *config.Config
	logger    log.Logger
	mfasvc    *mfa.Service
	authsvc   *authority.Service
	tkmanager *token.Manager
	responder *app.FbResponder
}

func NewMFAHandler(
	config *config.Config,
	logger log.Logger,
	mfasvc *mfa.Service,
	authsvc *authority.Service,
	tkmanager *token.Manager,
	responder *app.FbResponder,
) *MFAHandler {
	return &MFAHandler{
		config:    config,
		logger:    logger,
		mfasvc:    mfasvc,
		authsvc:   authsvc,
		tkmanager: tkmanager,
		responder: responder,
	}
}

func (m *MFAHandler) Handle(c fiber.Router) {
	g := c.Group("/api/v1/mfa", m.EnsureChallengeTokenMdw)

	g.Post("/activate", m.activateMFA)
	g.Post("/verify", m.VerifyMFA)
	g.Post("/recovery", m.recovery)
}

func (m *MFAHandler) EnsureChallengeTokenMdw(c fiber.Ctx) error {
	token, err := bearerToken(c)
	if err != nil {
		return m.responder.Bad(c, err)
	}

	claims, err := m.authsvc.AuthorizeChallenge(c.Context(), token)
	if err != nil {
		return m.responder.Bad(c, err)
	}

	c.Locals(localUserID, claims.UserID)

	return c.Next()
}

func (m *MFAHandler) setupMFA(c fiber.Ctx) error {
	// UserID from context
	userID := currentUserID(c)

	// Setup MFA
	out, err := m.mfasvc.SetupMFA(c.Context(), userID)
	if err != nil {
		return m.responder.Bad(c, err)
	}

	return m.responder.Success(c, out)
}

func (m *MFAHandler) activateMFA(c fiber.Ctx) error {
	// Parse request body
	req := struct {
		Code string `json:"code"`
	}{}
	if err := c.Bind().JSON(&req); err != nil {
		return m.responder.Bad(c, err)
	}
	if req.Code == "" {
		return m.responder.Bad(c, errors.New("MFA code is required"))
	}

	// UserID from context
	userID := currentUserID(c)

	codes, err := m.mfasvc.ActivateMFA(c.Context(), userID, req.Code)
	if err != nil {
		return m.responder.Bad(c, err)
	}
	data := map[string]interface{}{
		"message":        "MFA activated successfully",
		"recovery_codes": codes,
	}

	return m.responder.Success(c, data)
}

func (m *MFAHandler) VerifyMFA(c fiber.Ctx) error {
	// Parse request body
	req := struct {
		Code string `json:"code"`
	}{}
	if err := c.Bind().JSON(&req); err != nil {
		return m.responder.Bad(c, err)
	}

	// UserID from context
	userID := currentUserID(c)

	if err := m.authsvc.EnsureCanReceiveTokens(c.Context(), userID); err != nil {
		return m.responder.Bad(c, err)
	}

	// Verify MFA code
	ok, err := m.mfasvc.VerifyMFACode(c.Context(), userID, req.Code)
	if err != nil {
		return m.responder.Bad(c, err)
	}
	if !ok {
		return m.responder.Bad(c, errors.New("invalid MFA code"))
	}

	// Generate token grant
	gopt := token.GenerateOptions{
		UserID:     userID,
		ClientID:   token.ClientIDDefault,
		Scopes:     []string{token.ScopeDefault},
		AccessTTL:  time.Duration(m.config.JWT.AccessTokenExpirySeconds) * time.Second,
		RefreshTTL: time.Duration(m.config.JWT.RefreshTokenExpirySeconds) * time.Second,
		TokenType:  m.config.JWT.TokenType,
	}
	grant, err := m.tkmanager.Generate(c.Context(), gopt)
	if err != nil {
		return m.responder.Bad(c, err)
	}

	return m.responder.Success(c, grant)
}

func (m *MFAHandler) recovery(c fiber.Ctx) error {
	// Parse request body
	req := struct {
		RecoveryCode string `json:"recovery_code"`
	}{}
	if err := c.Bind().JSON(&req); err != nil {
		return m.responder.Bad(c, err)
	}

	// UserID from context
	userID := currentUserID(c)

	if _, err := m.mfasvc.VerifyRecoveryCode(c.Context(), userID, req.RecoveryCode); err != nil {
		return m.responder.Bad(c, err)
	}

	return m.responder.Success(c, map[string]string{"message": "MFA recovery code verified successfully"})
}
