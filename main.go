package main

import "github.com/a1sarpi/gloadbal/loadbalancer"

func main() {
	loadbalancer.MakeLoadBalancer(5)
	// servers.RunServers(5)
}
