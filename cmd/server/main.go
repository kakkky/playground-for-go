package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kakkky/playground-for-go/adapter/compiler"
	"github.com/kakkky/playground-for-go/adapter/sandbox"
	"github.com/kakkky/playground-for-go/config"
	"github.com/kakkky/playground-for-go/driver/httpserver"
	"github.com/kakkky/playground-for-go/driver/toolchain"
	"github.com/kakkky/playground-for-go/presentation/handler"
	"github.com/kakkky/playground-for-go/usecase"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.NewConfig()
	if err != nil {
		slog.ErrorContext(ctx, "failed to load config", "error", err)
		os.Exit(1)
	}

	goBin, err := toolchain.NewInstaller(cfg.GoBin).Install()
	if err != nil {
		slog.ErrorContext(ctx, "failed to prepare go toolchain", "error", err)
		os.Exit(1)
	}
	goCompiler := compiler.NewGoCompiler(goBin)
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
