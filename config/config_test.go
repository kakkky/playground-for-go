package config_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kakkky/playground-for-go-with-golinux/config"
)

func TestNewConfig(t *testing.T) {
	tests := []struct {
		name  string
		env   map[string]string
		unset []string
		want  *config.Config
	}{
		{
			name:  "success: uses defaults",
			unset: []string{"PORT", "GO_BIN"},
			want:  &config.Config{HTTPPort: "8080", GoBin: "go"},
		},
		{
			name: "success: reads environment variables",
			env:  map[string]string{"PORT": "3000", "GO_BIN": "toolchain/go/bin/go"},
			want: &config.Config{HTTPPort: "3000", GoBin: "toolchain/go/bin/go"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Setenv modifies process-wide environment variables, so it cannot be combined with t.Parallel
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			for _, k := range tt.unset {
				// An empty string still counts as set and suppresses the default, so unset the variable entirely; t.Setenv restores it after the test
				t.Setenv(k, "")
				require.NoError(t, os.Unsetenv(k))
			}

			got, err := config.NewConfig()
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
