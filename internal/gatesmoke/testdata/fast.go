// Test-only entry point for worker.Run. Match cmd/worker's run command
// except for the config poll interval, which has no CLI flag.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/version"
	"github.com/heracles-jo/ai-engineering-os/internal/worker"
)

func main() {
	if len(os.Args) != 4 || os.Args[1] != "run" {
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := worker.Run(ctx, worker.RunOptions{
		StateDir:     os.Args[2],
		SyncDir:      os.Args[3],
		Version:      version.Version,
		Logger:       slog.New(slog.NewJSONHandler(os.Stderr, nil)),
		SyncInterval: time.Second,
	})
	stop()
	if err != nil {
		os.Exit(1)
	}
}
