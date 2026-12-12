package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/kakkky/playground-for-go-with-golinux/pkg/testhelper/mock"
	"github.com/kakkky/playground-for-go-with-golinux/presentation/handler"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

func TestGetAboutHandler(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		header      map[string]string
		wantBody    []string
		notWantBody []string
	}{
		{
			name:        "success: renders only the about frame for Turbo-Frame request",
			header:      map[string]string{"Turbo-Frame": "about"},
			wantBody:    []string{`<turbo-frame id="about">`, "About the Playground", "Go 1.27.1, targeting linux/arm64"},
			notWantBody: []string{"<html", "<textarea"},
		},
		{
			name:        "success: renders the full page with about in the output for direct access",
			wantBody:    []string{"<html", "<textarea", `<turbo-frame id="about" class="about-overlay"`, "About the Playground"},
			notWantBody: []string{`src="/about"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			c := mock.NewMockCompiler(ctrl)
			c.EXPECT().Version(gomock.Any()).Return("go1.27.1", nil)
			req := httptest.NewRequest(http.MethodGet, "/about", nil)
			for k, v := range tt.header {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()

			handler.NewGetAboutHandler(usecase.NewUseCase(c, nil).NewGetPlaygroundUsecase()).ServeHTTP(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
			for _, w := range tt.wantBody {
				assert.Contains(t, rec.Body.String(), w)
			}
			for _, nw := range tt.notWantBody {
				assert.NotContains(t, rec.Body.String(), nw)
			}
		})
	}
}
