# AGENTS.md — http-proxy-go

## What this is
Production-ready HTTP/HTTPS forward proxy in Go. Supports API-key auth, domain/IP ACLs, structured JSON logging, graceful shutdown, and connection pooling.

## Stack
- Go 1.25, stdlib only (no external deps)
- slog for structured logging (JSON to stdout)
- Config via environment variables (PROXY_* prefix)

## File layout
- `main.go` — entrypoint, server lifecycle, graceful shutdown, health endpoint, logger setup
- `proxy.go` — ProxyHandler (HTTP forwarding + HTTPS CONNECT tunneling), hop-by-hop header stripping, connection pooling via shared Transport
- `config.go` — Config struct, env var loading, validation, defaults
- `auth.go` — API-key auth middleware (constant-time compare, configurable header)
- `acl.go` — Source IP CIDR allowlist + target host allowlist/blocklist middleware
- `Makefile` — build, run, test, clean

## Config (env vars)
| Var | Default | Description |
|---|---|---|
| PROXY_LISTEN_ADDR | :8080 | Listen address |
| PROXY_AUTH_ENABLED | false | Enable API-key auth |
| PROXY_AUTH_HEADER | X-Proxy-Key | Header name for API key |
| PROXY_AUTH_KEY | (empty) | Required API key value |
| PROXY_ALLOWED_HOSTS | (empty) | CSV target host allowlist |
| PROXY_BLOCKED_HOSTS | (empty) | CSV target host blocklist |
| PROXY_ALLOWED_CIDRS | (empty) | CSV source IP/CIDR allowlist |
| PROXY_LOG_LEVEL | info | debug/info/warn/error |
| PROXY_DIAL_TIMEOUT | 10s | Upstream dial timeout |
| PROXY_REQUEST_TIMEOUT | 60s | HTTP request timeout |
| PROXY_DRAIN_TIMEOUT | 10s | Graceful shutdown drain |

## Build & run
```bash
make build && ./http-proxy
# or
PROXY_AUTH_KEY=mykey make run
```

## Decisions & gotchas
- Middleware chain order: ACL → Auth → Proxy
- Auth header is stripped before forwarding
- CONNECT tunnel uses half-close pattern to avoid goroutine leaks
- /healthz bypasses all middleware (sits on mux before proxy handler)
