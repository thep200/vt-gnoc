package app

import "github.com/gofiber/fiber/v3"

type HTTPHealthHandler struct{}

func NewHTTPHealthHandler() *HTTPHealthHandler {
	return &HTTPHealthHandler{}
}

func (h *HTTPHealthHandler) Handle(r fiber.Router) {
	r.Get("/health", h.check)
}

func (*HTTPHealthHandler) check(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON("ok")
}
