package balancer

import (
    "hash/fnv"
    "sync"
)

type IPHash struct {
    servers []string
    mu      sync.Mutex
}

func NewIPHash(servers []string) *IPHash {
    return &IPHash{servers: servers}
}

func (ih *IPHash) Next(clientAddr string) string {
    ih.mu.Lock()
    defer ih.mu.Unlock()

    if len(ih.servers) == 0 {
        return ""
    }

    h := fnv.New32a()
    h.Write([]byte(clientAddr))
    index := int(h.Sum32()) % len(ih.servers)
    return ih.servers[index]
}

// ✅ Needed to satisfy Balancer interface
func (ih *IPHash) SetHealthyServers(servers []string) {
    ih.mu.Lock()
    ih.servers = servers
    ih.mu.Unlock()
}
