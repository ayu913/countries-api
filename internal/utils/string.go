package utils

import "strings"

// NormalizeName trims and lower-cases a name for consistent cache keys and lookups.
func NormalizeName(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// CacheKey returns a canonical cache key for a country name.
func CacheKey(name string) string {
	return "country:search:" + NormalizeName(name)
}
