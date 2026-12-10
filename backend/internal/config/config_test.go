package config

import (
	"os"
	"testing"
)

const defaultDatabaseURL = "postgres://pavos:pavos_local_dev@localhost:5432/pavos_invoice?sslmode=disable"

func TestLoad(t *testing.T) {
	defaults := Config{Port: "8080", Env: "development", DatabaseURL: defaultDatabaseURL}

	tests := []struct {
		name string
		env  map[string]string
		want Config
	}{
		{
			name: "uses defaults when nothing is set",
			want: defaults,
		},
		{
			name: "environment overrides every default",
			env: map[string]string{
				"PORT":         "9000",
				"APP_ENV":      "production",
				"DATABASE_URL": "postgres://example/db",
			},
			want: Config{Port: "9000", Env: "production", DatabaseURL: "postgres://example/db"},
		},
		{
			name: "a variable set to empty is not replaced by the default",
			env:  map[string]string{"PORT": ""},
			want: Config{Port: "", Env: "development", DatabaseURL: defaultDatabaseURL},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"PORT", "APP_ENV", "DATABASE_URL"} {
				t.Setenv(key, "") // registers restoring the original value
				os.Unsetenv(key)
			}
			for key, value := range tt.env {
				t.Setenv(key, value)
			}

			if got := Load(); got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
