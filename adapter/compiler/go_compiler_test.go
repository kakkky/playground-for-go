package compiler_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kakkky/playground-for-go-with-golinux/adapter/compiler"
	"github.com/kakkky/playground-for-go-with-golinux/domain"
)

func TestGoCompiler_Compile(t *testing.T) {
	t.Parallel()
	goBin, err := exec.LookPath("go")
	require.NoError(t, err)
	wd, err := os.Getwd()
	require.NoError(t, err)
	relGoBin, err := filepath.Rel(wd, goBin)
	require.NoError(t, err)

	tests := []struct {
		name           string
		goBin          string
		code           string
		wantCompileErr []string
	}{
		{
			name:  "success: builds a linux/arm64 ELF executable",
			goBin: "go",
			code:  "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hi\") }\n",
		},
		{
			name:  "success: resolves a relative go path from the working directory",
			goBin: relGoBin,
			code:  "package main\n\nfunc main() {}\n",
		},
		{
			name:           "error: type error is reported with prog.go position",
			goBin:          "go",
			code:           "package main\n\nfunc main() { undefinedFunc() }\n",
			wantCompileErr: []string{"./prog.go:3:15", "undefined: undefinedFunc"},
		},
		{
			name:           "error: third-party import is not fetched",
			goBin:          "go",
			code:           "package main\n\nimport _ \"github.com/example/nope\"\n\nfunc main() {}\n",
			wantCompileErr: []string{"github.com/example/nope"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src, err := domain.NewSource(tt.code)
			require.NoError(t, err)

			got, err := compiler.NewGoCompiler(tt.goBin).Compile(t.Context(), src)
			if tt.wantCompileErr != nil {
				var ce *domain.CompileError
				require.ErrorAs(t, err, &ce)
				for _, w := range tt.wantCompileErr {
					assert.Contains(t, ce.Output, w)
				}
				return
			}
			require.NoError(t, err)
			// ELF header: e_machine (offset 18) is 0xB7 = EM_AARCH64
			require.True(t, bytes.HasPrefix(got, []byte("\x7fELF")))
			assert.Equal(t, byte(0xB7), got[18])
		})
	}
}

func TestGoCompiler_Version(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		goBin   string
		want    string
		wantErr bool
	}{
		{name: "success: returns the toolchain version", goBin: "go", want: runtime.Version()},
		{name: "error: missing toolchain", goBin: "/nonexistent/go", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := compiler.NewGoCompiler(tt.goBin).Version(t.Context())
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
