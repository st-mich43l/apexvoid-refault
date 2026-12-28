package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/st-mich43l/apexvoid-refault/internal/cli"
)

var version string // Set by the release build.

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	app := &cli.App{In: os.Stdin, Out: os.Stdout, Version: buildVersion()}
	err := app.Run(ctx, os.Args[1:])
	cancel()
	if err == nil {
		return
	}
	if !errors.Is(err, cli.ErrChecksFailed) {
		fmt.Fprintln(os.Stderr, "refault:", err)
	}
	os.Exit(1)
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}
