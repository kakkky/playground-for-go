package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/kakkky/scope"

	"github.com/kakkky/playground-for-go/domain"
	"github.com/kakkky/playground-for-go/pkg/testhelper/mock"
)

func TestRunUsecase_Exec(t *testing.T) {
	t.Parallel()
	const code = "package main\n\nfunc main() {}\n"
	exe := domain.Executable("ELF")
	errSandbox := errors.New("sandbox broken")
	compileErr := &domain.CompileError{Output: "./prog.go:1:1: oops"}

	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name    string
		ctx     context.Context
		input   RunUsecaseInput
		mock    func(c *mock.MockCompiler, s *mock.MockSandbox)
		want    RunUsecaseOutput
		wantErr error
	}{
		{
			name:  "success: returns the program output",
			input: RunUsecaseInput{Code: code},
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{Stdout: "hi\n", Stderr: "warn\n", ExitCode: 0}, nil)
			},
			want: RunUsecaseOutput{Stdout: "hi\n", Stderr: "warn\n", ExitCode: 0},
		},
		{
			name:  "success: non-zero exit code is not an error",
			input: RunUsecaseInput{Code: code},
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{ExitCode: 2}, nil)
			},
			want: RunUsecaseOutput{ExitCode: 2},
		},
		{
			name:    "error: empty code does not reach the compiler",
			input:   RunUsecaseInput{Code: ""},
			mock:    func(c *mock.MockCompiler, s *mock.MockSandbox) {},
			wantErr: domain.ErrEmptySource,
		},
		{
			name:  "error: compile error does not reach the sandbox",
			input: RunUsecaseInput{Code: code},
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(nil, compileErr)
			},
			wantErr: compileErr,
		},
		{
			name:  "error: sandbox error is returned",
			input: RunUsecaseInput{Code: code},
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{}, errSandbox)
			},
			wantErr: errSandbox,
		},
		{
			name:  "error: timeout returns the output written until then",
			input: RunUsecaseInput{Code: code},
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{Stdout: "partial\n"}, domain.ErrRunTimeout)
			},
			want:    RunUsecaseOutput{Stdout: "partial\n"},
			wantErr: domain.ErrRunTimeout,
		},
		{
			name:  "error: canceled request stops the run",
			ctx:   canceled,
			input: RunUsecaseInput{Code: code},
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ domain.Source) (domain.Executable, error) {
					return nil, ctx.Err()
				})
			},
			wantErr: context.Canceled,
		},
		{
			name:  "error: panic in the sandbox is returned as an error",
			input: RunUsecaseInput{Code: code},
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).DoAndReturn(func(context.Context, domain.Executable) (domain.RunResult, error) {
					panic("kernel bug")
				})
			},
			wantErr: scope.ErrPanicRecovered,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			c := mock.NewMockCompiler(ctrl)
			s := mock.NewMockSandbox(ctrl)
			tt.mock(c, s)
			ctx := tt.ctx
			if ctx == nil {
				ctx = t.Context()
			}

			got, err := NewUseCase(c, s).NewRunUsecase().Exec(ctx, tt.input)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
