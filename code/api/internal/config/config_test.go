package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	const db = "postgres://localhost/db"
	for _, tt := range []struct {
		name       string
		env        map[string]string
		want       Config
		wantErrors []string
	}{
		{"defaults, admin disabled", map[string]string{"DATABASE_URL": db}, Config{DatabaseURL: db, Addr: ":8000"}, nil},
		{
			"all values",
			map[string]string{"DATABASE_URL": db, "ADDR": ":9000", "ADMIN_SECRET": strings.Repeat("a", 32), "STAFF_OVERRIDE_CODE": "override"},
			Config{DatabaseURL: db, Addr: ":9000", AdminSecret: strings.Repeat("a", 32), StaffOverrideCode: "override"},
			nil,
		},
		{"secret of 32 bytes", map[string]string{"DATABASE_URL": db, "ADMIN_SECRET": strings.Repeat("é", 16)}, Config{DatabaseURL: db, Addr: ":8000", AdminSecret: strings.Repeat("é", 16)}, nil},
		{"missing database", nil, Config{Addr: ":8000"}, []string{"DATABASE_URL"}},
		{"secret of 31 bytes", map[string]string{"DATABASE_URL": db, "ADMIN_SECRET": strings.Repeat("a", 31)}, Config{DatabaseURL: db, Addr: ":8000", AdminSecret: strings.Repeat("a", 31)}, []string{"ADMIN_SECRET"}},
		{"whitespace secret is set", map[string]string{"DATABASE_URL": db, "ADMIN_SECRET": "   "}, Config{DatabaseURL: db, Addr: ":8000", AdminSecret: "   "}, []string{"ADMIN_SECRET"}},
		{"joined errors", map[string]string{"ADMIN_SECRET": "short"}, Config{Addr: ":8000", AdminSecret: "short"}, []string{"DATABASE_URL", "ADMIN_SECRET"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(func(key string) string { return tt.env[key] })
			assert.Equal(t, tt.want, cfg)
			if len(tt.wantErrors) == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			for _, part := range tt.wantErrors {
				assert.ErrorContains(t, err, part)
			}
		})
	}
}
