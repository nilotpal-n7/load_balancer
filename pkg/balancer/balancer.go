package balancer

type Balancer interface {
	Next(clientAddr string) string
    SetHealthyServers(servers []string)
}

func NewBalancer(algo string, servers []string) Balancer {
    switch algo {
    case "roundrobin":
        return NewRoundRobin(servers)
    case "leastconn":
        return NewLeastConn(servers)
    case "iphash":
        return NewIPHash(servers)
    default:
        return NewRoundRobin(servers)
    }
}
