package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/adsremedy/countries-api/internal/handlers"
	"github.com/adsremedy/countries-api/pkg/server"
)

// Routes composes multiple route registrars into a single server.RouteRegistrar.
// Add new registrars here when you introduce more transport handlers (metrics, admin, v2, etc.).
type Routes struct {
	registrars []server.RouteRegistrar
}

// New creates a Routes registrar from one or more registrars.
func New(regs ...server.RouteRegistrar) *Routes {
	return &Routes{registrars: regs}
}

// RegisterRoutes implements server.RouteRegistrar by delegating to composed registrars.
func (r *Routes) RegisterRoutes(app *fiber.App) {
	for _, reg := range r.registrars {
		reg.RegisterRoutes(app)
	}
}

// Convenience: create a Routes registrar from a handlers.Handler instance.
func NewWithHandler(h *handlers.Handler) *Routes {
	// handlers.Handler already implements server.RouteRegistrar via RegisterRoutes
	return New(h)
}
