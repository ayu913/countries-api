package routes_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"

	"github.com/adsremedy/countries-api/internal/cache"
	clientpkg "github.com/adsremedy/countries-api/internal/client"
	"github.com/adsremedy/countries-api/internal/handlers"
	"github.com/adsremedy/countries-api/internal/routes"
	servicepkg "github.com/adsremedy/countries-api/internal/service"
)

func TestRoutes_Register_AllowsHandlerEndpoint(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"name":{"common":"X"},"capital":["C"],"population":1,"currencies":{"X":{"symbol":"$"}}}]`))
	}))
	defer h.Close()

	client := clientpkg.NewRestCountriesClient(2e9)
	client.BaseURL = h.URL
	appSvc := servicepkg.NewCountryService(client, cache.NewInMemory())
	handler := handlers.NewHandler(appSvc)
	r := routes.NewWithHandler(handler)

	app := fiber.New()
	r.RegisterRoutes(app)

	req := httptest.NewRequest(http.MethodGet, "/api/countries/search?name=x", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
}
