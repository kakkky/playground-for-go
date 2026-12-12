package domain

import "context"

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source=$GOFILE -destination=../pkg/testhelper/mock/mock_compiler.go -package=mock

type Executable []byte

type CompileError struct {
	Output string
}

func (e *CompileError) Error() string { return e.Output }

type Compiler interface {
	Compile(ctx context.Context, src Source) (Executable, error)
	Version(ctx context.Context) (string, error)
}
