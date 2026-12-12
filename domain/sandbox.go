package domain

import (
	"context"
	"errors"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source=$GOFILE -destination=../pkg/testhelper/mock/mock_sandbox.go -package=mock

var (
	ErrRunTimeout  = errors.New("timeout running program")
	ErrOutputLimit = errors.New("program output too large")
	// The program brought the whole guest machine down, e.g. through a kernel panic
	ErrMachineStopped = errors.New("machine stopped")
)

type RunResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type Sandbox interface {
	Run(ctx context.Context, exe Executable) (RunResult, error)
}
