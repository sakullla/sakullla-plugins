# Multi-DNS Credential Center (`cloudflare-dns`)

This control-plane Go RPC plugin preserves its canonical plugin ID (`cloudflare-dns`),
resource group (`resource-group/cloudflare-dns`), and Vault `secret_ref` / `mapping-catalog`
schema for zero-break upgrades while serving as the Multi-DNS Credential Center.

One domain suffix binds one provider:
- `cloudflare` (default when a legacy saved mapping omits `provider`)
- `aliyun` (`alidns.aliyuncs.com`)
- `dnspod-cn` (`dnsapi.cn`)
- `dnspod-com` (`api.dnspod.com`)
- `tencent-dns` (`dnspod.tencentcloudapi.com`)
- `route53` (`route53.amazonaws.com`, native AWS SigV4 signing)
- `digitalocean` (`api.digitalocean.com`)
- `hetzner` (`dns.hetzner.com`)
- `porkbun` (`api.porkbun.com`)
- `webhook` (generic HTTPS webhook / ACME-DNS adapter with strict HTTPS-only and private/loopback/link-local/metadata SSRF guardrails + dial-time IP validation + redirect blocking)

Query names and configured suffixes are normalized (lowercased, trailing dot stripped)
and the longest matching suffix wins. `POST /.nre/providers/dns/token` returns the Token
for Cloudflare mappings and returns `{provider}` only for plugin-managed record providers.
`POST /.nre/providers/dns/records/ensure` and `POST /.nre/providers/dns/records/delete`
create, update, or remove `A`/`AAAA`/`TXT` records for all non-Cloudflare providers;
Cloudflare and unmapped suffixes return `404`.

All credentials are written once into the host Vault on create or rotate and are never
stored in plugin state or echoed in lists, status, errors, UI projections, or audit logs.
