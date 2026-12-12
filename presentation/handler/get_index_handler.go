package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kakkky/playground-for-go-with-golinux/presentation/view/pages"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

const defaultCode = `// This program runs on a real Linux kernel, not in your browser.
package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Println("my pid:", os.Getpid())

	out, _ := exec.Command("uname", "-sr").Output()
	fmt.Printf("uname : %s", out)
}
`

type GetIndexHandler struct {
	getPlaygroundUsecase *usecase.GetPlaygroundUsecase
}

func NewGetIndexHandler(getPlaygroundUsecase *usecase.GetPlaygroundUsecase) *GetIndexHandler {
	return &GetIndexHandler{getPlaygroundUsecase: getPlaygroundUsecase}
}

func (h *GetIndexHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.Index(pages.IndexViewModel{Code: defaultCode, GoVersion: goVersion(ctx, h.getPlaygroundUsecase)}).Render(ctx, rw)
}

// The version is only for display, so render the page even if it can't be obtained
func goVersion(ctx context.Context, us *usecase.GetPlaygroundUsecase) string {
	out, err := us.Exec(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get go version", "error", err)
		return ""
	}
	return "Go " + strings.TrimPrefix(out.GoVersion, "go")
}
