package handler

import (
	"context"
	"net/http"

	"github.com/kakkky/hotwire-go/turbo"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
	"github.com/kakkky/playground-for-go-with-golinux/presentation/view/partials"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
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

	var vm partials.OutputViewModel
	code, err := parseCode(rw, r)
	if err == nil {
		var out usecase.RunUsecaseOutput
		out, err = h.runUsecase.Exec(ctx, usecase.RunUsecaseInput{Code: code})
		vm = partials.OutputViewModel{Stdout: out.Stdout, Stderr: out.Stderr, Status: exitStatus(out.ExitCode)}
	}
	if err != nil {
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
