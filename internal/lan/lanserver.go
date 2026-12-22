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

// Publish a service to be discovered through mDNS.
//
// Only one service of a name is published
// even with multiple calls (as in different orson processes)
func (s *LanServer) PublishLanService() {
	s.logger.Info("Publishing lan service...", slog.Int("port", s.port))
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
