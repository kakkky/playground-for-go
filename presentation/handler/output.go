package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
	"github.com/kakkky/playground-for-go-with-golinux/presentation/view/partials"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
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
	case errors.Is(err, domain.ErrSourceTooLarge):
		return partials.OutputViewModel{Stderr: fmt.Sprintf("source is too large (max %d KiB)", domain.MaxSourceBytes>>10)}
	case errors.Is(err, domain.ErrRunTimeout), errors.Is(err, context.DeadlineExceeded):
		return partials.OutputViewModel{Stderr: "timeout running program"}
	case errors.Is(err, domain.ErrOutputLimit):
		return partials.OutputViewModel{Stderr: "program output too large"}
	case errors.Is(err, usecase.ErrTooManyRuns):
		return partials.OutputViewModel{Stderr: "server is busy, please try again later"}
	case errors.Is(err, context.Canceled):
		// It was merely cut off by server shutdown or request cancellation, so don't log it as a failure
		return partials.OutputViewModel{Stderr: "program canceled"}
	}
	slog.ErrorContext(ctx, "unexpected error", "error", err)
	return partials.OutputViewModel{Stderr: "internal error"}
}

func exitStatus(code int) string {
	if code == 0 {
		return "\nProgram exited."
	}
	return fmt.Sprintf("\nProgram exited: status %d.", code)
}
