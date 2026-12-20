package lan

import (
	"log/slog"
)

const lanServiceName string = "_orson._tcp"

var lanserver LanServer

func InitLanService(p int, logger *slog.Logger) {
	lanclient := NewLanClient(p, logger.WithGroup("lan-client"))
	go lanclient.LookupLanService()

	lanserver := NewLanServer(p, logger.WithGroup("lan-server"))
	go lanserver.PublishLanService()
}

func Shutdown() {
	lanserver.Shutdown()
}
