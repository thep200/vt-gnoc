package http

import (
	"strings"

	"auth-svc/internal/token"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"

	"github.com/gofiber/fiber/v3"
)

// TokenAdminHandler lists OAuth token records for super_admin and revokes them by id.
// Rotation goes through the public /api/v1/auth/refresh endpoint with the record's refresh token.
type TokenAdminHandler struct {
	logger    log.Logger
	manager   *token.Manager
	store     token.Store
	responder *app.FbResponder
	guard     fiber.Handler
}

var _ Handler = (*TokenAdminHandler)(nil)

func NewTokenAdminHandler(logger log.Logger, manager *token.Manager, store token.Store, responder *app.FbResponder, guard fiber.Handler) *TokenAdminHandler {
	return &TokenAdminHandler{
		logger:    logger,
		manager:   manager,
		store:     store,
		responder: responder,
		guard:     guard,
	}
}

func (h *TokenAdminHandler) Handle(r fiber.Router) {
	g := r.Group("/api/v1/tokens", h.guard)

	g.Get("/", h.list)
	g.Post("/:id/revoke", h.revoke)
}

type tokenPage struct {
	Items  []token.AdminRecord `json:"items"`
	Total  int64               `json:"total"`
	Limit  int32               `json:"limit"`
	Offset int32               `json:"offset"`
}

func (h *TokenAdminHandler) list(c fiber.Ctx) error {
	limit, offset, query := pagination(c)
	filter := token.ListFilter{
		Query:  query,
		Status: strings.TrimSpace(c.Query("status")),
		UserID: strings.TrimSpace(c.Query("user_id")),
		Limit:  int32(limit),
		Offset: int32(offset),
	}.Normalized()

	items, total, err := h.manager.List(c.Context(), filter)
	if err != nil {
		return h.responder.Bad(c, err)
	}
	if items == nil {
		items = []token.AdminRecord{}
	}
	return h.responder.Success(c, tokenPage{Items: items, Total: total, Limit: filter.Limit, Offset: filter.Offset})
}

// revoke accepts a token id or a family id: Store.Revoke matches both, so passing family_id revokes the whole family.
func (h *TokenAdminHandler) revoke(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.store.Revoke(c.Context(), id); err != nil {
		return h.responder.Bad(c, err)
	}
	h.logger.Info(c.Context(), "admin revoked token", "id", id, "by", currentUserID(c))
	return h.responder.Success(c, nil)
}
