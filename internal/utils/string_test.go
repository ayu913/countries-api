package utils_test

import (
	"testing"

	"github.com/adsremedy/countries-api/internal/utils"
	"github.com/stretchr/testify/require"
)

func TestNormalizeName(t *testing.T) {
	require.Equal(t, "india", utils.NormalizeName("  India  "))
	require.Equal(t, "", utils.NormalizeName("   "))
}

func TestCacheKey(t *testing.T) {
	require.Equal(t, "country:search:india", utils.CacheKey("India"))
}
