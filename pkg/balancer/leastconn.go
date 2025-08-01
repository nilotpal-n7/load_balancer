package balancer

import "sync"

type LeastConn struct {
	servers []string
	counts  map[string]int
	mu      sync.Mutex
}

func NewLeastConn(servers []string) *LeastConn {
	counts := make(map[string]int)
	for _, s := range servers {
		counts[s] = 0
	}
	return &LeastConn{servers: servers, counts: counts}
}

func (lc *LeastConn) Next(_ string) string {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	if len(lc.servers) == 0 {
		return ""
	}

	var minServer string
	minCount := int(^uint(0) >> 1) // Max int

	for _, s := range lc.servers {
		if lc.counts[s] < minCount {
			minCount = lc.counts[s]
			minServer = s
		}
	}
	lc.counts[minServer]++
	return minServer
}

func (lc *LeastConn) Done(server string) {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	if lc.counts[server] > 0 {
		lc.counts[server]--
	}
}

// ✅ Needed to satisfy Balancer interface
func (lc *LeastConn) SetHealthyServers(servers []string) {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	// Reset server list and counts
	lc.servers = servers
	lc.counts = make(map[string]int)
	for _, s := range servers {
		lc.counts[s] = 0
	}
}
