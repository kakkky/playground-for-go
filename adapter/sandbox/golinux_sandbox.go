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
	guestExePath = "/tmp/prog"
	guestUser    = "nobody"
	// The base system only knows root, so add the unprivileged account the program runs as
	guestPasswd = "root:x:0:0:root:/root:/bin/sh\nnobody:x:65534:65534:nobody:/tmp:/bin/false\n"
	guestGroup  = "root:x:0:\ntty:x:5:\nnogroup:x:65534:\n"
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
	// Run as an unprivileged user: as root, a single reboot(2) or write to /proc/sysrq-trigger stops the guest kernel, and every privileged syscall widens the attack surface on go-linux
	vm, err := linux.New(linux.Config{
		Process: linux.ProcessConfig{User: guestUser},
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

	archive, err := tarFiles([]guestFile{
		{path: "etc/passwd", mode: 0o644, data: []byte(guestPasswd)},
		{path: "etc/group", mode: 0o644, data: []byte(guestGroup)},
		{path: guestExePath[1:], mode: 0o755, data: exe},
	})
	if err != nil {
		return domain.RunResult{}, err
	}
	if err := vm.CopyTo(ctx, "/", archive); err != nil {
		return domain.RunResult{}, err
	}
	res, err := vm.Exec(ctx, guestExePath)
	switch {
	case errors.Is(err, linux.ErrOutputLimit):
		return domain.RunResult{}, domain.ErrOutputLimit
	case errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil:
		// The caller's ctx is still alive, so it was cut off by Limits.ExecTimeout; keep the output written before the cutoff as the official Go Playground does
		return domain.RunResult{Stdout: res.Stdout, Stderr: res.Stderr}, domain.ErrRunTimeout
	case errors.Is(err, linux.ErrStopped):
		// Even unprivileged, a kernel bug may still bring the guest down; worth noticing, though it's no server failure
		slog.WarnContext(ctx, "guest machine stopped", "error", err)
		return domain.RunResult{Stdout: res.Stdout, Stderr: res.Stderr}, domain.ErrMachineStopped
	case err != nil:
		return domain.RunResult{}, err
	}
	exitCode := res.ExitCode
	if res.Signal != 0 {
		// The official Go Playground passes the -1 of a signal-killed program to os.Exit, which Linux truncates to 255
		exitCode = 255
	}
	return domain.RunResult{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: exitCode}, nil
}

type guestFile struct {
	path string
	mode int64
	data []byte
}

func tarFiles(files []guestFile) (*bytes.Buffer, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, f := range files {
		if err := tw.WriteHeader(&tar.Header{Name: f.path, Mode: f.mode, Size: int64(len(f.data))}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return &buf, nil
}
