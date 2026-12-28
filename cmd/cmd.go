package cmd

import (
	"io"
	"log/slog"
	"os"

	"github.com/augustofrade/orson/internal/lan"
	"github.com/augustofrade/orson/internal/transport"
)

type Command struct {
	Name       string
	Positional string
	Port       int
}

func Init(logger *slog.Logger) {
	c := getCommand()

	lan.InitLanService(c.Port, logger)

	go transport.NewServer(c.Port).Start()

	defer lan.Shutdown()

	select {}
}

// just for testing while without a proper cli
// TODO: implement proper CLI
func getCommand() *Command {
	if len(os.Args) == 1 || os.Args[1] == "broadcast" {
		file := "go.mod"
		if len(os.Args) == 3 {
			file = os.Args[2]
		}
		return &Command{Name: "broadcast", Positional: file, Port: 3000}
	}
	return &Command{Name: "scan", Port: 3001}
}

func IsPipe() (bool, error) {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false, err
	}

	return info.Mode()&os.ModeCharDevice == 0, nil
}

func getStdin() (string, error) {
	bytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}

	return string(bytes), nil
}
