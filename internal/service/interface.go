package service

import (
	"context"

	"github.com/adsremedy/countries-api/internal/models"
)

// Service defines the service-layer contract used by transport layers.
type Service interface {
	Search(ctx context.Context, name string) (*models.Country, error)
}
