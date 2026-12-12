package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/kakkky/scope"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
)

const runTimeout = 30 * time.Second

var ErrTooManyRuns = errors.New("too many programs running")

type RunUsecase struct {
	compiler domain.Compiler
	sandbox  domain.Sandbox
	runSlots chan struct{}
}

func (us *UseCase) NewRunUsecase() *RunUsecase {
	return &RunUsecase{compiler: us.compiler, sandbox: us.sandbox, runSlots: us.runSlots}
}

type RunUsecaseInput struct {
	Code string
}

type RunUsecaseOutput struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

func (us *RunUsecase) Exec(ctx context.Context, input RunUsecaseInput) (RunUsecaseOutput, error) {
	src, err := domain.NewSource(input.Code)
	if err != nil {
		return RunUsecaseOutput{}, err
	}

	// Waiting only piles up function execution time, so reject immediately when no slot is free
	select {
	case us.runSlots <- struct{}{}:
		defer func() { <-us.runSlots }()
	default:
		return RunUsecaseOutput{}, ErrTooManyRuns
	}

	var future scope.Future[RunUsecaseOutput]
	err = scope.Run(ctx, func(s *scope.Scope) error {
		// Running it in a goroutine rather than the body recovers panics from the compiler or go-linux as errors
		future = s.GoFuture(func(ctx context.Context) (RunUsecaseOutput, error) {
			return us.compileAndRun(ctx, src)
		})
		return nil
	}, scope.WithTimeout(runTimeout))
	if err != nil {
		return RunUsecaseOutput{}, err
	}
	return future.Wait()
}

func (us *RunUsecase) compileAndRun(ctx context.Context, src domain.Source) (RunUsecaseOutput, error) {
	exe, err := us.compiler.Compile(ctx, src)
	if err != nil {
		return RunUsecaseOutput{}, err
	}
	res, err := us.sandbox.Run(ctx, exe)
	if err != nil {
		return RunUsecaseOutput{}, err
	}
	return RunUsecaseOutput{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: res.ExitCode}, nil
}
