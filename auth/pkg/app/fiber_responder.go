package app

import (
	"fmt"

	"auth-svc/pkg/log"

	"github.com/gofiber/fiber/v3"
)

var _shouldShowDetail = map[string]bool{
	"local":       true,
	"debug":       true,
	"dev":         true,
	"develop":     true,
	"development": true,
	"uat":         true,
	"staging":     true,
	"test":        true,
	"production":  false,
	"prod":        false,
	"live":        false,
}

type FbResponder struct {
	mode   Mode
	logger log.Logger
	idgen  IDGenerator
}

func NewFbResponder(mode Mode, logger log.Logger, idGen IDGenerator) *FbResponder {
	return &FbResponder{
		mode:   mode,
		logger: logger,
		idgen:  idGen,
	}
}

func (*FbResponder) Success(c fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": true,
		"msg":    "success",
		"data":   data,
	})
}

func (*FbResponder) SuccessWithMsg(c fiber.Ctx, msg string, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": true,
		"msg":    msg,
		"data":   data,
	})
}

func (r *FbResponder) Bad(c fiber.Ctx, err error) error {
	logID, idErr := r.idgen.Gen()
	if idErr != nil {
		logID = "unknown"
	}

	msgLog := fmt.Sprintf("[LOG ID: %s] %s %s from %s error: %+v", logID, c.Method(), c.Path(), c.IP(), err)
	r.logger.Error(c.Context(), msgLog)

	msgShowed := msgLog
	if allowed, ok := _shouldShowDetail[string(r.mode)]; !ok || !allowed {
		msgShowed = fmt.Sprintf("error occurred. Please contact support with log ID: %s", logID)
	}

	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		"status": false,
		"msg":    msgShowed,
	})
}
