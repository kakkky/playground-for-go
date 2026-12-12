package sandbox

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"time"

	linux "github.com/goccy/go-linux"

	"github.com/kakkky/playground-for-go/domain"
)

const (
	guestDir     = "/tmp"
	guestExePath = guestDir + "/prog"
)

type GoLinuxSandboxConfig struct {
	MemoryBytes    uint64
	ExecTimeout    time.Duration
	MaxOutputBytes int64
}

type GoLinuxSandbox struct {
	cfg GoLinuxSandboxConfig
}

func NewGoLinuxSandbox(cfg GoLinuxSandboxConfig) *GoLinuxSandbox {
	return &GoLinuxSandbox{cfg: cfg}
}

func (s *GoLinuxSandbox) Run(ctx context.Context, exe domain.Executable) (domain.RunResult, error) {
	// Network / Mounts / Programs stay at their zero values: the guest can reach neither host files nor the network
	// CPU.JIT also stays at its zero value (off): when on, guest code is translated to host machine code and executed directly in this process, so a single bug in the JIT compiler or its verification breaks the sandbox
	vm, err := linux.New(linux.Config{
		Limits: linux.Limits{
			MemoryBytes:        s.cfg.MemoryBytes,
			ExecTimeout:        s.cfg.ExecTimeout,
			MaxExecOutputBytes: s.cfg.MaxOutputBytes,
		},
	})
	if err != nil {
		return domain.RunResult{}, err
	}
	defer func() {
		if err := vm.Close(); err != nil {
			slog.WarnContext(ctx, "failed to close vm", "error", err)
		}
	}()

	archive, err := tarExecutable(exe)
	if err != nil {
		return domain.RunResult{}, err
	}
	if err := vm.CopyTo(ctx, guestDir, archive); err != nil {
		return domain.RunResult{}, err
	}
	res, err := vm.Exec(ctx, guestExePath)
	switch {
	case errors.Is(err, linux.ErrOutputLimit):
		return domain.RunResult{}, domain.ErrOutputLimit
	case errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil:
		// The caller's ctx is still alive, so it was cut off by Limits.ExecTimeout; keep the output written before the cutoff as the official Go Playground does
		return domain.RunResult{Stdout: res.Stdout, Stderr: res.Stderr}, domain.ErrRunTimeout
	case err != nil:
		return domain.RunResult{}, err
	}
	return domain.RunResult{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: res.ExitCode}, nil
}

func tarExecutable(exe domain.Executable) (*bytes.Buffer, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	if err := tw.WriteHeader(&tar.Header{Name: "prog", Mode: 0o755, Size: int64(len(exe))}); err != nil {
		return nil, err
	}
	if _, err := tw.Write(exe); err != nil {
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return &buf, nil
}
