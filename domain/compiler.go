package domain

import "context"

//go:generate mockgen -source=$GOFILE -destination=../pkg/testhelper/mock/mock_compiler.go -package=mock

type Executable []byte

type CompileError struct {
	Output string
}

func (e *CompileError) Error() string { return e.Output }

type Compiler interface {
	Compile(ctx context.Context, src Source) (Executable, error)
	Version(ctx context.Context) (string, error)
}
