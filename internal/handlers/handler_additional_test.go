package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/adsremedy/countries-api/internal/cache"
	clientpkg "github.com/adsremedy/countries-api/internal/client"
	"github.com/adsremedy/countries-api/internal/handlers"
	servicepkg "github.com/adsremedy/countries-api/internal/service"
	"github.com/gofiber/fiber/v2"
)

func TestHandler_BadRequest_MissingName(t *testing.T) {
	svc := servicepkg.NewCountryService(&clientpkg.RestCountriesClient{}, cache.NewInMemory())
	h := handlers.NewHandler(svc)
	app := fiber.New()
	app.Get("/api/countries/search", h.SearchCountry)

	req := httptest.NewRequest(http.MethodGet, "/api/countries/search", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandler_NotFound(t *testing.T) {
	// server returns empty array -> service returns ErrNotFound -> handler 404
	hsrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[]`))
	}))
	defer hsrv.Close()

	client := clientpkg.NewRestCountriesClient(1e9)
	client.BaseURL = hsrv.URL
	app := newAppForTest(client, cache.NewInMemory())

	req := httptest.NewRequest(http.MethodGet, "/api/countries/search?name=missing", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandler_InternalServerError(t *testing.T) {
	hsrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer hsrv.Close()

	client := clientpkg.NewRestCountriesClient(1e9)
	client.BaseURL = hsrv.URL
	app := newAppForTest(client, cache.NewInMemory())

	req := httptest.NewRequest(http.MethodGet, "/api/countries/search?name=err", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}
