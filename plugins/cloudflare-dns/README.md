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
- `volcengine` (`dns.volcengineapi.com`, public DNS)
- `route53` (`route53.amazonaws.com`, native AWS SigV4 signing)
- `digitalocean` (`api.digitalocean.com`)
- `hetzner` (`api.hetzner.cloud`, Hetzner Cloud project token)
- `porkbun` (`api.porkbun.com`)
- `webhook` (generic HTTPS webhook / ACME-DNS adapter with strict HTTPS-only and private/loopback/link-local/metadata SSRF guardrails + dial-time IP validation + redirect blocking)

Query names and configured suffixes are normalized (lowercased, trailing dot stripped)
and the longest matching suffix wins. `POST /.nre/providers/dns/token` returns the Token
for Cloudflare mappings and returns `{provider}` only for plugin-managed record providers.
`POST /.nre/providers/dns/records/ensure` and `POST /.nre/providers/dns/records/delete`
ensure `A`/`AAAA`/`TXT` records and delete matching `TXT` values only.
Cloudflare and unmapped suffixes return `404` on the record routes.

All credentials are written once into the host Vault on create or rotate and are never
stored in plugin state or echoed in lists, status, errors, UI projections, or audit logs.

## Volcengine public DNS

In 新增映射, select 火山引擎云解析 DNS and enter the public zone name
(for example, `example.com`, without a wildcard), AccessKey ID and Secret Access Key.
Use a dedicated IAM user with access to the target zone. The adapter calls
[`ListZones`](https://docs.volcengine.com/docs/traffic-route-dns-suite/list-zones?lang=zh),
[`ListRecords`](https://docs.volcengine.com/docs/traffic-route-dns-suite/list-records?lang=zh),
`CreateRecord`, `UpdateRecord` and `DeleteRecord` using API version `2018-08-01`.
It discovers the zone ID by exact name and manages the default line only.
The minimum TTL is 600 seconds for free zones, 300 for professional zones and
60 for enterprise zones. Lower requested values are raised to the plan minimum.

## Compatibility and verification

DNSPod International resolves the numeric domain ID through `Domain.Info`
before using `Record.*`. DNSPod China accepts the domain name directly.
For migrated Hetzner zones, rotate the mapping to a read/write project token
from [Hetzner Console](https://docs.hetzner.com/networking/dns/migration-to-hetzner-console/features-and-differences/).
Legacy DNS Console tokens cannot authorize Cloud API requests.

Run `go test -count=1 ./plugins/cloudflare-dns ./testing/integration/cloudflare-dns`
for local HTTP fixtures, Vault routing and the Volcengine SDK signature vectors.
The Webhook option needs a compatible HTTPS adapter. Saving a mapping only
stores credentials. To verify a live integration, use a delegated test zone,
ensure a unique TXT value, check the authoritative nameserver, then delete
that exact value and verify that other values remain.
