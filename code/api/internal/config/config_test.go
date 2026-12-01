package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	for _, tt := range []struct {
		name       string
		env        map[string]string
		addr       string
		wantErrors []string
	}{
		{"defaults", map[string]string{"DATABASE_URL": "postgres://localhost/db"}, ":8000", nil},
		{"all values", map[string]string{"DATABASE_URL": "postgres://localhost/db", "ADDR": ":9000", "ADMIN_SECRET": strings.Repeat("a", 32), "STAFF_OVERRIDE_CODE": "override"}, ":9000", nil},
		{"missing database", nil, ":8000", []string{"DATABASE_URL"}},
		{"short secret", map[string]string{"DATABASE_URL": "postgres://localhost/db", "ADMIN_SECRET": strings.Repeat("a", 31)}, ":8000", []string{"ADMIN_SECRET"}},
		{"whitespace secret is set", map[string]string{"DATABASE_URL": "postgres://localhost/db", "ADMIN_SECRET": "   "}, ":8000", []string{"ADMIN_SECRET"}},
		{"joined errors", map[string]string{"ADMIN_SECRET": "short"}, ":8000", []string{"DATABASE_URL", "ADMIN_SECRET"}},
		{"secret length in bytes", map[string]string{"DATABASE_URL": "postgres://localhost/db", "ADMIN_SECRET": strings.Repeat("é", 16)}, ":8000", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(func(key string) string { return tt.env[key] })
			if cfg.Addr != tt.addr {
				t.Fatalf("Addr = %q, want %q", cfg.Addr, tt.addr)
			}
			if (err == nil) != (len(tt.wantErrors) == 0) {
				t.Fatalf("Load error = %v", err)
			}
			for _, part := range tt.wantErrors {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("Load error %q does not contain %q", err, part)
				}
			}
		})
	}
}
