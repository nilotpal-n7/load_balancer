package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
    "net/http"
)

var (
    RequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "lb_requests_total",
            Help: "Total number of requests handled by the load balancer",
        },
        []string{"backend"},
    )

    ActiveConnections = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "lb_active_connections",
            Help: "Number of active TCP/HTTP connections per backend",
        },
        []string{"backend"},
    )

    ErrorsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "lb_errors_total",
            Help: "Total number of errors encountered by the load balancer",
        },
        []string{"backend"},
    )
)

func InitMetrics() {
    prometheus.MustRegister(RequestsTotal)
    prometheus.MustRegister(ActiveConnections)
    prometheus.MustRegister(ErrorsTotal)

    go func() {
        http.Handle("/metrics", promhttp.Handler())
        http.ListenAndServe(":9100", nil) // Prometheus scrapes here
    }()
}
