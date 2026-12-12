package handler_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/kakkky/playground-for-go-with-golinux/pkg/testhelper/mock"
	"github.com/kakkky/playground-for-go-with-golinux/presentation/handler"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

func TestGetIndexHandler(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		mock        func(c *mock.MockCompiler)
		wantCode    int
		wantHeader  map[string]string
		wantBody    []string
		notWantBody []string
	}{
		{
			name: "success: renders the playground with the default code and go version",
			mock: func(c *mock.MockCompiler) {
				c.EXPECT().Version(gomock.Any()).Return("go1.27.1", nil)
			},
			wantCode:   http.StatusOK,
			wantHeader: map[string]string{"Content-Type": "text/html; charset=utf-8"},
			wantBody: []string{
				"<html",
				"Playground for Go with go-linux",
				`<span class="version"`,
				"Go 1.27.1",
				`action="/run"`,
				`formaction="/fmt"`,
				`<turbo-frame id="about" src="/about" loading="lazy"`,
				`<textarea id="code" name="code"`,
				"os.Getpid()",
				`<div id="output" class="output"`,
				"/assets/js/playground_controller.js",
			},
			notWantBody: []string{"About the Playground"},
		},
		{
			name: "success: renders without version when it is unavailable",
			mock: func(c *mock.MockCompiler) {
				c.EXPECT().Version(gomock.Any()).Return("", errors.New("go not found"))
			},
			wantCode:    http.StatusOK,
			wantBody:    []string{`<textarea id="code" name="code"`},
			notWantBody: []string{`<span class="version"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			c := mock.NewMockCompiler(ctrl)
			tt.mock(c)
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()

			handler.NewGetIndexHandler(usecase.NewUseCase(c, nil).NewGetPlaygroundUsecase()).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
			for k, v := range tt.wantHeader {
				assert.Equal(t, v, rec.Header().Get(k))
			}
			for _, w := range tt.wantBody {
				assert.Contains(t, rec.Body.String(), w)
			}
			for _, nw := range tt.notWantBody {
				assert.NotContains(t, rec.Body.String(), nw)
			}
		})
	}
}
