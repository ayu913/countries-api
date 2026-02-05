package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"

	"github.com/adsremedy/countries-api/internal/cache"
	clientpkg "github.com/adsremedy/countries-api/internal/client"
	"github.com/adsremedy/countries-api/internal/constants"
	"github.com/adsremedy/countries-api/internal/handlers"
	"github.com/adsremedy/countries-api/internal/models"
	servicepkg "github.com/adsremedy/countries-api/internal/service"
)

type fakeSearcher struct{}

func (f *fakeSearcher) SearchByName(ctx context.Context, name string) ([]*models.RestCountry, error) {
	rc := models.RestCountry{}
	rc.Name.Common = "C"
	rc.Capital = []string{"c"}
	rc.Population = 1
	rc.Currencies = map[string]models.RestCountryCurrency{"C": {Symbol: "C$"}}
	return []*models.RestCountry{&rc}, nil
}

// accepts any type that implements the searcher contract used by the service
func newAppForTest(client interface {
	SearchByName(context.Context, string) ([]*models.RestCountry, error)
}, c *cache.InMemory) *fiber.App {
	svc := servicepkg.NewCountryService(client, c)
	h := handlers.NewHandler(svc)
	app := fiber.New()
	h.RegisterRoutes(app)
	return app
}

func TestHandler_SearchCountry_OK(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"name":{"common":"Testland"},"capital":["T"],"population":1,"currencies":{"TST":{"symbol":"T$"}}}]`))
	}))
	defer h.Close()

	client := clientpkg.NewRestCountriesClient(2e9)
	client.BaseURL = h.URL
	app := newAppForTest(client, cache.NewInMemory())

	req := httptest.NewRequest(http.MethodGet, constants.APIBase+constants.CountriesBase+constants.CountriesSearch+"?"+constants.QueryParamName+"=testland", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHandler_ConcurrentRequests_Race(t *testing.T) {
	app := newAppForTest(&fakeSearcher{}, cache.NewInMemory())

	wg := sync.WaitGroup{}
	n := 200
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/api/countries/search?name=c", nil)
			resp, err := app.Test(req)
			if err == nil {
				resp.Body.Close()
			}
		}()
	}
	wg.Wait()
}
