package lan

import "log/slog"

var lanserver LanServer

func InitLanService(p int, service string, logger *slog.Logger) {
	lanclient := NewLanClient(p, service, logger.WithGroup("lan-lookup"))
	go lanclient.LookupLanService()

	lanserver := NewLanServer(p, service, logger.WithGroup("lan-multicast"))
	go lanserver.PublishLanService()
}

func Shutdown() {
	lanserver.Shutdown()
}
