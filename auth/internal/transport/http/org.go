package http

import (
	"auth-svc/internal/org"
	"auth-svc/pkg/app"

	"github.com/gofiber/fiber/v3"
)

type OrgHandler struct {
	org       *org.Service
	responder *app.FbResponder
	guard     fiber.Handler
}

var _ Handler = (*OrgHandler)(nil)

func NewOrgHandler(service *org.Service, responder *app.FbResponder, guard fiber.Handler) *OrgHandler {
	return &OrgHandler{org: service, responder: responder, guard: guard}
}

func (h *OrgHandler) Handle(r fiber.Router) {
	g := r.Group("/api/v1/org", h.guard)
	g.Get("/units", h.listUnits)
	g.Put("/units/:id/head", h.setHead)
	g.Put("/units/:id/parent", h.setParent)
	g.Post("/sync", h.sync)
}

func (h *OrgHandler) listUnits(c fiber.Ctx) error {
	units, err := h.org.Units(c.Context())
	return h.respond(c, units, err)
}

func (h *OrgHandler) setHead(c fiber.Ctx) error {
	// A null or empty user_id removes the manual head.
	var req struct {
		UserID string `json:"user_id"`
	}
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	return h.respond(c, nil, h.org.SetManualHead(c.Context(), c.Params("id"), req.UserID, currentUserID(c)))
}

func (h *OrgHandler) setParent(c fiber.Ctx) error {
	var req struct {
		ParentID string `json:"parent_id"`
	}
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	return h.respond(c, nil, h.org.SetParent(c.Context(), c.Params("id"), req.ParentID))
}

func (h *OrgHandler) sync(c fiber.Ctx) error {
	result, err := h.org.Sync(c.Context())
	return h.respond(c, result, err)
}

func (h *OrgHandler) respond(c fiber.Ctx, data any, err error) error {
	if err != nil {
		return h.responder.Bad(c, err)
	}
	return h.responder.Success(c, data)
}
