# httpmirror

An HTTP reverse proxy and caching server that mirrors remote files with optional cloud storage backend support.

## Overview

`httpmirror` is a lightweight HTTP proxy server designed to cache and serve remote files efficiently. It acts as a caching layer between clients and remote HTTP servers, optionally storing cached content in cloud storage backends (S3, MinIO, etc.) for persistent and distributed caching.

## Features

- **HTTP Reverse Proxy**: Proxies HTTP GET and HEAD requests to remote servers
- **Intelligent Caching**: Caches remote files to reduce bandwidth and latency
- **Cloud Storage Backend**: Support for S3-compatible storage backends (via SSS library)
- **CIDN Integration**: Optional integration with Content Infrastructure Delivery Network (CIDN) for distributed blob management
- **Configurable Link Expiry**: Set custom expiration times for signed URLs
- **Health Checking**: Optional sync timeout to verify cached content freshness
- **Flexible Host Mapping**: Support for host-from-first-path routing
- **Retry Mechanism**: Configurable retry logic for failed requests
- **Suffix Blocking**: Block requests for specific file suffixes
- **Allowlist**: Only allow requests for sources matching given host and path patterns

## Allowlist

By default every source is allowed. Set `--allowlist` (comma-separated or repeated) to reject any other source with `403 Forbidden`. The rules use the same `host/path` syntax as [ocimirror](https://github.com/OpenCIDN/ocimirror):

```bash
httpmirror --host-from-first-path \
  --allowlist='github.com/OpenCIDN/**,dl.k8s.io/**' \
  --allowlist-block-message='not in the allowlist'
```

| Rule | Allows |
| --- | --- |
| `example.com/**` | Everything on `example.com` and its subdomains |
| `*.example.com/**` | Everything on subdomains of `example.com` only |
| `example.com/a/**` | Everything under `/a/` |
| `example.com/a/*` | Files directly in `/a/` |
| `example.com/a/file` | That exact path |
| `*/a/**` | Everything under `/a/` on any host |

- A rule needs a path: `example.com` alone matches no file, use `example.com/**`.
- `--block-suffix` still applies to allowed sources.
- Redirects returned by an allowed source are followed even if their target is not in the allowlist.
