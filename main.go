package main

import (
	"log/slog"
	"os"
	"strconv"

	"github.com/augustofrade/orson/internal/lan"
)

var (
	CurrentBuildVersion = "unknown"
	CurrentBuildDate    = "N/A"
)

const appServiceName string = "_orson._tcp"

func main() {
	p := getAppPort()

	logger := newLogger()

	lan.InitLanService(p, appServiceName, logger)

	defer lan.Shutdown()

	select {}
}

func getAppPort() int {
	const port int = 3000
	if len(os.Args) == 1 {
		return port
	}

	p, err := strconv.Atoi(os.Args[1])

	if err != nil {
		return port
	}

	return p
}

func newLogger() *slog.Logger {
	lvl := new(slog.LevelVar)
	lvl.Set(slog.LevelDebug)

	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: lvl,
	}))

}
