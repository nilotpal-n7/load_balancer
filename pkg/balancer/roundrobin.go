package balancer

import "sync"

type RoundRobin struct {
	servers []string
	current int
	mu      sync.Mutex
}

func NewRoundRobin(servers []string) *RoundRobin {
	return &RoundRobin{servers: servers}
}

func (rr *RoundRobin) Next(_ string) string {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	if len(rr.servers) == 0 {
		return ""
	}

	server := rr.servers[rr.current]
	rr.current = (rr.current + 1) % len(rr.servers)
	return server
}

// ✅ Needed to satisfy Balancer interface
func (rr *RoundRobin) SetHealthyServers(servers []string) {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	rr.servers = servers
	rr.current = 0 // reset so round robin starts cleanly
}
