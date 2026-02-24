# http-proxy-go

A production-ready HTTP/HTTPS forward proxy in Go. Zero dependencies beyond the standard library.

## Features

- HTTP forwarding and HTTPS tunneling (CONNECT)
- API-key authentication via custom header
- Target domain allowlist/blocklist
- Source IP/CIDR allowlist
- Structured JSON logging (slog)
- Connection pooling
- TLS listener support
- HTTPS-only target mode
- Graceful shutdown (SIGINT/SIGTERM)
- Health endpoint (`/healthz`)

## Quick Start

```bash
# Build
make build

# Run with defaults (no auth, listen on :8080)
./http-proxy

# Run with auth
PROXY_AUTH_KEY=my-secret-key ./http-proxy

# Run with TLS
PROXY_TLS_CERT=cert.pem PROXY_TLS_KEY=key.pem ./http-proxy
```

## Usage

Configure a client to use the proxy:

```bash
# HTTP target
curl -x http://localhost:8080 http://example.com

# HTTPS target
curl -x http://localhost:8080 https://example.com

# With API key auth
curl -x http://localhost:8080 -H "X-Proxy-Key: my-secret-key" https://example.com

# With TLS listener
curl -x https://localhost:8080 --proxy-cacert ca.pem https://example.com
```

## Configuration

All configuration is via environment variables.

### Server

| Variable | Default | Description |
|---|---|---|
| `PROXY_LISTEN_ADDR` | `:8080` | Listen address |
| `PROXY_READ_TIMEOUT` | `30s` | HTTP read timeout |
| `PROXY_WRITE_TIMEOUT` | `30s` | HTTP write timeout |
| `PROXY_IDLE_TIMEOUT` | `120s` | Keep-alive idle timeout |
| `PROXY_DRAIN_TIMEOUT` | `10s` | Graceful shutdown drain period |

### TLS (proxy listener)

| Variable | Default | Description |
|---|---|---|
| `PROXY_TLS_CERT` | *(empty)* | Path to TLS certificate file |
| `PROXY_TLS_KEY` | *(empty)* | Path to TLS private key file |

Both must be set to enable TLS. Without them, the proxy listens on plain HTTP.

### Authentication

| Variable | Default | Description |
|---|---|---|
| `PROXY_AUTH_ENABLED` | `false` | Enable API-key auth |
| `PROXY_AUTH_HEADER` | `X-Proxy-Key` | Header name for the API key |
| `PROXY_AUTH_KEY` | *(empty)* | Required API key value (setting this auto-enables auth) |

The auth header is stripped before forwarding requests upstream.

### Access Control

| Variable | Default | Description |
|---|---|---|
| `PROXY_ALLOWED_HOSTS` | *(empty)* | Comma-separated target host allowlist |
| `PROXY_BLOCKED_HOSTS` | *(empty)* | Comma-separated target host blocklist |
| `PROXY_ALLOWED_CIDRS` | *(empty)* | Comma-separated source IP/CIDR allowlist |

Empty = no restriction. If both allowed and blocked hosts are set, blocked is checked first.

### Proxy Behavior

| Variable | Default | Description |
|---|---|---|
| `PROXY_HTTPS_ONLY` | `false` | Reject plain HTTP forwarding (only allow CONNECT) |
| `PROXY_DIAL_TIMEOUT` | `10s` | Timeout dialing upstream targets |
| `PROXY_REQUEST_TIMEOUT` | `60s` | HTTP request timeout |

### Logging

| Variable | Default | Description |
|---|---|---|
| `PROXY_LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |

Logs are structured JSON written to stdout.

## Middleware Chain

Requests flow through: **ACL → Auth → Proxy**

- ACL checks source IP and target host before anything else
- Auth validates the API key and strips the header
- Proxy forwards the request or establishes the tunnel

`/healthz` bypasses all middleware.

## Building

```bash
make build    # compile binary
make run      # build and run
make test     # run tests with race detector
make clean    # remove binary
```

## License

MIT
