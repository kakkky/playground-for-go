package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/kakkky/hotwire-go/turbo"

	"github.com/kakkky/playground-for-go/domain"
	"github.com/kakkky/playground-for-go/presentation/view/partials"
	"github.com/kakkky/playground-for-go/usecase"
)

// Form URL encoding can inflate the body up to 3x, so allow more headroom than the source limit
const maxFormBytes = 4 * domain.MaxSourceBytes

type PostRunHandler struct {
	runUsecase *usecase.RunUsecase
}

func NewPostRunHandler(runUsecase *usecase.RunUsecase) *PostRunHandler {
	return &PostRunHandler{runUsecase: runUsecase}
}

func (h *PostRunHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var out usecase.RunUsecaseOutput
	code, err := parseCode(rw, r)
	if err == nil {
		out, err = h.runUsecase.Exec(ctx, usecase.RunUsecaseInput{Code: code})
	}

	var vm partials.OutputViewModel
	switch {
	case err == nil:
		vm = partials.OutputViewModel{Stdout: out.Stdout, Stderr: out.Stderr, Status: exitStatus(out.ExitCode)}
	case errors.Is(err, domain.ErrRunTimeout):
		vm = timeoutOutput(out)
	case errors.Is(err, domain.ErrMachineStopped):
		vm = machineStoppedOutput(out)
	default:
		vm = outputFromError(ctx, err)
	}

	turbo.StreamHeader(rw)
	// templ writes nothing once ctx is done, so detach cancellation to still return results cut off by shutdown or cancellation
	_ = partials.OutputStreamUpdate(vm).Render(context.WithoutCancel(ctx), rw)
}

func parseCode(rw http.ResponseWriter, r *http.Request) (string, error) {
	r.Body = http.MaxBytesReader(rw, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		return "", domain.ErrSourceTooLarge
	}
	return r.PostFormValue("code"), nil
}
