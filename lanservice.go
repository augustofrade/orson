package main

import (
	"log/slog"
	"os"

	"github.com/hashicorp/mdns"
)

type LanService struct {
	logger *slog.Logger
	Port   int
	server *mdns.Server
}

func NewLanService(appPort int, logger *slog.Logger) *LanService {
	return &LanService{
		Port:   appPort,
		logger: logger,
	}
}

func (s *LanService) MulticastLanService() {
	s.logger.Info("Starting LAN service multicast...")
	host, _ := os.Hostname()
	mdnsService, err := mdns.NewMDNSService(host, appServiceName, "", "", s.Port, nil, []string{})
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

func (s *LanService) Shutdown() {
	if s.server == nil {
		panic("LAN Service multicast hasn't started")
	}
	s.server.Shutdown()
}
