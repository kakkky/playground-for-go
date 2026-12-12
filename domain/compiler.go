package domain

import (
	"context"
	"errors"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source=$GOFILE -destination=../pkg/testhelper/mock/mock_compiler.go -package=mock

// Initialized data is linked into the executable as is, so a one-line `var a = [1 << 30]byte{1}` yields a 1 GiB binary
const MaxExecutableBytes = 32 << 20

var ErrExecutableTooLarge = errors.New("executable is too large")

type Executable []byte

type CompileError struct {
	Output string
}

func (e *CompileError) Error() string { return e.Output }

type Compiler interface {
	Compile(ctx context.Context, src Source) (Executable, error)
	Version(ctx context.Context) (string, error)
}
