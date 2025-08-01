package main

import (
    "fmt"
    "io"
    "log"
    "net"
    "net/http"
    "sync"
    "time"

    "go-loadbalancer/pkg/balancer"
    "go-loadbalancer/pkg/config"
    "go-loadbalancer/pkg/health"
    "go-loadbalancer/pkg/proxy"
    "go-loadbalancer/pkg/ssl"
    "go-loadbalancer/pkg/watcher"
    "go-loadbalancer/pkg/metrics"
)

var mu sync.Mutex
var bal balancer.Balancer
var cfg *config.Config
var hc *health.HealthChecker

func main() {
    metrics.InitMetrics() // start /metrics server

    var err error
    cfg, err = config.LoadConfig("config.json")
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }

    reloadConfig()
    go watcher.WatchConfig("config.json", reloadConfig)

    switch cfg.Protocol {
        case "http":
            startHTTPServer()

        case "tcp":
            startTCPServer()

        default:
            log.Fatal("Unsupported protocol: ", cfg.Protocol)
    }
}

func reloadConfig() {
    mu.Lock()
    defer mu.Unlock()

    newCfg, err := config.LoadConfig("config.json")
    if err != nil {
        log.Println("Failed to reload config:", err)
        return
    }
    cfg = newCfg

    bal = balancer.NewBalancer(cfg.Algorithm, cfg.Backends)

    hc = health.NewHealthChecker(
        cfg.Protocol,
        "/health",
        5*time.Second,
        2*time.Second,
        cfg.Backends,
    )
    hc.Start()

    go func() {
        for {
            healthy := health.FilterHealthy(cfg.Backends, hc.HealthyMap)
            bal.SetHealthyServers(healthy)
            time.Sleep(5 * time.Second)
        }
    }()

    log.Println("Config reloaded successfully")
}

// ---------------------- HTTP/HTTPS ----------------------
func startHTTPServer() {
    handler := startHTTPHandler()

    if cfg.SSL.Enabled {
        switch cfg.SSL.Mode {
            case "manual":
                tlsConfig := ssl.LoadManualCert(cfg.SSL.CertFile, cfg.SSL.KeyFile)
                srv := &http.Server{
                    Addr:      ":8443", // Local testing: use 8443 instead of 443
                    Handler:   handler,
                    TLSConfig: tlsConfig,
                }
            
                // HTTP → HTTPS redirect (local testing: 8080 → 8443)
                go func() {
                    log.Println("Redirecting HTTP to HTTPS")
                    http.ListenAndServe(":8080", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                        http.Redirect(w, r, "https://"+r.Host+r.RequestURI, http.StatusMovedPermanently)
                    }))
                }()
                
                log.Println("Starting HTTPS server (manual cert)")
                log.Fatal(srv.ListenAndServeTLS("", ""))
                
            case "autocert":
                ssl.StartAutoCertServer(cfg.SSL.Domain, cfg.SSL.CacheDir, handler)
                select {} // Keep running forever
        }
    } else {
        log.Println("Starting plain HTTP server")
        log.Fatal(http.ListenAndServe(cfg.Listen, handler))
    }
}

func startHTTPHandler() http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        mu.Lock()
        backend := bal.Next(r.RemoteAddr)
        mu.Unlock()

        if backend == "" {
            metrics.ErrorsTotal.WithLabelValues("none").Inc()
            log.Printf("[ERROR] No healthy backend for %s", r.RemoteAddr)
            http.Error(w, "No healthy backend available", http.StatusServiceUnavailable)
            return
        }

        metrics.ActiveConnections.WithLabelValues(backend).Inc()
        defer metrics.ActiveConnections.WithLabelValues(backend).Dec()

        metrics.RequestsTotal.WithLabelValues(backend).Inc()

        proxyInstance, err := proxy.NewHTTPProxy(backend)
        if err != nil {
            metrics.ErrorsTotal.WithLabelValues(backend).Inc()
            log.Printf("[ERROR] Proxy init failed for backend %s: %v", backend, err)
            http.Error(w, "Bad backend", http.StatusInternalServerError)
            return
        }

        fmt.Printf("Forwarding HTTP request to %s\n", backend)
        log.Printf("[HTTP] %s → %s (%s)", r.RemoteAddr, backend, r.URL.Path)
        proxyInstance.ServeHTTP(w, r)
        log.Printf("[HTTP] Completed %s → %s in %v", r.RemoteAddr, backend, time.Since(start))
    })
}

// ---------------------- TCP ----------------------
func startTCPServer() {
    listener, err := net.Listen("tcp", cfg.Listen)
    if err != nil {
        log.Fatal("Failed to start TCP listener:", err)
    }
    log.Printf("TCP Load Balancer running on %s\n", cfg.Listen)

    for {
        client, err := listener.Accept()
        if err != nil {
            log.Println("Accept error:", err)
            continue
        }

        mu.Lock()
        backend := bal.Next(client.RemoteAddr().String())
        mu.Unlock()

        if backend == "" {
            log.Println("⚠️ No healthy backend available!")
            client.Close()
            continue
        }

        go handleTCPConnection(client, backend)
    }
}

func handleTCPConnection(client net.Conn, backend string) {
    start := time.Now()
    metrics.ActiveConnections.WithLabelValues(backend).Inc()
    defer metrics.ActiveConnections.WithLabelValues(backend).Dec()
    metrics.RequestsTotal.WithLabelValues(backend).Inc()

    backendConn, err := net.Dial("tcp", backend)
    if err != nil {
        metrics.ErrorsTotal.WithLabelValues(backend).Inc()
        log.Printf("Backend %s unavailable: %v\n", backend, err)
        client.Close()
        return
    }

    fmt.Printf("Forwarding TCP connection to %s\n", backend)
    log.Printf("[TCP] %s → %s", client.RemoteAddr(), backend)
    go io.Copy(backendConn, client)
    go io.Copy(client, backendConn)
    log.Printf("[TCP] Completed %s → %s in %v", client.RemoteAddr(), backend, time.Since(start))
}
