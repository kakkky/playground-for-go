package handler

import (
	"net/http"

	"github.com/kakkky/playground-for-go-with-golinux/assets"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

type Handler struct {
	usecase *usecase.UseCase
}

func NewHandler(usecase *usecase.UseCase) *Handler {
	return &Handler{usecase: usecase}
}

type Route struct {
	Pattern string
	Handler http.Handler
}

func (h *Handler) Routes() []Route {
	return []Route{
		{Pattern: "GET /{$}", Handler: NewGetIndexHandler(h.usecase.NewGetPlaygroundUsecase())},
		{Pattern: "GET /about", Handler: NewGetAboutHandler(h.usecase.NewGetPlaygroundUsecase())},
		{Pattern: "POST /run", Handler: NewPostRunHandler(h.usecase.NewRunUsecase())},
		{Pattern: "POST /fmt", Handler: NewPostFormatHandler(h.usecase.NewFormatUsecase())},
		{Pattern: "GET " + assets.URLPrefix, Handler: http.StripPrefix(assets.URLPrefix, http.FileServerFS(assets.FS))},
	}
}
