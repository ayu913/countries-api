package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	clientpkg "github.com/adsremedy/countries-api/internal/client"
	"github.com/stretchr/testify/require"
)

func TestRestCountriesClient_SearchByName_OK(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"name":{"common":"Narnia"},"capital":["Cair Paravel"],"population":42,"currencies":{"NAR":{"symbol":"N$","name":"Narnian"}}}]`))
	}))
	defer h.Close()

	c := clientpkg.NewRestCountriesClient(2 * time.Second)
	c.BaseURL = h.URL // override for test

	ctx := context.Background()
	res, err := c.SearchByName(ctx, "narnia")
	require.NoError(t, err)
	require.Len(t, res, 1)
	require.Equal(t, int64(42), res[0].Population)
}

func TestRestCountriesClient_BadJSON(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{invalid json}`))
	}))
	defer h.Close()

	c := clientpkg.NewRestCountriesClient(2 * time.Second)
	c.BaseURL = h.URL

	ctx := context.Background()
	_, err := c.SearchByName(ctx, "bad")
	require.Error(t, err)
}

func TestRestCountriesClient_HTTP500(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`error`))
	}))
	defer h.Close()

	c := clientpkg.NewRestCountriesClient(2 * time.Second)
	c.BaseURL = h.URL

	ctx := context.Background()
	_, err := c.SearchByName(ctx, "error")
	require.Error(t, err)
}

func TestRestCountriesClient_InvalidURL(t *testing.T) {
	c := clientpkg.NewRestCountriesClient(2 * time.Second)
	c.BaseURL = "http://[invalid:url"

	ctx := context.Background()
	_, err := c.SearchByName(ctx, "test")
	require.Error(t, err)
}

func TestRestCountriesClient_Timeout(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[]`))
	}))
	defer h.Close()

	c := clientpkg.NewRestCountriesClient(10 * time.Millisecond)
	c.BaseURL = h.URL

	ctx := context.Background()
	_, err := c.SearchByName(ctx, "x")
	require.Error(t, err)
}
