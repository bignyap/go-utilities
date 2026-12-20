package server

import (
	"context"
	"net"

	"github.com/bignyap/go-utilities/logger"
	"google.golang.org/grpc"
)

type GRPCServer struct {
	config      *Config
	grpcServer  *grpc.Server
	grpcOptions []grpc.ServerOption
	logger      logger.Logger
	handlers    []Handler
	shutdownFn  []func()
}

type GRPCServerOption func(*GRPCServer)

func WithGRPCLogger(logger logger.Logger) GRPCServerOption {
	return func(s *GRPCServer) {
		s.logger = logger
	}
}

func WithGRPCHandler(handler Handler) GRPCServerOption {
	return func(s *GRPCServer) {
		s.handlers = append(s.handlers, handler)
	}
}

func WithGRPCShutdownFunc(fn func()) GRPCServerOption {
	return func(s *GRPCServer) {
		s.shutdownFn = append(s.shutdownFn, fn)
	}
}

func WithGRPCServerOptions(opts ...grpc.ServerOption) GRPCServerOption {
	return func(s *GRPCServer) {
		s.grpcOptions = append(s.grpcOptions, opts...)
	}
}

func NewGRPCServer(cfg *Config, opts ...GRPCServerOption) *GRPCServer {
	if cfg == nil {
		cfg = DefaultConfig(ServerGRPC)
	}

	s := &GRPCServer{
		config:     cfg,
		handlers:   []Handler{},
		shutdownFn: []func(){},
	}

	for _, opt := range opts {
		opt(s)
	}

	s.logger = resolveLogger(s.logger)
	s.grpcServer = grpc.NewServer(s.grpcOptions...)

	return s
}

func (s *GRPCServer) Server() *grpc.Server {
	return s.grpcServer
}

func (s *GRPCServer) Start() error {
	ctx := context.Background()
	for _, h := range s.handlers {
		if err := h.Setup(s); err != nil {
			s.logger.Error(ctx, "gRPC handler setup failed", err)
			return err
		}
	}

	lis, err := net.Listen("tcp", ":"+s.config.Port) // #nosec G102 -- container gRPC server binds all interfaces
	if err != nil {
		s.logger.Error(ctx, "Failed to listen", err)
		return err
	}

	s.logger.WithFields(
		logger.String("port", s.config.Port),
		logger.String("env", s.config.Environment),
		logger.String("version", s.config.Version),
	).Info(ctx, "Starting gRPC server")

	go func() {
		if err := s.grpcServer.Serve(lis); err != nil {
			s.logger.Error(ctx, "gRPC server failed", err)
		}
	}()

	return waitForShutdownSignal(s.config.ShutdownTimeout, s.logger, "Shutdown signal received for gRPC", s.Shutdown)
}

func (s *GRPCServer) Shutdown(ctx context.Context) error {
	for _, fn := range s.shutdownFn {
		fn()
	}
	for _, h := range s.handlers {
		if err := h.Shutdown(); err != nil {
			s.logger.Error(ctx, "Handler shutdown error", err)
		}
	}
	s.grpcServer.GracefulStop()
	s.logger.Info(ctx, "gRPC server shut down cleanly")
	return nil
}

func (s *GRPCServer) GetLogger() logger.Logger {
	return s.logger
}
