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

## For the designer

- The rule is in relay-core's `upstream.rs`: `Egress.frames` turns the host ranges on (`host_refused`).
- kit-relay-release changes warden's claim too (`upstream_ca_certs`): build on it, not beside it.
- The title also names loopback and the relay's own addresses in every mode. The brief leaves container mode out.
- qemu, hyperv and firecracker state the shared NAT's reach as the relay's limit in their guides, and their build-link programs report it as `relay-side`. Each driver's text changes when it adopts the relay, not here.
- The conformance suite's own upstream must stay reachable in vm mode.
- The Go relay has no such rule in vm mode and is retired at M6: settle which specification version it is held to.
