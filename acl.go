package main

import (
	"log/slog"
	"net"
	"net/http"
	"strings"
)

// ACLMiddleware enforces source IP and target host restrictions.
func ACLMiddleware(cfg *Config, logger *slog.Logger, next http.Handler) http.Handler {
	var allowedNets []*net.IPNet
	for _, cidr := range cfg.AllowedCIDRs {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			// Try as single IP
			ip := net.ParseIP(cidr)
			if ip != nil {
				mask := net.CIDRMask(128, 128)
				if ip.To4() != nil {
					mask = net.CIDRMask(32, 32)
				}
				ipNet = &net.IPNet{IP: ip, Mask: mask}
			} else {
				logger.Warn("invalid CIDR in allowlist, skipping", "cidr", cidr)
				continue
			}
		}
		allowedNets = append(allowedNets, ipNet)
	}

	allowedHosts := toSet(cfg.AllowedHosts)
	blockedHosts := toSet(cfg.BlockedHosts)

	// If nothing to enforce, passthrough
	if len(allowedNets) == 0 && len(allowedHosts) == 0 && len(blockedHosts) == 0 {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check source IP
		if len(allowedNets) > 0 {
			srcIP := net.ParseIP(clientIP(r))
			if srcIP == nil || !isAllowedIP(srcIP, allowedNets) {
				logger.Warn("source IP blocked",
					"client", clientIP(r),
					"method", r.Method,
					"host", r.Host,
				)
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
		}

		// Check target host
		targetHost := extractHost(r.Host)
		if len(blockedHosts) > 0 {
			if _, blocked := blockedHosts[strings.ToLower(targetHost)]; blocked {
				logger.Warn("target host blocked",
					"client", clientIP(r),
					"target", targetHost,
				)
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
		}
		if len(allowedHosts) > 0 {
			if _, allowed := allowedHosts[strings.ToLower(targetHost)]; !allowed {
				logger.Warn("target host not in allowlist",
					"client", clientIP(r),
					"target", targetHost,
				)
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func isAllowedIP(ip net.IP, nets []*net.IPNet) bool {
	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func extractHost(hostPort string) string {
	host, _, err := net.SplitHostPort(hostPort)
	if err != nil {
		return hostPort // no port, return as-is
	}
	return host
}

func toSet(items []string) map[string]struct{} {
	if len(items) == 0 {
		return nil
	}
	m := make(map[string]struct{}, len(items))
	for _, item := range items {
		m[strings.ToLower(strings.TrimSpace(item))] = struct{}{}
	}
	return m
}
