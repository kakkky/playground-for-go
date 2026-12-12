package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
)

func TestNewSource(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		code    string
		wantErr error
	}{
		{name: "success: keeps the code as is", code: "package main\n", wantErr: nil},
		{name: "success: accepts the maximum size", code: strings.Repeat("a", domain.MaxSourceBytes), wantErr: nil},
		{name: "error: empty code", code: "", wantErr: domain.ErrEmptySource},
		{name: "error: whitespace only", code: " \n\t", wantErr: domain.ErrEmptySource},
		{name: "error: exceeds the maximum size", code: strings.Repeat("a", domain.MaxSourceBytes+1), wantErr: domain.ErrSourceTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := domain.NewSource(tt.code)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.code, got.String())
		})
	}
}

func TestSource_Format(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		code    string
		want    string
		wantErr string
	}{
		{
			name: "success: formats the code",
			code: "package main\nfunc main(){\nprintln(1)}\n",
			want: "package main\n\nfunc main() {\n\tprintln(1)\n}\n",
		},
		{
			name:    "error: syntax error is reported with prog.go position",
			code:    "package main\nfunc main( {\n",
			wantErr: "prog.go:2:",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src, err := domain.NewSource(tt.code)
			require.NoError(t, err)

			got, err := src.Format()
			if tt.wantErr != "" {
				var fe *domain.FormatError
				require.ErrorAs(t, err, &fe)
				assert.Contains(t, fe.Message, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.String())
		})
	}
}
