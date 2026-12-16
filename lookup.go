package main

import (
	"fmt"
	"time"

	"github.com/hashicorp/mdns"
)

type LanLookupService struct {
	Port         int
	PollingDelay int
}

func NewLanLookupService(appPort int) *LanLookupService {
	return &LanLookupService{
		Port:         appPort,
		PollingDelay: 3,
	}
}

func (s *LanLookupService) handleAppLANEntryLookup(done chan<- bool) {
	fmt.Println("Looking...")
	entriesCh := make(chan *mdns.ServiceEntry, 10)

	go func() {
		for entry := range entriesCh {
			if entry.Port != s.Port {
				fmt.Println(entry)
			}
		}
		// executed after the channel is closed
		done <- true
	}()

	mdns.Lookup(appServiceName, entriesCh)
	close(entriesCh)
}

func (s *LanLookupService) LookupAppLANInstances() {
	fmt.Print("Running LAN lookup...\n\n")
	done := make(chan bool)
	defer close(done)

	for {
		s.handleAppLANEntryLookup(done)
		<-done
		fmt.Printf("Retrying after %d seconds\n", s.PollingDelay)
		time.Sleep(time.Duration(s.PollingDelay) * time.Second)
	}
}
