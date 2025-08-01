package ssl

import (
    "crypto/tls"
    "log"
    "net/http"
    "os"

    "golang.org/x/crypto/acme/autocert"
)

func LoadManualCert(certFile, keyFile string) *tls.Config {
    cert, err := tls.LoadX509KeyPair(certFile, keyFile)
    if err != nil {
        log.Fatalf("Failed to load TLS certificate: %v", err)
    }
    return &tls.Config{Certificates: []tls.Certificate{cert}}
}

func LoadAutoCert(domain string, cacheDir string) *tls.Config {
    manager := &autocert.Manager{
        Prompt:     autocert.AcceptTOS,
        HostPolicy: autocert.HostWhitelist(domain),
        Cache:      autocert.DirCache(cacheDir),
    }

    return &tls.Config{
        GetCertificate: manager.GetCertificate,
        MinVersion:     tls.VersionTLS12,
    }
}

func StartAutoCertServer(domain string, cacheDir string, handler http.Handler) {
    manager := &autocert.Manager{
        Prompt:     autocert.AcceptTOS,
        HostPolicy: autocert.HostWhitelist(domain),
        Cache:      autocert.DirCache(cacheDir),
    }

    server := &http.Server{
        Addr:      ":443",
        TLSConfig: manager.TLSConfig(),
        Handler:   handler,
    }

    go func() {
        log.Printf("Starting HTTPS server for %s\n", domain)
        if err := server.ListenAndServeTLS("", ""); err != nil {
            log.Fatalf("HTTPS server failed: %v", err)
        }
    }()

    // HTTP → HTTPS redirect
    go func() {
        log.Println("Redirecting HTTP to HTTPS")
        http.ListenAndServe(":80", manager.HTTPHandler(nil))
    }()
}

func FileExists(path string) bool {
    _, err := os.Stat(path)
    return err == nil
}
