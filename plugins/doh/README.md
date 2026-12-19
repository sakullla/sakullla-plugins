# DoH plugin

DoH is an Agent-scoped, zero-configuration HTTP backend provider. The `default`
provider serves:

- RFC 8484 DNS over HTTPS at `/dns-query` (`GET` and `POST`, `application/dns-message`)
- Standard DNS JSON API at `/resolve?name=<domain>&type=<RRType>` (and `GET /dns-query?name=...` with `Accept: application/dns-json`)
- An interactive bilingual (`zh-CN` / `en-US`), standalone light/dark setup & online DNS diagnostic page at `/` with pure-frontend `.mobileconfig` generation and SVG QR codes

## Capabilities

- **Upstream transport pooling & certificate caching**: reuses TCP, DoT (TLS), DoH3 (HTTP/3), and DoQ (QUIC) connections per generation; caches verified DNSCrypt v2 resolver certificates (supporting both XSalsa20-Poly1305 and XChaCha20-Poly1305); falls back from truncated UDP (`TC=1`) to TCP automatically.
- **Protocol compliance & routing**: subnet-masked ECS cache keys with private/loopback IP filtering (opt-out supported), RFC 8484 `Cache-Control: max-age=<ttl>`, pass-through of SOA-less negative responses and upstream DNS error codes (`SERVFAIL`/`REFUSED`/`FORMERR`/`NOTIMP`), multi-domain split routing (`[/a.com/b.com/]`), full `sdns://` stamp validation (bootstrap IPs & cert hashes), `failover`/`fastest`/`parallel` upstream routing with exponential failure backoff, and graceful cache failure fallback.
- **Optional static rules (disabled by default)**: `hosts`, `rewrites` (CNAME with cycle detection), and `block_domains` (`nxdomain` or `zero_ip`).

The plugin runs entirely in its own process. The Host owns the private provider
socket, generation credential, readiness checks, request authority, and the
public HTTP+TLS listener. The plugin does not open a public HTTP or TLS port.
