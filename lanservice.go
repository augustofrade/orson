package main

import (
	"fmt"
	"os"

	"github.com/hashicorp/mdns"
)

type LanService struct {
	Port   int
	server *mdns.Server
}

func NewLanService(appPort int) *LanService {
	return &LanService{
		Port: appPort,
	}
}

func (s *LanService) MulticastLanService() {
	fmt.Println("Starting LAN service multicast...")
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

	fmt.Println("LAN service multicast started")

	s.server = server
}

func (s *LanService) Shutdown() {
	if s.server == nil {
		panic("LAN Service multicast hasn't started")
	}
	s.server.Shutdown()
}
