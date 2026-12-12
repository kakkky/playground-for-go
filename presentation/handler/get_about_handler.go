package handler

import (
	"net/http"

	"github.com/kakkky/hotwire-go/turbo"

	"github.com/kakkky/playground-for-go-with-golinux/presentation/view/pages"
	"github.com/kakkky/playground-for-go-with-golinux/presentation/view/partials"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

type GetAboutHandler struct {
	getPlaygroundUsecase *usecase.GetPlaygroundUsecase
}

func NewGetAboutHandler(getPlaygroundUsecase *usecase.GetPlaygroundUsecase) *GetAboutHandler {
	return &GetAboutHandler{getPlaygroundUsecase: getPlaygroundUsecase}
}

func (h *GetAboutHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	version := goVersion(ctx, h.getPlaygroundUsecase)
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	if turbo.IsFrameRequest(r) {
		_ = partials.AboutFrame(version).Render(ctx, rw)
		return
	}
	// When /about is opened directly, return the page with About shown in the output pane
	_ = pages.Index(pages.IndexViewModel{Code: defaultCode, GoVersion: version, ShowAbout: true}).Render(ctx, rw)
}
