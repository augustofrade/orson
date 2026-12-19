package lan

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/hashicorp/mdns"
)

type LanClient struct {
	port         int
	service      string
	pollingDelay int
	logger       *slog.Logger
}

func NewLanClient(port int, service string, logger *slog.Logger) *LanClient {
	return &LanClient{
		port:         port,
		service:      service,
		pollingDelay: 3,
		logger:       logger,
	}
}

func (s *LanClient) handleAppLanEntryLookup(done chan<- bool) {
	s.logger.Info("Looking...")
	entriesCh := make(chan *mdns.ServiceEntry, 10)

	go func() {
		for entry := range entriesCh {
			if entry.Port != s.port {
				s.logger.Info("", slog.Any("entry", entry))
			}
		}
		// executed after the channel is closed
		done <- true
	}()

	mdns.Lookup(s.service, entriesCh)
	close(entriesCh)
}

func (s *LanClient) LookupLanService() {
	s.logger.Info("Running LAN lookup...")
	done := make(chan bool)
	defer close(done)

	for {
		s.handleAppLanEntryLookup(done)
		<-done
		s.logger.Debug(fmt.Sprintf("Retrying after %d seconds", s.pollingDelay))
		time.Sleep(time.Duration(s.pollingDelay) * time.Second)
	}
}
