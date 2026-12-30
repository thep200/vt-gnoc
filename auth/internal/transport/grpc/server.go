package grpc

import (
	"context"
	"fmt"
	lognative "log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const _network = "tcp"

type ShutdownFunc func(ctx context.Context) error

type Server struct {
	port              string
	grpcServer        *grpc.Server
	listener          *net.TCPListener
	reflectable       bool
	shutdownCallbacks []ShutdownFunc
}

func NewServer(port string, grpcServer *grpc.Server, reflectable bool) (*Server, error) {
	listener, err := net.Listen(_network, fmt.Sprintf(":%s", port))
	if err != nil {
		return nil, fmt.Errorf("failed to listen on port %s: %v", port, err)
	}

	return &Server{
		port:        port,
		grpcServer:  grpcServer,
		listener:    listener.(*net.TCPListener),
		reflectable: reflectable,
	}, nil
}

func (s *Server) RegisterShutdownCallback(callback ...ShutdownFunc) {
	s.shutdownCallbacks = append(s.shutdownCallbacks, callback...)
}

func (s *Server) GetGRPCServer() *grpc.Server {
	return s.grpcServer
}

func (s *Server) Serve(ctx context.Context) {
	lognative.Printf("gRPC server is running on port %s\n", s.port)
	if s.reflectable {
		lognative.Println("gRPC reflection is enabled")
		reflection.Register(s.grpcServer)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := s.grpcServer.Serve(s.listener); err != nil {
			lognative.Printf("gRPC server failed to serve: %v\n", err)
		}
	}()

	s.shutdown(ctx, done)
}

func (s *Server) shutdown(ctx context.Context, serveCh <-chan struct{}) {
	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, os.Interrupt, syscall.SIGTERM)

	select {
	case <-serveCh:
		lognative.Println("Received gRPC server stopped serving signal!")
	case <-stopCh:
		lognative.Println("Received shutdown signal!")
	case <-ctx.Done():
		lognative.Println("Shutdown context cancelled. Forcing shutdown...")
	}

	lognative.Println("Shutting down gRPC server gracefully...")

	s.grpcServer.GracefulStop()
	if err := s.listener.Close(); err != nil {
		lognative.Printf("Error closing listener: %v\n", err)
	}

	for _, cb := range s.shutdownCallbacks {
		if err := cb(ctx); err != nil {
			lognative.Printf("Error executing shutdown callback: %v\n", err)
			continue
		}
	}

	lognative.Println("gRPC server shutdown gracefully")
}
