package main

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

// Hop-by-hop headers that should not be forwarded.
var hopByHopHeaders = []string{
	"Connection",
	"Keep-Alive",
	"Proxy-Authenticate",
	"Proxy-Authorization",
	"Proxy-Connection",
	"Te",
	"Trailer",
	"Transfer-Encoding",
	"Upgrade",
}

// ProxyHandler handles HTTP and HTTPS proxy requests.
type ProxyHandler struct {
	transport *http.Transport
	config    *Config
	logger    *slog.Logger
}

// NewProxyHandler creates a configured proxy handler.
func NewProxyHandler(cfg *Config, logger *slog.Logger) *ProxyHandler {
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: cfg.DialTimeout}).DialContext,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:  10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &ProxyHandler{
		transport: transport,
		config:    cfg,
		logger:    logger,
	}
}

func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		h.handleHTTPS(w, r)
	} else if h.config.HTTPSOnly {
		http.Error(w, "Plain HTTP proxy disabled", http.StatusForbidden)
		h.logger.Warn("plain HTTP rejected (https-only mode)",
			"method", r.Method,
			"host", r.Host,
			"client", clientIP(r),
		)
	} else {
		h.handleHTTP(w, r)
	}
}

func (h *ProxyHandler) handleHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Strip hop-by-hop headers
	for _, header := range hopByHopHeaders {
		r.Header.Del(header)
	}

	// Clear RequestURI (required for client.Do)
	r.RequestURI = ""

	resp, err := h.transport.RoundTrip(r)
	if err != nil {
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		h.logger.Error("HTTP forward failed",
			"method", r.Method,
			"host", r.Host,
			"error", err,
			"duration", time.Since(start),
		)
		return
	}
	defer resp.Body.Close()

	// Strip hop-by-hop headers from response
	for _, header := range hopByHopHeaders {
		resp.Header.Del(header)
	}

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)

	h.logger.Info("HTTP request",
		"method", r.Method,
		"host", r.Host,
		"status", resp.StatusCode,
		"duration", time.Since(start),
		"client", clientIP(r),
	)
}

func (h *ProxyHandler) handleHTTPS(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	host := r.Host
	if host == "" {
		http.Error(w, "No host in request", http.StatusBadRequest)
		return
	}

	// Ensure host has port
	if !strings.Contains(host, ":") {
		host = host + ":443"
	}

	targetConn, err := net.DialTimeout("tcp", host, h.config.DialTimeout)
	if err != nil {
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		h.logger.Error("CONNECT dial failed",
			"host", host,
			"error", err,
			"duration", time.Since(start),
		)
		return
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		targetConn.Close()
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		targetConn.Close()
		h.logger.Error("hijack failed", "error", err)
		return
	}

	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// Bidirectional copy with proper shutdown
	done := make(chan struct{})

	go func() {
		io.Copy(targetConn, clientConn)
		// Signal half-close: done reading from client
		if tc, ok := targetConn.(*net.TCPConn); ok {
			tc.CloseWrite()
		}
		done <- struct{}{}
	}()

	go func() {
		io.Copy(clientConn, targetConn)
		// Signal half-close: done reading from target
		if tc, ok := clientConn.(*net.TCPConn); ok {
			tc.CloseWrite()
		}
		done <- struct{}{}
	}()

	// Wait for both directions to finish
	<-done
	<-done

	clientConn.Close()
	targetConn.Close()

	h.logger.Info("CONNECT tunnel",
		"host", r.Host,
		"duration", time.Since(start),
		"client", clientIP(r),
	)
}

// clientIP extracts the client IP from a request.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if parts := strings.SplitN(xff, ",", 2); len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}
