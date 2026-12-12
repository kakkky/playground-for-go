package sandbox_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kakkky/playground-for-go/adapter/sandbox"
	"github.com/kakkky/playground-for-go/domain"
)

func buildGuestExe(t *testing.T, code string) domain.Executable {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0o600))
	cmd := exec.Command("go", "build", "-o", "prog", "main.go")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	exe, err := os.ReadFile(filepath.Join(dir, "prog"))
	require.NoError(t, err)
	return exe
}

func TestGoLinuxSandbox_Run(t *testing.T) {
	t.Parallel()
	cfg := sandbox.GoLinuxSandboxConfig{ExecTimeout: 3 * time.Second, MaxOutputBytes: 1 << 10}

	tests := []struct {
		name    string
		code    string
		want    domain.RunResult
		wantErr error
	}{
		{
			name: "success: returns stdout and stderr",
			code: `package main
import ("fmt"; "os")
func main() { fmt.Println("Hello, 世界"); fmt.Fprintln(os.Stderr, "oops") }`,
			want: domain.RunResult{Stdout: "Hello, 世界\n", Stderr: "oops\n", ExitCode: 0},
		},
		{
			name: "success: returns non-zero exit code",
			code: `package main
import "os"
func main() { os.Exit(3) }`,
			want: domain.RunResult{ExitCode: 3},
		},
		{
			name: "success: runs on a real linux kernel",
			code: `package main
import ("fmt"; "os")
func main() { b, _ := os.ReadFile("/proc/sys/kernel/ostype"); fmt.Print(string(b)) }`,
			want: domain.RunResult{Stdout: "Linux\n"},
		},
		{
			name: "error: network is unreachable",
			code: `package main
import ("net"; "os")
func main() { if _, err := net.Dial("tcp", "1.1.1.1:80"); err != nil { os.Exit(9) } }`,
			want: domain.RunResult{ExitCode: 9},
		},
		{
			name: "success: runs as an unprivileged user",
			code: `package main
import ("fmt"; "os")
func main() { fmt.Println(os.Getuid(), os.Getgid()); fmt.Println(os.WriteFile("/etc/x", nil, 0o644)); fmt.Println(os.WriteFile("/tmp/x", nil, 0o644)) }`,
			want: domain.RunResult{Stdout: "65534 65534\nopen /etc/x: permission denied\n<nil>\n"},
		},
		{
			name: "success: reboot is not permitted",
			code: `package main
import ("fmt"; "syscall")
func main() { fmt.Println(syscall.Reboot(syscall.LINUX_REBOOT_CMD_RESTART)) }`,
			want: domain.RunResult{Stdout: "operation not permitted\n"},
		},
		{
			name: "success: sysrq cannot crash the kernel",
			code: `package main
import ("fmt"; "os")
func main() { fmt.Println(os.WriteFile("/proc/sysrq-trigger", []byte("c"), 0)) }`,
			want: domain.RunResult{Stdout: "open /proc/sysrq-trigger: permission denied\n"},
		},
		{
			name: "success: signal-killed program exits with status 255 like the official Go Playground",
			code: `package main
import "syscall"
func main() { syscall.Kill(syscall.Getpid(), syscall.SIGKILL) }`,
			want: domain.RunResult{ExitCode: 255},
		},
		{
			name: "error: endless program hits the timeout and keeps the output written until then",
			code: `package main
import "fmt"
func main() { fmt.Println("before"); for {} }`,
			want:    domain.RunResult{Stdout: "before\n"},
			wantErr: domain.ErrRunTimeout,
		},
		{
			name: "error: too much output hits the limit",
			code: `package main
import "fmt"
func main() { for { fmt.Println("spam spam spam spam") } }`,
			wantErr: domain.ErrOutputLimit,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			exe := buildGuestExe(t, tt.code)

			got, err := sandbox.NewGoLinuxSandbox(cfg).Run(t.Context(), exe)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
