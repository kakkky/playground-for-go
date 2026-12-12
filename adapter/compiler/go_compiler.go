package compiler

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
)

type GoCompiler struct {
	goBin string
}

func NewGoCompiler(goBin string) *GoCompiler {
	// exec.Cmd resolves relative paths against Dir (the temporary build directory), so make it absolute relative to the working directory at startup
	if strings.ContainsRune(goBin, filepath.Separator) {
		if abs, err := filepath.Abs(goBin); err == nil {
			goBin = abs
		}
	}
	return &GoCompiler{goBin: goBin}
}

func (c *GoCompiler) Compile(ctx context.Context, src domain.Source) (domain.Executable, error) {
	dir, err := os.MkdirTemp("", "goplay-build-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			slog.WarnContext(ctx, "failed to remove build dir", "dir", dir, "error", err)
		}
	}()

	if err := os.WriteFile(filepath.Join(dir, "prog.go"), []byte(src.String()), 0o600); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, c.goBin, "build", "-o", "prog", "prog.go")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		// The guest is always linux/arm64; don't depend on the host OS / CPU
		"GOOS=linux",
		"GOARCH=arm64",
		"CGO_ENABLED=0",
		// The build runs outside the sandbox, so don't let module downloads or toolchain switching reach the network
		"GOPROXY=off",
		"GOTOOLCHAIN=local",
		"GOFLAGS=-buildvcs=false",
	)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, &domain.CompileError{Output: output.String()}
		}
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, "prog"))
}

func (c *GoCompiler) Version(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, c.goBin, "env", "GOVERSION")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
