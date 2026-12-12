package handler

import (
	"net/http"

	"github.com/kakkky/hotwire-go/turbo"

	"github.com/kakkky/playground-for-go-with-golinux/presentation/view/partials"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

type PostFormatHandler struct {
	formatUsecase *usecase.FormatUsecase
}

func NewPostFormatHandler(formatUsecase *usecase.FormatUsecase) *PostFormatHandler {
	return &PostFormatHandler{formatUsecase: formatUsecase}
}

func (h *PostFormatHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	code, err := parseCode(rw, r)
	var out usecase.FormatUsecaseOutput
	if err == nil {
		out, err = h.formatUsecase.Exec(ctx, usecase.FormatUsecaseInput{Code: code})
	}

	turbo.StreamHeader(rw)
	if err != nil {
		_ = partials.OutputStreamUpdate(outputFromError(ctx, err)).Render(ctx, rw)
		return
	}
	_ = partials.EditorStreamReplace(out.Code).Render(ctx, rw)
	_ = partials.OutputStreamUpdate(partials.OutputViewModel{}).Render(ctx, rw)
}
