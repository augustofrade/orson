package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/hashicorp/mdns"
)

type LanLookupService struct {
	logger       *slog.Logger
	Port         int
	PollingDelay int
}

func NewLanLookupService(appPort int, logger *slog.Logger) *LanLookupService {
	return &LanLookupService{
		Port:         appPort,
		PollingDelay: 3,
		logger:       logger,
	}
}

func (s *LanLookupService) handleAppLANEntryLookup(done chan<- bool) {
	s.logger.Info("Looking...")
	entriesCh := make(chan *mdns.ServiceEntry, 10)

	go func() {
		for entry := range entriesCh {
			if entry.Port != s.Port {
				s.logger.Info("", slog.Any("entry", entry))
			}
		}
		// executed after the channel is closed
		done <- true
	}()

	mdns.Lookup(appServiceName, entriesCh)
	close(entriesCh)
}

func (s *LanLookupService) LookupAppLANInstances() {
	s.logger.Info("Running LAN lookup...")
	done := make(chan bool)
	defer close(done)

	for {
		s.handleAppLANEntryLookup(done)
		<-done
		s.logger.Debug(fmt.Sprintf("Retrying after %d seconds", s.PollingDelay))
		time.Sleep(time.Duration(s.PollingDelay) * time.Second)
	}
}
