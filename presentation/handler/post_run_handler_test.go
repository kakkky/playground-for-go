package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
	"github.com/kakkky/playground-for-go-with-golinux/pkg/testhelper/mock"
	"github.com/kakkky/playground-for-go-with-golinux/presentation/handler"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

func newFormRequest(target, code string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(url.Values{"code": {code}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

func TestPostRunHandler(t *testing.T) {
	t.Parallel()
	const code = "package main\n\nfunc main() {}\n"
	exe := domain.Executable("ELF")

	tests := []struct {
		name          string
		code          string
		cancelRequest bool
		mock          func(c *mock.MockCompiler, s *mock.MockSandbox)
		wantBody      []string
		notWantBody   []string
	}{
		{
			name: "success: streams stdout, stderr and the exit status",
			code: code,
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{Stdout: "hi <b>", Stderr: "warn"}, nil)
			},
			wantBody: []string{
				`<turbo-stream action="update" target="output">`,
				`<span class="stdout">hi &lt;b&gt;</span>`,
				`<span class="stderr">warn</span>`,
				"Program exited.",
			},
		},
		{
			name: "success: shows non-zero exit status",
			code: code,
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{ExitCode: 3}, nil)
			},
			wantBody: []string{"Program exited: status 3."},
		},
		{
			name: "error: shows compile errors",
			code: code,
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(nil, &domain.CompileError{Output: "./prog.go:3:15: undefined: x"})
			},
			wantBody:    []string{"./prog.go:3:15: undefined: x", "Go build failed."},
			notWantBody: []string{"Program exited"},
		},
		{
			name:     "error: empty code",
			code:     "  ",
			mock:     func(c *mock.MockCompiler, s *mock.MockSandbox) {},
			wantBody: []string{"Nothing to run."},
		},
		{
			name:     "error: too large code",
			code:     strings.Repeat("a", domain.MaxSourceBytes+1),
			mock:     func(c *mock.MockCompiler, s *mock.MockSandbox) {},
			wantBody: []string{"source is too large"},
		},
		{
			name: "error: shows timeout",
			code: code,
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{}, domain.ErrRunTimeout)
			},
			wantBody: []string{"timeout running program"},
		},
		{
			name: "error: shows output limit",
			code: code,
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{}, domain.ErrOutputLimit)
			},
			wantBody: []string{"program output too large"},
		},
		{
			name: "error: shows cancellation",
			code: code,
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{}, context.Canceled)
			},
			wantBody:    []string{"program canceled"},
			notWantBody: []string{"internal error"},
		},
		{
			name:          "error: still responds when the request is canceled during the run",
			code:          code,
			cancelRequest: true,
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ domain.Source) (domain.Executable, error) {
					return nil, ctx.Err()
				}).AnyTimes()
			},
			wantBody: []string{"program canceled"},
		},
		{
			name: "error: hides unexpected errors",
			code: code,
			mock: func(c *mock.MockCompiler, s *mock.MockSandbox) {
				c.EXPECT().Compile(gomock.Any(), gomock.Any()).Return(exe, nil)
				s.EXPECT().Run(gomock.Any(), exe).Return(domain.RunResult{}, errors.New("secret detail"))
			},
			wantBody:    []string{"internal error"},
			notWantBody: []string{"secret detail"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			c := mock.NewMockCompiler(ctrl)
			s := mock.NewMockSandbox(ctrl)
			tt.mock(c, s)
			rec := httptest.NewRecorder()
			req := newFormRequest("/run", tt.code)
			if tt.cancelRequest {
				ctx, cancel := context.WithCancel(req.Context())
				cancel()
				req = req.WithContext(ctx)
			}

			handler.NewPostRunHandler(usecase.NewUseCase(c, s).NewRunUsecase()).ServeHTTP(rec, req)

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
