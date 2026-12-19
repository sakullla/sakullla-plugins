# Reverse L4 plugin

A control-plane management plugin for reverse layer-4 tunnel mappings. One
mapping publishes an internal TCP or UDP service through two host-owned
effects:

- the entry side is an ordinary host L4 rule on the publicly reachable entry
  agent (created through the generic `l4.rule` host capability), so mappings
  inherit host L4 features (PROXY Protocol decode/send, inline source IP ACL,
  optional TCP TLS SNI routing, access logs, and per-rule connection/idle
  limits) and appear in the host rule list with plugin attribution;
- the exit side is a host-managed reverse channel (generic `channel.reverse`
  capability): the outbound-only exit agent dials the entry agent, traffic
  accepted by the rule is bridged back over that channel, and the exit agent
  forwards it to one or more configured backend targets (`failover` or
  `round_robin`). Identity and encryption are enforced by the host PKI; there
  is no plaintext or unauthenticated option.

The plugin owns only the mapping catalog and its orchestration. Mapping
records live in durable plugin state (`state.get`/`state.put`), are created
from the management page with zero plugin configuration, and every mutation
drives the host effects with idempotent operation ids derived from the mapping
revision, so retries converge without orphan rules or channels. Permanent L4
rule rejections (such as port conflicts) deterministically release unreferenced
orphan reverse-channel sessions. Disabling a mapping disables its rule and
tears the channel down while keeping the record; enabling re-ensures the
channel and re-points the rule; deleting removes all of them. A mapping may
optionally reference unique user-managed relay listeners to route the channel
through a relay chain; without a reference the exit agent dials the entry
agent directly.

The public entry accepts a single `listen_host`, matching the host L4 rule.
It defaults to `0.0.0.0` (including older mappings without the field); a
specific local address or `::` may be selected. This configures the public
service listener, not the reverse-channel ingress or loopback bridge.

## Management page

The plugin declares the generic `ui.route` extension point with `ui.nav`
metadata, so an installed and enabled plugin gets a panel navigation entry
mounted at `/panel-api/plugins/reverse-l4/`. The page is served from canonical
`assets/` paths by the plugin process itself on the host-provisioned private
UI endpoint and carries the full mapping lifecycle: create, update, clone,
enable, disable, on-demand backend health probe (`POST /api/mappings/{id}/probe`),
and confirmed delete.

The console displays a KPI runtime summary (mapping counts, online channels,
aggregated active connections, and cumulative traffic), manual refresh and
visibility-aware auto polling, multi-dimensional search/filter/sort, card and
compact table views, one-click public entry and ID copy, and per-mapping local
loading states. Live telemetry and active backend probing degrade gracefully on
older agents that do not advertise `channel.reverse.v2`. Management RPC calls
are authenticated by the actor / resource-group / operation-key / write-access
(`X-NRE-Can-Write`) headers the panel injects; calls without an actor identity
are rejected, and read-only actors cannot execute write mutations.
