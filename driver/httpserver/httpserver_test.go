package httpserver_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kakkky/playground-for-go-with-golinux/driver/httpserver"
)

func TestServer_Run(t *testing.T) {
	t.Parallel()
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = occupied.Close() })

	tests := []struct {
		name    string
		addr    string
		cancel  bool
		wantErr bool
	}{
		{name: "success: returns nil after graceful shutdown", addr: "127.0.0.1:0", cancel: true},
		{name: "error: returns the listen error", addr: occupied.Addr().String(), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(t.Context())
			if tt.cancel {
				cancel()
			} else {
				defer cancel()
			}

			err := httpserver.NewServer(tt.addr, http.NotFoundHandler()).Run(ctx)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

// Kept separate because it must stop while a request is in flight, which doesn't fit the table form
func TestServer_Run_CancelsInFlightRequests(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())

	entered := make(chan struct{})
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		close(entered)
		<-r.Context().Done()
	})
	ctx, cancel := context.WithCancel(t.Context())
	runErr := make(chan error)
	go func() { runErr <- httpserver.NewServer(addr, h).Run(ctx) }()

	go func() {
		for {
			resp, err := http.Get("http://" + addr)
			if err == nil {
				_ = resp.Body.Close()
				return
			}
			select {
			case <-entered:
				return
			case <-time.After(10 * time.Millisecond):
			}
		}
	}()
	<-entered
	cancel()

	select {
	case err := <-runErr:
		assert.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown waited for the in-flight request instead of canceling it")
	}
}
