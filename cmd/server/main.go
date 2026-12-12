package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kakkky/playground-for-go-with-golinux/adapter/compiler"
	"github.com/kakkky/playground-for-go-with-golinux/adapter/sandbox"
	"github.com/kakkky/playground-for-go-with-golinux/config"
	"github.com/kakkky/playground-for-go-with-golinux/driver/httpserver"
	"github.com/kakkky/playground-for-go-with-golinux/presentation/handler"
	"github.com/kakkky/playground-for-go-with-golinux/usecase"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.NewConfig()
	if err != nil {
		slog.ErrorContext(ctx, "failed to load config", "error", err)
		os.Exit(1)
	}

	goCompiler := compiler.NewGoCompiler(cfg.GoBin)
	goLinuxSandbox := sandbox.NewGoLinuxSandbox(sandbox.GoLinuxSandboxConfig{
		ExecTimeout:    5 * time.Second,
		MaxOutputBytes: 1 << 20,
	})
	mux := httpserver.NewMux(handler.NewHandler(usecase.NewUseCase(goCompiler, goLinuxSandbox)))

	addr := ":" + cfg.HTTPPort
	slog.InfoContext(ctx, "listening", "addr", addr)
	if err := httpserver.NewServer(addr, mux).Run(ctx); err != nil {
		slog.ErrorContext(ctx, "server stopped", "error", err)
		os.Exit(1)
	}
}
