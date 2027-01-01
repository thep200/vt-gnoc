// Package http exposes the API described in docs/api-contract.md.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"service-request/internal/apperr"
	"service-request/internal/catalog"
	"service-request/internal/database"
	"service-request/internal/delegation"
	"service-request/internal/org"
	"service-request/internal/report"
	"service-request/internal/request"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	permissionAdmin = "sr:admin"
	localActor      = "actor"
	maxBody         = 1 << 20
)

type Auth interface {
	VerifyToken(ctx context.Context, token string) (string, error)
	HasPermission(ctx context.Context, userID, permission string) (bool, error)
}

type Server struct {
	app         *fiber.App
	db          *database.DB
	auth        Auth
	org         *org.Projection
	catalog     *catalog.Service
	requests    *request.Service
	delegations *delegation.Service
	reports     *report.Service
	logger      *slog.Logger
}

func NewServer(db *database.DB, auth Auth, projection *org.Projection, logger *slog.Logger) *Server {
	s := &Server{
		db: db, auth: auth, org: projection, logger: logger,
		catalog: catalog.NewService(db), requests: request.NewService(db), delegations: delegation.NewService(db),
		reports: report.NewService(db),
	}
	s.app = fiber.New(fiber.Config{AppName: "service-request", BodyLimit: maxBody, ErrorHandler: s.fail})
	s.routes()
	return s
}

func (s *Server) Listen(port string) error {
	return s.app.Listen(":"+port, fiber.ListenConfig{DisableStartupMessage: true})
}

func (s *Server) Shutdown(ctx context.Context) error { return s.app.ShutdownWithContext(ctx) }

func (s *Server) routes() {
	s.app.Get("/healthz", func(c fiber.Ctx) error {
		if err := s.db.Ping(c.Context()); err != nil {
			return c.SendStatus(fiber.StatusServiceUnavailable)
		}
		return c.SendString("ok")
	})

	g := s.app.Group("/api/v1", s.authenticate)
	g.Get("/me", handle(s.me))
	g.Get("/me/counts", handle(s.counts))
	g.Get("/catalog", handle(s.activeTypes))
	g.Get("/service-types/:id", handle(s.serviceType))

	g.Post("/requests", s.idempotent, handle(s.createRequest))
	g.Post("/requests/preview-approvers", handle(s.preview))
	g.Get("/requests", handle(s.listRequests))
	g.Get("/requests/:id", handle(s.getRequest))
	g.Patch("/requests/:id", handle(s.updateRequest))
	g.Post("/requests/:id/submit", s.idempotent, handle(s.byID(s.requests.Submit)))
	g.Post("/requests/:id/cancel", handle(s.byID(s.requests.Cancel)))
	g.Post("/requests/:id/comments", handle(s.comment))
	g.Post("/requests/:id/claim", handle(s.byID(s.requests.Claim)))
	g.Post("/requests/:id/assign", handle(s.assign))
	g.Post("/requests/:id/release", handle(s.byID(s.requests.Release)))
	g.Post("/requests/:id/resolve", handle(s.withNote(s.requests.Resolve)))
	g.Post("/requests/:id/confirm", handle(s.byID(s.requests.Confirm)))
	g.Post("/requests/:id/reopen", handle(s.withNote(s.requests.Reopen)))

	g.Get("/approvals/pending", handle(s.pendingApprovals))
	g.Post("/approvals/:id/approve", s.idempotent, handle(s.withComment(s.requests.Approve)))
	g.Post("/approvals/:id/reject", s.idempotent, handle(s.withComment(s.requests.Reject)))
	g.Post("/approvals/:id/return", s.idempotent, handle(s.withComment(s.requests.Return)))

	g.Get("/reports/requests", handle(s.requestReport))

	g.Get("/delegations", handle(s.listDelegations))
	g.Post("/delegations", handle(s.createDelegation))
	g.Post("/delegations/:id/revoke", handle(s.revokeDelegation))

	g.Get("/org-units", handle(s.orgUnits))
	g.Get("/employees", handle(s.employees))
	g.Get("/roles", handle(s.roles))

	a := g.Group("/admin")
	a.Get("/categories", handle(s.categories))
	a.Post("/categories", handle(s.createCategory))
	a.Get("/service-types", handle(s.managedTypes))
	a.Post("/service-types", handle(s.createType))
	a.Patch("/service-types/:id", handle(s.updateType))
	a.Put("/service-types/:id/form", handle(s.publishForm))
	a.Get("/service-types/:id/workflows", handle(s.workflows))
	a.Put("/service-types/:id/workflow", handle(s.publishWorkflow))
	a.Post("/service-types/:id/simulate", handle(s.simulate))
	a.Put("/org-units/:id/head", handle(s.setHead))
	a.Post("/org/sync", handle(s.syncOrg))
	a.Get("/requests/blocked", handle(s.blocked))
	a.Post("/requests/:id/reassign", handle(s.reassign))
}

// authenticate asks auth on every call, so a revoked token or a lost permission counts at once.
func (s *Server) authenticate(c fiber.Ctx) error {
	scheme, token, _ := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
	if token = strings.TrimSpace(token); !strings.EqualFold(scheme, "Bearer") || token == "" {
		return apperr.Unauthorized("Thiếu access token")
	}
	userID, err := s.auth.VerifyToken(c.Context(), token)
	if err != nil {
		return err
	}
	if userID == "" {
		return apperr.Unauthorized("Token không hợp lệ hoặc đã hết hạn")
	}
	isAdmin, err := s.auth.HasPermission(c.Context(), userID, permissionAdmin)
	if err != nil {
		return err
	}
	if err := s.org.EnsureEmployee(c.Context(), userID); err != nil {
		return err
	}
	c.Locals(localActor, request.Actor{ID: userID, IsAdmin: isAdmin})
	return c.Next()
}

func actorOf(c fiber.Ctx) request.Actor {
	actor, _ := c.Locals(localActor).(request.Actor)
	return actor
}

// handle wraps the result in the response envelope; errors go to fail.
func handle(fn func(c fiber.Ctx) (any, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		data, err := fn(c)
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"status": true, "msg": "success", "data": data})
	}
}

func (s *Server) fail(c fiber.Ctx, err error) error {
	status, msg := fiber.StatusInternalServerError, ""
	var known *apperr.Error
	var fromFiber *fiber.Error
	switch {
	case errors.As(err, &known):
		status, msg = known.Status, known.Msg
	case errors.As(err, &fromFiber):
		status, msg = fromFiber.Code, fromFiber.Message
	case database.IsBadText(err):
		status, msg = fiber.StatusBadRequest, "Dữ liệu chứa ký tự không hợp lệ"
	}
	if status >= fiber.StatusInternalServerError {
		id := uuid.NewString()
		s.logger.ErrorContext(c.Context(), "request failed", "log_id", id, "method", c.Method(), "path", c.Path(), "error", err)
		if msg == "" {
			msg = "Có lỗi xảy ra, hãy báo quản trị kèm mã " + id
		}
	}
	return c.Status(status).JSON(fiber.Map{"status": false, "msg": msg, "data": nil})
}

// body decodes a JSON body; an empty one leaves the zero value.
func body[T any](c fiber.Ctx) (T, error) {
	var v T
	raw := c.Body()
	if len(raw) == 0 {
		return v, nil
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, apperr.Invalid("Nội dung JSON không hợp lệ")
	}
	return v, nil
}

// pathID returns the :id parameter of a resource keyed by UUID.
func pathID(c fiber.Ctx) (string, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return "", apperr.NotFound("dữ liệu")
	}
	return id.String(), nil
}
