// Package testdb gives tests an isolated PostgreSQL schema.
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// URL creates an empty schema, registers its cleanup on t and returns
// TEST_DATABASE_URL with search_path set to it, plus the schema name. It skips
// when the variable is unset and fails when it is unset in CI.
func URL(t testing.TB) (isolatedURL, schema string) {
	t.Helper()
	baseURL := os.Getenv("TEST_DATABASE_URL")
	if baseURL == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL is required in CI")
		}
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, baseURL)
	require.NoError(t, err)
	t.Cleanup(admin.Close)
	schema = RandomName(t)
	_, err = admin.Exec(ctx, `CREATE SCHEMA `+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, dropErr := admin.Exec(ctx, `DROP SCHEMA `+schema+` CASCADE`)
		assert.NoError(t, dropErr)
	})
	return withSearchPath(t, baseURL, schema), schema
}

// RandomName returns a unique lowercase identifier for test objects.
func RandomName(t testing.TB) string {
	t.Helper()
	var suffix [8]byte
	_, err := rand.Read(suffix[:])
	require.NoError(t, err)
	return "test_" + hex.EncodeToString(suffix[:])
}

func withSearchPath(t testing.TB, rawURL, schema string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	require.NoError(t, err)
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}
