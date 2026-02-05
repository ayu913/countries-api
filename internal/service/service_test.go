package service_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adsremedy/countries-api/internal/cache"
	clientpkg "github.com/adsremedy/countries-api/internal/client"
	"github.com/adsremedy/countries-api/internal/models"
	servicepkg "github.com/adsremedy/countries-api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCountryService_CacheHit(t *testing.T) {
	c := cache.NewInMemory()
	expected := &models.Country{Name: "X", Capital: "Y", Currency: "Z", Population: 1}
	c.Set("country:search:x", expected)

	// client won't be called; provide a real client but it shouldn't be used
	client := clientpkg.NewRestCountriesClient(1e9)
	svc := servicepkg.NewCountryService(client, c)
	res, err := svc.Search(context.Background(), "x")
	require.NoError(t, err)
	require.Equal(t, expected, res)
}

func TestCountryService_CacheMiss_Fetches(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"name":{"common":"B"},"capital":["Cap"],"population":10,"currencies":{"BBB":{"symbol":"B$"}}}]`))
	}))
	defer h.Close()

	client := clientpkg.NewRestCountriesClient(2e9)
	client.BaseURL = h.URL
	c := cache.NewInMemory()
	svc := servicepkg.NewCountryService(client, c)
	res, err := svc.Search(context.Background(), "b")
	require.NoError(t, err)
	require.Equal(t, "B", res.Name)
	// ensure cached
	v, ok := c.Get("country:search:b")
	require.True(t, ok)
	require.IsType(t, &models.Country{}, v)
}

func TestCountryService_BadName(t *testing.T) {
	client := clientpkg.NewRestCountriesClient(1e9)
	svc := servicepkg.NewCountryService(client, cache.NewInMemory())
	_, err := svc.Search(context.Background(), "  ")
	require.Error(t, err)
}

func TestCountryService_ClientError(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("error"))
	}))
	defer h.Close()

	client := clientpkg.NewRestCountriesClient(2e9)
	client.BaseURL = h.URL
	svc := servicepkg.NewCountryService(client, cache.NewInMemory())
	_, err := svc.Search(context.Background(), "error")
	require.Error(t, err)
	require.Contains(t, err.Error(), "fetch:")
}

func TestCountryService_NoResults(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[]`))
	}))
	defer h.Close()

	client := clientpkg.NewRestCountriesClient(2e9)
	client.BaseURL = h.URL
	svc := servicepkg.NewCountryService(client, cache.NewInMemory())
	_, err := svc.Search(context.Background(), "notfound")
	require.Error(t, err)
	require.Equal(t, servicepkg.ErrNotFound, err)
}
