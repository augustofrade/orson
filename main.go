package main

import (
	"log/slog"
	"os"

	"github.com/augustofrade/orson/cmd"
)

var (
	CurrentBuildVersion = "unknown"
	CurrentBuildDate    = "N/A"
)

func main() {
	logger := newLogger()

	// TODO: with the graphical version in place,
	// verify whether the program was called with a command (os.args > 0)
	// or with a pipe to launch in cli mode
	cmd.Init(logger)
}

func newLogger() *slog.Logger {
	lvl := new(slog.LevelVar)
	lvl.Set(slog.LevelDebug)

	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: lvl,
	}))
}
