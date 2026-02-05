package server

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v2"
)

// RouteRegistrar registers routes on a Fiber app.
type RouteRegistrar interface {
	RegisterRoutes(app *fiber.App)
}

// Server wraps a Fiber app and exposes lifecycle helpers.
type Server struct {
	app *fiber.App
}

// New creates a server and registers routes from the provided registrar.
func New(r RouteRegistrar) *Server {
	app := fiber.New()
	r.RegisterRoutes(app)
	return &Server{app: app}
}

// Start begins listening in a goroutine and returns an error channel.
func (s *Server) Start(addr string) chan error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.app.Listen(addr)
	}()
	log.Printf("server listening %s", addr)
	return errCh
}

// Shutdown attempts a graceful shutdown.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.app.Shutdown()
}
