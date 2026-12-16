package main

import (
	"os"
	"strconv"
)

const appServiceName string = "_orson._tcp"

func main() {
	p := getAppPort()

	lookupService := NewLanLookupService(p)
	go lookupService.LookupAppLANInstances()

	lanService := NewLanService(p)
	go lanService.MulticastLanService()
	defer lanService.Shutdown()

	select {}
}

func getAppPort() int {
	const port int = 3000
	if len(os.Args) == 1 {
		return port
	}

	p, err := strconv.Atoi(os.Args[1])

	if err != nil {
		return port
	}

	return p
}
