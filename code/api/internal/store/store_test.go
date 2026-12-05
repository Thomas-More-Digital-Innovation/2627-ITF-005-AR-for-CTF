package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/api"
	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/migrations"
)

func testDatabaseURL(t *testing.T) string {
	t.Helper()
	value := os.Getenv("TEST_DATABASE_URL")
	if value == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL is required in CI")
		}
		t.Skip("TEST_DATABASE_URL is unset")
	}
	return value
}

func schemaName(t *testing.T) string {
	t.Helper()
	var suffix [8]byte
	_, err := rand.Read(suffix[:])
	require.NoError(t, err)
	return "test_" + hex.EncodeToString(suffix[:])
}

func withSearchPath(t *testing.T, rawURL, schema string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	require.NoError(t, err)
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func testPool(t *testing.T) (*pgxpool.Pool, *pgxpool.Pool, string) {
	t.Helper()
	ctx := context.Background()
	baseURL := testDatabaseURL(t)
	admin, err := pgxpool.New(ctx, baseURL)
	require.NoError(t, err)
	t.Cleanup(admin.Close)
	schema := schemaName(t)
	_, err = admin.Exec(ctx, `CREATE SCHEMA `+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, dropErr := admin.Exec(ctx, `DROP SCHEMA `+schema+` CASCADE`)
		assert.NoError(t, dropErr)
	})
	isolatedURL := withSearchPath(t, baseURL, schema)
	conn, err := sql.Open("pgx", isolatedURL)
	require.NoError(t, err)
	require.NoError(t, migrations.Up(ctx, conn))
	var before int
	require.NoError(t, conn.QueryRowContext(ctx, `SELECT count(*) FROM goose_db_version`).Scan(&before))
	require.NoError(t, migrations.Up(ctx, conn))
	var after int
	require.NoError(t, conn.QueryRowContext(ctx, `SELECT count(*) FROM goose_db_version`).Scan(&after))
	assert.Equal(t, before, after)
	require.NoError(t, conn.Close())
	pool, err := pgxpool.New(ctx, isolatedURL)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool, admin, schema
}

func input(question string) api.BoothInput {
	return api.BoothInput{
		Question: question, AcceptedAnswers: []string{"yes"},
		Flag: "CTF{yes}", Presentation: "flag",
	}
}

func TestStoreCreateAndUpdate(t *testing.T) {
	pool, _, _ := testPool(t)
	ctx := context.Background()
	store := New(pool)
	created, err := store.CreateBooth(ctx, "token_one", input("First?"))
	require.NoError(t, err)
	sum := sha256.Sum256([]byte("token_one"))
	assert.Equal(t, hex.EncodeToString(sum[:]), created.TokenHash)
	assert.Equal(t, []string{"yes"}, created.AcceptedAnswers)
	updatedInput := api.BoothInput{
		Question: "Changed?", AcceptedAnswers: []string{"no", "never"},
		Flag: "CTF{no}", Presentation: "marker",
	}
	updated, err := store.UpdateBooth(ctx, created.ID, updatedInput)
	require.NoError(t, err)
	assert.Equal(t, created.ID, updated.ID)
	assert.Equal(t, created.Token, updated.Token)
	assert.Equal(t, created.TokenHash, updated.TokenHash)
	assert.Equal(t, updatedInput.Question, updated.Question)
	assert.Equal(t, updatedInput.AcceptedAnswers, updated.AcceptedAnswers)
	assert.Equal(t, updatedInput.Flag, updated.Flag)
	assert.Equal(t, updatedInput.Presentation, updated.Presentation)
	var later bool
	require.NoError(t, pool.QueryRow(ctx, `SELECT updated_at > created_at FROM booths WHERE id = $1`, created.ID).Scan(&later))
	assert.True(t, later)
}

func TestStoreGetBooth(t *testing.T) {
	pool, _, _ := testPool(t)
	ctx := context.Background()
	store := New(pool)
	created, err := store.CreateBooth(ctx, "token_get", input("Get?"))
	require.NoError(t, err)
	got, err := store.GetBooth(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created, got)
	_, err = store.GetBooth(ctx, created.ID+1)
	assert.ErrorIs(t, err, api.ErrNotFound)
}

func TestStoreListOrderAndDelete(t *testing.T) {
	pool, _, _ := testPool(t)
	ctx := context.Background()
	store := New(pool)
	first, err := store.CreateBooth(ctx, "first", input("First?"))
	require.NoError(t, err)
	middle, err := store.CreateBooth(ctx, "middle", input("Middle?"))
	require.NoError(t, err)
	third, err := store.CreateBooth(ctx, "third", input("Third?"))
	require.NoError(t, err)
	require.NoError(t, store.DeleteBooth(ctx, middle.ID))
	last, err := store.CreateBooth(ctx, "last", input("Last?"))
	require.NoError(t, err)
	booths, err := store.ListBooths(ctx)
	require.NoError(t, err)
	require.Len(t, booths, 3)
	assert.Equal(t, []int64{first.ID, third.ID, last.ID}, []int64{booths[0].ID, booths[1].ID, booths[2].ID})
	assert.ErrorIs(t, store.DeleteBooth(ctx, middle.ID), api.ErrNotFound)
	_, err = store.UpdateBooth(ctx, middle.ID, input("Missing?"))
	assert.ErrorIs(t, err, api.ErrNotFound)
}

func TestStoreRejectsInvalidRows(t *testing.T) {
	pool, _, _ := testPool(t)
	ctx := context.Background()
	store := New(pool)
	_, err := store.CreateBooth(ctx, "duplicate", input("Valid?"))
	require.NoError(t, err)
	for _, tt := range []struct {
		name  string
		token string
		in    api.BoothInput
	}{
		{"blank flag", "blank_flag", api.BoothInput{Question: "Question", AcceptedAnswers: []string{"yes"}, Flag: " ", Presentation: "flag"}},
		{"empty answers", "empty_answers", api.BoothInput{Question: "Question", AcceptedAnswers: []string{}, Flag: "CTF{yes}", Presentation: "flag"}},
		{"duplicate token", "duplicate", input("Duplicate?")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, createErr := store.CreateBooth(ctx, tt.token, tt.in)
			assert.Error(t, createErr)
		})
	}
}

func TestMigrationIsolation(t *testing.T) {
	baseURL := testDatabaseURL(t)
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, baseURL)
	require.NoError(t, err)
	defer admin.Close()
	marker := schemaName(t)
	_, err = admin.Exec(ctx, `CREATE TABLE public.`+marker+` (value integer)`)
	require.NoError(t, err)
	defer func() {
		_, dropErr := admin.Exec(ctx, `DROP TABLE public.`+marker)
		assert.NoError(t, dropErr)
	}()
	var schema string
	t.Run("isolated", func(t *testing.T) {
		pool, _, name := testPool(t)
		schema = name
		var exists bool
		require.NoError(t, pool.QueryRow(ctx, `SELECT to_regclass('booths') IS NOT NULL`).Scan(&exists))
		assert.True(t, exists)
		var migrationCount int
		require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM goose_db_version WHERE is_applied AND version_id = 1`).Scan(&migrationCount))
		assert.Equal(t, 1, migrationCount)
	})
	var remaining bool
	require.NoError(t, admin.QueryRow(ctx, `SELECT to_regnamespace($1) IS NOT NULL`, schema).Scan(&remaining))
	assert.False(t, remaining)
	require.NoError(t, admin.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, "public."+marker).Scan(&remaining))
	assert.True(t, remaining)
}

var _ api.Store = (*Store)(nil)
