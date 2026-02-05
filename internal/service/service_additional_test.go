package service

import (
	"testing"

	"github.com/adsremedy/countries-api/internal/models"
	"github.com/stretchr/testify/require"
)

func Test_mapToCountry_fallbacks(t *testing.T) {
	in := &models.RestCountry{}
	in.Name.Common = "NoCap"
	in.Population = 5
	in.Currencies = map[string]models.RestCountryCurrency{"NOC": {Name: "NoCapCoin"}}
	in.Capital = nil
	out := mapToCountry(in)
	require.Equal(t, "NoCap", out.Name)
	require.Equal(t, "", out.Capital)
	require.Equal(t, "NOC", out.Currency)
}
