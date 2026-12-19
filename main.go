package main

import (
	"log/slog"
	"os"
	"strconv"
)

var (
	CurrentBuildVersion = "unknown"
	CurrentBuildDate    = "N/A"
)

const appServiceName string = "_orson._tcp"

func main() {
	p := getAppPort()

	logger := newLogger()

	lookupService := NewLanLookupService(p, logger.WithGroup("lan-lookup"))
	go lookupService.LookupAppLANInstances()

	lanService := NewLanService(p, logger.WithGroup("lan-multicast"))
	go lanService.MulticastLanService()
	defer lanService.Shutdown()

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
