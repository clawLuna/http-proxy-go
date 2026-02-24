package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all proxy configuration.
type Config struct {
	// Server
	ListenAddr   string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	DrainTimeout time.Duration

	// Auth
	AuthEnabled bool
	AuthHeader  string
	AuthKey     string

	// ACL
	AllowedHosts  []string // empty = allow all
	BlockedHosts  []string
	AllowedCIDRs  []string // source IP allowlist; empty = allow all

	// Logging
	LogLevel string // debug, info, warn, error

	// TLS (proxy listener)
	TLSCert string // path to TLS cert file
	TLSKey  string // path to TLS key file

	// Proxy
	HTTPSOnly      bool // reject plain HTTP forwarding, only allow CONNECT
	DialTimeout    time.Duration
	RequestTimeout time.Duration
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		ListenAddr:     ":8080",
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    120 * time.Second,
		DrainTimeout:   10 * time.Second,
		TLSCert:        "",
		TLSKey:         "",
		HTTPSOnly:      false,
		AuthEnabled:    false,
		AuthHeader:     "X-Proxy-Key",
		AuthKey:        "",
		AllowedHosts:   nil,
		BlockedHosts:   nil,
		AllowedCIDRs:   nil,
		LogLevel:       "info",
		DialTimeout:    10 * time.Second,
		RequestTimeout: 60 * time.Second,
	}
}

// LoadFromEnv overlays environment variables onto the config.
func (c *Config) LoadFromEnv() {
	if v := os.Getenv("PROXY_LISTEN_ADDR"); v != "" {
		c.ListenAddr = v
	}
	if v := os.Getenv("PROXY_READ_TIMEOUT"); v != "" {
		c.ReadTimeout = parseDuration(v, c.ReadTimeout)
	}
	if v := os.Getenv("PROXY_WRITE_TIMEOUT"); v != "" {
		c.WriteTimeout = parseDuration(v, c.WriteTimeout)
	}
	if v := os.Getenv("PROXY_IDLE_TIMEOUT"); v != "" {
		c.IdleTimeout = parseDuration(v, c.IdleTimeout)
	}
	if v := os.Getenv("PROXY_DRAIN_TIMEOUT"); v != "" {
		c.DrainTimeout = parseDuration(v, c.DrainTimeout)
	}
	if v := os.Getenv("PROXY_TLS_CERT"); v != "" {
		c.TLSCert = v
	}
	if v := os.Getenv("PROXY_TLS_KEY"); v != "" {
		c.TLSKey = v
	}
	if v := os.Getenv("PROXY_HTTPS_ONLY"); v != "" {
		c.HTTPSOnly = parseBool(v)
	}
	if v := os.Getenv("PROXY_AUTH_ENABLED"); v != "" {
		c.AuthEnabled = parseBool(v)
	}
	if v := os.Getenv("PROXY_AUTH_HEADER"); v != "" {
		c.AuthHeader = v
	}
	if v := os.Getenv("PROXY_AUTH_KEY"); v != "" {
		c.AuthKey = v
		if c.AuthKey != "" {
			c.AuthEnabled = true
		}
	}
	if v := os.Getenv("PROXY_ALLOWED_HOSTS"); v != "" {
		c.AllowedHosts = splitCSV(v)
	}
	if v := os.Getenv("PROXY_BLOCKED_HOSTS"); v != "" {
		c.BlockedHosts = splitCSV(v)
	}
	if v := os.Getenv("PROXY_ALLOWED_CIDRS"); v != "" {
		c.AllowedCIDRs = splitCSV(v)
	}
	if v := os.Getenv("PROXY_LOG_LEVEL"); v != "" {
		c.LogLevel = strings.ToLower(v)
	}
	if v := os.Getenv("PROXY_DIAL_TIMEOUT"); v != "" {
		c.DialTimeout = parseDuration(v, c.DialTimeout)
	}
	if v := os.Getenv("PROXY_REQUEST_TIMEOUT"); v != "" {
		c.RequestTimeout = parseDuration(v, c.RequestTimeout)
	}
}

// Validate checks for configuration errors.
func (c *Config) Validate() error {
	if c.AuthEnabled && c.AuthKey == "" {
		return fmt.Errorf("auth is enabled but PROXY_AUTH_KEY is empty")
	}
	if (c.TLSCert == "") != (c.TLSKey == "") {
		return fmt.Errorf("both PROXY_TLS_CERT and PROXY_TLS_KEY must be set (or neither)")
	}
	return nil
}

// TLSEnabled returns true if TLS cert and key are configured.
func (c *Config) TLSEnabled() bool {
	return c.TLSCert != "" && c.TLSKey != ""
}

func parseDuration(s string, fallback time.Duration) time.Duration {
	// Try as Go duration first (e.g. "30s", "5m")
	if d, err := time.ParseDuration(s); err == nil {
		return d
	}
	// Try as plain seconds
	if secs, err := strconv.Atoi(s); err == nil {
		return time.Duration(secs) * time.Second
	}
	return fallback
}

func parseBool(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "true" || s == "1" || s == "yes"
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
