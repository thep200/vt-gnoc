package http

import (
	"context"
	"errors"
	"strings"

	"auth-svc/internal/authority"
	"auth-svc/internal/mfa"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"

	"github.com/gofiber/fiber/v3"
)

const bearerPrefix = "bearer "

var errMissingBearer = errors.New("missing bearer token")

// PasswordChanger replaces a password that must be changed before login.
type PasswordChanger interface {
	ChangeExpiredPassword(ctx context.Context, username, oldPassword, newPassword string) error
}

type AuthHandler struct {
	passwords    PasswordChanger
	logger       log.Logger
	authoritySvc *authority.Service
	mfaSvc       *mfa.Service
	responder    *app.FbResponder
}

var _ Handler = (*AuthHandler)(nil)

func NewAuthHandler(
	logger log.Logger,
	authorityService *authority.Service,
	mfasvc *mfa.Service,
	responder *app.FbResponder,
	passwords PasswordChanger,
) *AuthHandler {
	return &AuthHandler{
		logger:       logger,
		authoritySvc: authorityService,
		responder:    responder,
		mfaSvc:       mfasvc,
		passwords:    passwords,
	}
}

func (r *AuthHandler) Handle(c fiber.Router) {
	g := c.Group("/api/v1/auth")

	g.Post("/login", r.login)
	g.Post("/password", r.changePassword)
	g.Post("/refresh", r.EnsureRefreshTokenMdw, r.refresh)
	g.Post("/logout", r.AuthMdw, r.logout)
	g.Get("/verify", r.verify)
	g.Post("/allow", r.AuthMdw, r.allow)
	g.Get("/me", r.AuthMdw, r.me)
}

func (r *AuthHandler) AuthMdw(c fiber.Ctx) error {
	token, err := bearerToken(c)
	if err != nil {
		return r.responder.Bad(c, err)
	}

	claims, err := r.authoritySvc.Authorize(c.Context(), token)
	if err != nil {
		return r.responder.Bad(c, err)
	}

	c.Locals(localUserID, claims.UserID)

	return c.Next()
}

func (r *AuthHandler) EnsureRefreshTokenMdw(c fiber.Ctx) error {
	token, err := bearerToken(c)
	if err != nil {
		return r.responder.Bad(c, err)
	}

	claims, err := r.authoritySvc.AuthorizeRefreshTk(c.Context(), token)
	if err != nil {
		return r.responder.Bad(c, err)
	}

	c.Locals(localUserID, claims.UserID)
	c.Locals(refreshTokenID, claims.ID)

	return c.Next()
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	ClientID string `json:"client_id"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type allowRequest struct {
	Permission string `json:"permission"`
}

type allowResponse struct {
	Allowed bool `json:"allowed"`
}

func (r *AuthHandler) login(c fiber.Ctx) error {
	var req loginRequest
	if err := c.Bind().JSON(&req); err != nil {
		return r.responder.Bad(c, err)
	}
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		return r.responder.Bad(c, errors.New("username and password are required"))
	}

	grant, err := r.authoritySvc.Login(c.Context(), authority.LoginPayload{
		Username: strings.TrimSpace(req.Username),
		Password: req.Password,
		ClientID: req.ClientID,
	})
	if err != nil {
		return r.responder.Bad(c, err)
	}
	return r.responder.Success(c, grant)
}

type changePasswordBody struct {
	Username    string `json:"username"`
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (r *AuthHandler) changePassword(c fiber.Ctx) error {
	var req changePasswordBody
	if err := c.Bind().JSON(&req); err != nil {
		return r.responder.Bad(c, err)
	}
	if strings.TrimSpace(req.Username) == "" || req.OldPassword == "" || req.NewPassword == "" {
		return r.responder.Bad(c, errors.New("username, old_password and new_password are required"))
	}
	if err := r.passwords.ChangeExpiredPassword(c.Context(), req.Username, req.OldPassword, req.NewPassword); err != nil {
		return r.responder.Bad(c, err)
	}
	return r.responder.Success(c, nil)
}

func (r *AuthHandler) me(c fiber.Ctx) error {
	accessToken, err := bearerToken(c)
	if err != nil {
		return r.responder.Bad(c, err)
	}

	claims, err := r.authoritySvc.Authorize(c.Context(), accessToken)
	if err != nil {
		return r.responder.Bad(c, err)
	}
	return r.responder.Success(c, claims)
}

func (r *AuthHandler) refresh(c fiber.Ctx) error {
	// Get refresh token id
	reftkID := currentRefreshTokenID(c)

	grant, err := r.authoritySvc.Refresh(c.Context(), currentUserID(c), reftkID)
	if err != nil {
		return r.responder.Bad(c, err)
	}
	return r.responder.Success(c, grant)
}

func (r *AuthHandler) logout(c fiber.Ctx) error {
	accessToken, err := bearerToken(c)
	if err != nil {
		return r.responder.Bad(c, err)
	}

	if err := r.authoritySvc.Logout(c.Context(), accessToken); err != nil {
		return r.responder.Bad(c, err)
	}
	return r.responder.Success(c, nil)
}

func (r *AuthHandler) verify(c fiber.Ctx) error {
	accessToken, err := bearerToken(c)
	if err != nil {
		return r.responder.Bad(c, err)
	}

	claims, err := r.authoritySvc.Authorize(c.Context(), accessToken)
	if err != nil {
		return r.responder.Bad(c, err)
	}
	return r.responder.Success(c, claims)
}

func (r *AuthHandler) allow(c fiber.Ctx) error {
	accessToken, err := bearerToken(c)
	if err != nil {
		return r.responder.Bad(c, err)
	}
	var req allowRequest
	if err := c.Bind().JSON(&req); err != nil {
		return r.responder.Bad(c, err)
	}
	if req.Permission == "" {
		return r.responder.Bad(c, errors.New("permission is required"))
	}

	allowed, err := r.authoritySvc.Allow(c.Context(), accessToken, req.Permission)
	if err != nil {
		return r.responder.Bad(c, err)
	}
	return r.responder.Success(c, allowResponse{Allowed: allowed})
}

func bearerToken(c fiber.Ctx) (string, error) {
	header := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
	if len(header) <= len(bearerPrefix) || !strings.EqualFold(header[:len(bearerPrefix)], bearerPrefix) {
		return "", errMissingBearer
	}
	tk := strings.TrimSpace(header[len(bearerPrefix):])
	if tk == "" {
		return "", errMissingBearer
	}
	return tk, nil
}
