package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/adsremedy/countries-api/internal/constants"
	"github.com/adsremedy/countries-api/internal/helpers"
	"github.com/adsremedy/countries-api/internal/service"
)

// Handler is a small transport layer that depends on the service contract.
type Handler struct {
	svc service.Service
}

// NewHandler accepts the service interface (easier to mock & test).
func NewHandler(svc service.Service) *Handler { return &Handler{svc: svc} }

// RegisterRoutes attaches all HTTP routes to the provided app.
func (h *Handler) RegisterRoutes(app *fiber.App) {
	api := app.Group(constants.APIBase)
	api.Get(constants.CountriesBase+constants.CountriesSearch, h.SearchCountry)
}

func (h *Handler) SearchCountry(c *fiber.Ctx) error {
	name := c.Query(constants.QueryParamName, "")
	if name == "" {
		return helpers.JSONError(c, http.StatusBadRequest, "name query required")
	}

	ctx, cancel := context.WithTimeout(c.Context(), 4*time.Second)
	defer cancel()

	res, err := h.svc.Search(ctx, name)
	if err != nil {
		if err == service.ErrNotFound {
			return helpers.JSONError(c, http.StatusNotFound, "not found")
		}
		return helpers.JSONError(c, http.StatusInternalServerError, err.Error())
	}
	return c.Status(http.StatusOK).JSON(res)
}
