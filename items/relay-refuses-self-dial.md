# The relay bounds its upstream dials in a VM as in host mode

## What and why

Saved on 2026-12-14 while scoping the build-link items, and scoped on 2026-12-23 because vz is to move its relay into a VM (vz-relay-vm). In the spike a build reached the Mac's services on its NAT, LAN and alias addresses, on any port, through the relay's proxy. Host mode refuses the private ones.

As saved: Widened on Jeff's word on 2026-12-14, while scoping the
build-link items: both relays, in vm mode, carry the build's requests to the
host's LAN and to provider metadata (169.254.169.254), since GUEST-46 asks only
a host-mode relay to refuse private, link-local and metadata destinations
(Go: cmd/relay/main.go vm mode has no SSRF filter, relay/proxy.go refuses only
the build link; Rust: crates/relay-core/src/upstream.rs Egress holds only the
link; neither relay-VM init filters OUTPUT). DRV-79 counts what the relay
carries upstream as the relay answering, and the relay records it, so this is a
policy question rather than a breach of the build-link guarantee. Container
mode stays the driver's to bound (build-link-container). The cross-build reach
of a relay's control plane on a shared switch is relay-control-plane-build-link.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: the vz driver's relay in a Linux VM" (https://claude.ai/artifact/KiwGqYrz4LDkJwojaazLZ2),
  approved on a card.
- 2026-12-23: every relay VM refuses these addresses, on every VM driver, with exceptions an operator can list, such as a LAN mirror.
- 2026-12-23: a repository's own `./warden.toml` may set the exceptions, as any config file
  warden reads may set any other setting (q1).
- 2026-12-23: a bad entry stops only the runs that use the setting (`build`, `shell`,
  `doctor` with a VM driver), as UX-08 asks, not every command as the file loads (q2).

## Decided without Jeff

- The Go relay does not get the rule and stays held to `relay-claim` and `relay-guest-api`
  v0.1.0. Each VM driver's gap therefore closes when it adopts the Rust relay, and until
  then a build that sets the exceptions stops with an error that says so.
- The rule and its exceptions are the same in vm and host mode.
- The claim's field is `upstream_allow` and warden's setting `[vm] upstream_allow`, beside
  `[vm] dns`: IPv4 addresses and networks, every port. An entry must be private, link-local
  or a metadata address, so `0.0.0.0/0` is refused.
- The relay's own requests, to its resolvers and to a `collector_url`, are not held to it.
- `cmd/collector` gets `-upstream-allow`.
- `network-isolation.md` says a metadata service is unreachable in VM modes. It is not
  today, and the page is put right here.
- The conformance harness holds a private range of its own, 10.20.30.0/24, where nothing
  listens, so that a dial to a listed address is refused at once. On macOS that dial goes to
  the test machine's own network; the harness's README says so.
- `100.100.100.200/32` is taken as `100.100.100.200` is, and GUEST-46 says that an IPv4
  address mapped into IPv6 is held to the IPv4 rule.
- All seven specifications require the harness at v0.3.0-dev.4, as relay-minimal-vm's do on
  the trunk. That version has no tag yet, so it is still the next one, and the
  specifications' release check refuses any other. See "Merge order" for its tag.
- A prefix length with a leading zero, such as `10.0.0.0/08`, is refused in `upstream_allow`
  and in `build_link`, as the claim's schema has both; the relay took it in `build_link` before.
- The Go relay refuses `upstream_allow` as an unknown field because `relaycfg` adds it only
  to what a claimant sends.

## Merge order

buildwarden-specs with a merge commit, not a squash (the relay's pins name its head by
commit), then buildwarden-relay, buildwarden. Jeff makes the specifications' development tags
after the first: `conformance/v0.3.0-dev.4` first, one set for this item and
relay-minimal-vm together. The other six are bootstrap-config/v0.2.0-dev.2,
collector-inputs/v0.2.0-dev.2, collector-outputs/v0.2.0-dev.3, relay-claim/v0.2.0-dev.3,
relay-guest-api/v0.2.0-dev.2 and relay-release-forms/v0.1.0-dev.3, pushed one at a time
(GitHub starts no run when more than three arrive in one push). The relay's pins then move
from the commit to the tags in buildwarden-relay#18, before it merges. If `conformance/v0.3.0-dev.4` is tagged on the trunk before
buildwarden-specs#23 merges, that branch has to move to v0.3.0-dev.5 first.

## For the designer

- The rule is in relay-core's `upstream.rs`: `Egress.frames` turns the host ranges on (`host_refused`).
- kit-relay-release changes warden's claim too (`upstream_ca_certs`): build on it, not beside it.
- The title also names loopback and the relay's own addresses in every mode. The brief leaves container mode out.
- qemu, hyperv and firecracker state the shared NAT's reach as the relay's limit in their guides, and their build-link programs report it as `relay-side`. Each driver's text changes when it adopts the relay, not here.
- The conformance suite's own upstream must stay reachable in vm mode.
- The Go relay has no such rule in vm mode and is retired at M6: settle which specification version it is held to.
