package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kakkky/playground-for-go-with-golinux/presentation/handler"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

func TestPostFormatHandler(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		code        string
		wantBody    []string
		notWantBody []string
	}{
		{
			name: "success: replaces the editor with formatted code and clears the output",
			code: "package main\nfunc main(){}\n",
			wantBody: []string{
				`<turbo-stream action="replace" target="code">`,
				"package main\n\nfunc main() {}\n</textarea>",
				`<turbo-stream action="update" target="output">`,
			},
		},
		{
			name:        "error: shows the syntax error and keeps the editor",
			code:        "package main\nfunc main( {\n",
			wantBody:    []string{`<span class="stderr">prog.go:2:`},
			notWantBody: []string{`action="replace"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()

			handler.NewPostFormatHandler(usecase.NewUseCase(nil, nil).NewFormatUsecase()).ServeHTTP(rec, newFormRequest("/fmt", tt.code))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "text/vnd.turbo-stream.html; charset=utf-8", rec.Header().Get("Content-Type"))
			for _, w := range tt.wantBody {
				assert.Contains(t, rec.Body.String(), w)
			}
			for _, nw := range tt.notWantBody {
				assert.NotContains(t, rec.Body.String(), nw)
			}
		})
	}
}
