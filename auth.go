package main

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
)

// AuthMiddleware validates API key from the configured header.
func AuthMiddleware(cfg *Config, logger *slog.Logger, next http.Handler) http.Handler {
	if !cfg.AuthEnabled {
		return next
	}

	expectedKey := []byte(cfg.AuthKey)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get(cfg.AuthHeader)
		if key == "" || subtle.ConstantTimeCompare([]byte(key), expectedKey) != 1 {
			logger.Warn("auth rejected",
				"client", clientIP(r),
				"method", r.Method,
				"host", r.Host,
			)
			http.Error(w, "Proxy Authentication Required", http.StatusProxyAuthRequired)
			return
		}

		// Remove auth header before forwarding
		r.Header.Del(cfg.AuthHeader)
		next.ServeHTTP(w, r)
	})
}
