package http

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"auth-svc/pkg/app"
	"auth-svc/pkg/log"

	"github.com/gofiber/fiber/v3"
)

const serviceName = "auth-svc"

type shutdownFunc func(ctx context.Context) error

type Handler interface {
	Handle(r fiber.Router)
}

type Server struct {
	mode        app.Mode
	port        string
	fb          *fiber.App
	logger      log.Logger
	shutdownFns []shutdownFunc
}

func NewServer(mode app.Mode, port string, logger log.Logger, handlers ...Handler) *Server {
	fb := fiber.New(fiber.Config{
		AppName: serviceName,
	})
	for _, h := range handlers {
		h.Handle(fb)
	}

	return &Server{
		mode:   mode,
		port:   port,
		fb:     fb,
		logger: logger,
	}
}

func (s *Server) App() *fiber.App {
	return s.fb
}

func (s *Server) RegisterShutdownFunc(fns ...shutdownFunc) {
	s.shutdownFns = append(s.shutdownFns, fns...)
}

func (s *Server) Serve(ctx context.Context) {
	s.logger.Info(ctx, fmt.Sprintf("HTTP server serving on port %s, mode %s", s.port, s.mode))

	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := s.fb.Listen(":"+s.port, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			s.logger.Error(ctx, "http server serve error", "err", err)
		}
	}()

	s.shutdown(ctx, done)
}

func (s *Server) shutdown(ctx context.Context, servech <-chan struct{}) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-servech:
		s.logger.Info(ctx, "server channel closed, stopping HTTP server")
	case <-quit:
		s.logger.Info(ctx, "received OS shutdown signal, stopping HTTP server")
	case <-ctx.Done():
		s.logger.Info(ctx, "context cancelled, stopping HTTP server")
	}

	// Fresh context: the parent may already be cancelled, graceful drain still needs time.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := s.fb.ShutdownWithContext(shutdownCtx); err != nil {
		s.logger.Error(shutdownCtx, "http server shutdown error", "err", err)
	}

	for _, fn := range s.shutdownFns {
		if err := fn(shutdownCtx); err != nil {
			s.logger.Error(shutdownCtx, "http server shutdown callback error", "err", err)
		}
	}

	s.logger.Info(shutdownCtx, "HTTP server stopped")
}
