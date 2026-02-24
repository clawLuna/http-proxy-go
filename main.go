package main

import (
	"crypto/tls"
	"io"
	"log"
	"net"
	"net/http"
	"time"
)

type ProxyHandler struct{}

func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		// Handle HTTPS tunneling
		h.handleHTTPS(w, r)
	} else {
		// Handle HTTP requests
		h.handleHTTP(w, r)
	}
}

func (h *ProxyHandler) handleHTTP(w http.ResponseWriter, r *http.Request) {
	// Create a new request to the target server
	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Remove proxy-specific headers
	r.RequestURI = ""

	// Forward the request
	resp, err := client.Do(r)
	if err != nil {
		http.Error(w, "Error forwarding request", http.StatusBadGateway)
		log.Printf("Error forwarding HTTP request: %v", err)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Set status code and copy body
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func (h *ProxyHandler) handleHTTPS(w http.ResponseWriter, r *http.Request) {
	// Extract the target host
	host := r.Host
	if host == "" {
		http.Error(w, "No host in request", http.StatusBadRequest)
		return
	}

	// Dial the target server
	targetConn, err := net.DialTimeout("tcp", host, 10*time.Second)
	if err != nil {
		http.Error(w, "Error connecting to target", http.StatusBadGateway)
		log.Printf("Error dialing target %s: %v", host, err)
		return
	}
	defer targetConn.Close()

	// Hijack the client connection
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, "Error hijacking connection", http.StatusInternalServerError)
		log.Printf("Error hijacking connection: %v", err)
		return
	}
	defer clientConn.Close()

	// Send 200 Connection Established to client
	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// Tunnel data between client and target
	go io.Copy(targetConn, clientConn)
	io.Copy(clientConn, targetConn)
}

func main() {
	proxy := &ProxyHandler{}
	
	server := &http.Server{
		Addr:         ":8080",
		Handler:      proxy,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	log.Println("Starting proxy server on :8080")
	log.Fatal(server.ListenAndServe())
}
