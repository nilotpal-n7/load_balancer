package health

import (
    "fmt"
    "net"
    "net/http"
    "time"
)

type HealthChecker struct {
    Protocol   string
    Path       string
    Interval   time.Duration
    Timeout    time.Duration
    Servers    []string
    HealthyMap map[string]bool
}

func NewHealthChecker(protocol, path string, interval, timeout time.Duration, servers []string) *HealthChecker {
    healthy := make(map[string]bool)
    for _, s := range servers {
        healthy[s] = true
    }
    return &HealthChecker{
        Protocol:   protocol,
        Path:       path,
        Interval:   interval,
        Timeout:    timeout,
        Servers:    servers,
        HealthyMap: healthy,
    }
}

func (hc *HealthChecker) Start() {
    ticker := time.NewTicker(hc.Interval)
    go func() {
        for {
            <-ticker.C
            hc.checkAll()
        }
    }()
}

func (hc *HealthChecker) checkAll() {
    for _, server := range hc.Servers {
        healthy := false
        if hc.Protocol == "http" {
            healthy = hc.checkHTTP(server)
        } else {
            healthy = hc.checkTCP(server)
        }
        hc.HealthyMap[server] = healthy
    }
}

func (hc *HealthChecker) checkHTTP(server string) bool {
    url := fmt.Sprintf("%s%s", server, hc.Path)
    client := http.Client{Timeout: hc.Timeout}
    resp, err := client.Get(url)
    if err != nil {
        return false
    }
    defer resp.Body.Close()
    return resp.StatusCode == 200
}

func (hc *HealthChecker) checkTCP(server string) bool {
    conn, err := net.DialTimeout("tcp", server, hc.Timeout)
    if err != nil {
        return false
    }
    conn.Close()
    return true
}

func (hc *HealthChecker) IsHealthy(server string) bool {
    return hc.HealthyMap[server]
}

func FilterHealthy(all []string, healthyMap map[string]bool) []string {
    var filtered []string
    for _, s := range all {
        if healthyMap[s] {
            filtered = append(filtered, s)
        }
    }
    return filtered
}
