package lan

import (
	"log/slog"
	"os"

	"github.com/hashicorp/mdns"
)

type LanServer struct {
	port   int
	logger *slog.Logger
	server *mdns.Server
}

func NewLanServer(port int, logger *slog.Logger) *LanServer {
	return &LanServer{
		port:   port,
		logger: logger,
	}
}

func (s *LanServer) PublishLanService() {
	s.logger.Info("Starting LAN service multicast...")
	host, _ := os.Hostname()
	mdnsService, err := mdns.NewMDNSService(host, lanServiceName, "", "", s.port, nil, []string{})
	if err != nil {
		// TODO: handle error
		panic(err)
	}

	server, err := mdns.NewServer(&mdns.Config{Zone: mdnsService})
	if err != nil {
		panic(err)
	}

	s.logger.Info("LAN service multicast started")

	s.server = server
}

func (s *LanServer) Shutdown() {
	if s.server == nil {
		panic("LAN Service multicast hasn't started")
	}
	s.server.Shutdown()
}
