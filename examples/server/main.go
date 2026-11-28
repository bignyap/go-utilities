package main

import (
	"context"
	"fmt"

	"github.com/bignyap/go-utilities/logger"
	"github.com/bignyap/go-utilities/server"
	"github.com/gin-gonic/gin"
)

// SampleHandler demonstrates a basic route handler using ResponseWriter
type SampleHandler struct {
	log    logger.Logger
	writer *server.ResponseWriter
}

func NewSampleHandler(log logger.Logger) *SampleHandler {
	return &SampleHandler{log: log}
}

func (h *SampleHandler) Setup(s server.Server) error {
	httpSrv, ok := s.(server.HTTPServerInterface)
	if !ok {
		return fmt.Errorf("expected HTTPServerInterface")
	}
	h.writer = httpSrv.GetResponseWriter()
	router := httpSrv.Router()
	router.GET("/ping", h.handlePing)
	router.GET("/error", h.handleError)
	return nil
}

func (h *SampleHandler) Shutdown() error {
	h.log.Info(context.Background(), "Shutting down SampleHandler")
	return nil
}

func (h *SampleHandler) handlePing(c *gin.Context) {
	h.writer.Success(c, gin.H{"message": "pong"})
}

func (h *SampleHandler) handleError(c *gin.Context) {
	err := fmt.Errorf("something went wrong")
	h.writer.InternalServerError(c, err)
}

func main() {
	ctx := context.Background()

	config := server.DefaultConfig(server.ServerHTTP)
	config.Port = "8080"
	config.Environment = "dev"
	config.Version = "1.0.0"

	// Assume you already have your logger
	logger := &logger.DefaultLogger{}
	handler := NewSampleHandler(logger)

	s := server.NewHTTPServer(
		config,
		server.WithLogger(logger),
		server.WithHandler(handler),
	)

	if err := s.Start(); err != nil {
		logger.Error(ctx, "Server failed", err)
	}
}
