package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/adsremedy/countries-api/internal/cache"
	clientpkg "github.com/adsremedy/countries-api/internal/client"
	"github.com/adsremedy/countries-api/internal/models"
	"github.com/adsremedy/countries-api/internal/utils"
)

var ErrNotFound = errors.New("country not found")

type CountryService struct {
	client clientpkg.Searcher
	cache  cache.Cache
}

func NewCountryService(c clientpkg.Searcher, cache cache.Cache) *CountryService {
	return &CountryService{client: c, cache: cache}
}

// Search looks up a country by name using cache-first strategy.
func (s *CountryService) Search(ctx context.Context, name string) (*models.Country, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name required")
	}

	key := utils.CacheKey(name)
	if v, ok := s.cache.Get(key); ok {
		if c, ok := v.(*models.Country); ok {
			return c, nil
		}
	}

	// call 3rd party with a short timeout derived from ctx
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	res, err := s.client.SearchByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("fetch: %w", err)
	}
	if len(res) == 0 {
		return nil, ErrNotFound
	}

	mapped := mapToCountry(res[0])
	s.cache.Set(key, mapped)
	return mapped, nil
}

func mapToCountry(r *models.RestCountry) *models.Country {
	c := &models.Country{Population: r.Population}
	if r.Name.Common != "" {
		c.Name = r.Name.Common
	}
	if len(r.Capital) > 0 {
		c.Capital = r.Capital[0]
	}
	// pick first currency symbol or code
	for code, cur := range r.Currencies {
		if cur.Symbol != "" {
			c.Currency = cur.Symbol
			break
		}
		c.Currency = code
	}
	return c
}
