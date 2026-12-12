package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/kakkky/playground-for-go/domain"
	"github.com/kakkky/playground-for-go/presentation/view/partials"
	"github.com/kakkky/playground-for-go/usecase"
)

// Runtime messages match the official Go Playground's output
func outputFromError(ctx context.Context, err error) partials.OutputViewModel {
	var compileErr *domain.CompileError
	var formatErr *domain.FormatError
	switch {
	case errors.As(err, &compileErr):
		return partials.OutputViewModel{Stderr: compileErr.Output, Status: "\nGo build failed."}
	case errors.As(err, &formatErr):
		return partials.OutputViewModel{Stderr: formatErr.Message}
	case errors.Is(err, domain.ErrEmptySource):
		return partials.OutputViewModel{Status: "Nothing to run."}
	case errors.Is(err, domain.ErrExecutableTooLarge):
		return partials.OutputViewModel{Stderr: fmt.Sprintf("executable is too large (max %d MiB)", domain.MaxExecutableBytes>>20), Status: "\nGo build failed."}
	case errors.Is(err, domain.ErrSourceTooLarge):
		return partials.OutputViewModel{Stderr: fmt.Sprintf("source is too large (max %d KiB)", domain.MaxSourceBytes>>10)}
	// The official Go Playground's UI shows every error from the backend as a build failure
	case errors.Is(err, context.DeadlineExceeded):
		return partials.OutputViewModel{Stderr: "timeout running program", Status: "\nGo build failed."}
	case errors.Is(err, domain.ErrOutputLimit):
		return partials.OutputViewModel{Stderr: "Output too large", Status: "\nGo build failed."}
	case errors.Is(err, context.Canceled):
		// It was merely cut off by server shutdown or request cancellation, so don't log it as a failure
		return partials.OutputViewModel{Stderr: "program canceled"}
	}
	slog.ErrorContext(ctx, "unexpected error", "error", err)
	// What the official Go Playground's UI shows when the server answers with an error
	return partials.OutputViewModel{Stderr: "Error communicating with remote server.", Status: "\nProgram exited."}
}

// The official Go Playground prints the timeout first, then the output written before it, then the exit status
func timeoutOutput(out usecase.RunUsecaseOutput) partials.OutputViewModel {
	return partials.OutputViewModel{Notice: "timeout running program\n", Stdout: out.Stdout, Stderr: out.Stderr, Status: exitStatus(out.ExitCode)}
}

func machineStoppedOutput(out usecase.RunUsecaseOutput) partials.OutputViewModel {
	return partials.OutputViewModel{Stdout: out.Stdout, Stderr: out.Stderr, Status: "\nProgram exited: the machine stopped."}
}

func exitStatus(code int) string {
	if code == 0 {
		return "\nProgram exited."
	}
	return fmt.Sprintf("\nProgram exited: status %d.", code)
}
