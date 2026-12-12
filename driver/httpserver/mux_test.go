package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/kakkky/playground-for-go-with-golinux/driver/httpserver"
	"github.com/kakkky/playground-for-go-with-golinux/pkg/testhelper/mock"
	"github.com/kakkky/playground-for-go-with-golinux/presentation/handler"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

func TestNewMux(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		method   string
		target   string
		header   map[string]string
		wantCode int
	}{
		{name: "success: serves the index", method: http.MethodGet, target: "/", wantCode: http.StatusOK},
		{name: "success: serves the about page", method: http.MethodGet, target: "/about", wantCode: http.StatusOK},
		{name: "success: serves embedded css", method: http.MethodGet, target: "/assets/style.css", wantCode: http.StatusOK},
		{name: "success: serves embedded js", method: http.MethodGet, target: "/assets/js/playground_controller.js", wantCode: http.StatusOK},
		{name: "error: unknown path", method: http.MethodGet, target: "/nope", wantCode: http.StatusNotFound},
		{name: "error: wrong method", method: http.MethodGet, target: "/run", wantCode: http.StatusMethodNotAllowed},
		{
			name:     "error: rejects cross-origin post",
			method:   http.MethodPost,
			target:   "/fmt",
			header:   map[string]string{"Sec-Fetch-Site": "cross-site"},
			wantCode: http.StatusForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(tt.method, tt.target, nil)
			for k, v := range tt.header {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			c := mock.NewMockCompiler(gomock.NewController(t))
			c.EXPECT().Version(gomock.Any()).Return("go1.27.1", nil).AnyTimes()

			httpserver.NewMux(handler.NewHandler(usecase.NewUseCase(c, nil))).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'")
		})
	}
}
