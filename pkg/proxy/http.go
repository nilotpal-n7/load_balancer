package proxy

import (
    "net/http"
    "net/http/httputil"
    "net/url"
)

func NewHTTPProxy(target string) (*httputil.ReverseProxy, error) {
    targetURL, err := url.Parse(target)
    if err != nil {
        return nil, err
    }

    proxy := httputil.NewSingleHostReverseProxy(targetURL)

    // Modify outgoing request
    proxy.Director = func(req *http.Request) {
        req.URL.Scheme = targetURL.Scheme
        req.URL.Host = targetURL.Host
        req.Host = targetURL.Host
        req.Header.Set("X-Forwarded-For", req.RemoteAddr)
    }

    return proxy, nil
}
