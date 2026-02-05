package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/adsremedy/countries-api/internal/models"
)

// RestCountriesClient calls the restcountries API.
type RestCountriesClient struct {
	client *http.Client
	// BaseURL is exported so tests can override the endpoint.
	BaseURL string
}

// Searcher is the interface used by the service layer. Exported so it can be mocked.
type Searcher interface {
	SearchByName(ctx context.Context, name string) ([]*models.RestCountry, error)
}

// NewRestCountriesClient creates a client with the given timeout.
func NewRestCountriesClient(timeout time.Duration) *RestCountriesClient {
	return &RestCountriesClient{
		client:  &http.Client{Timeout: timeout},
		BaseURL: "https://restcountries.com/v3.1",
	}
}

// SearchByName queries restcountries and returns mapped models.
func (r *RestCountriesClient) SearchByName(ctx context.Context, name string) ([]*models.RestCountry, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/name/%s", r.BaseURL, name), nil)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	q.Set("fullText", "false")
	req.URL.RawQuery = q.Encode()

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("restcountries: status %d", resp.StatusCode)
	}

	var out []*models.RestCountry
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}
