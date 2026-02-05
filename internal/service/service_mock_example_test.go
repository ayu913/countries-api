package service_test

import (
	"context"
	"testing"

	"github.com/adsremedy/countries-api/internal/models"
	mocks "github.com/adsremedy/countries-api/internal/service/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestServiceMock_Example(t *testing.T) {
	m := &mocks.Service{}
	m.On("Search", mock.Anything, "x").Return(&models.Country{Name: "X"}, nil)

	res, err := m.Search(context.Background(), "x")
	require.NoError(t, err)
	require.Equal(t, "X", res.Name)
	m.AssertExpectations(t)
}
