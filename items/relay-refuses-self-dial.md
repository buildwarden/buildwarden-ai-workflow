# The relay bounds its upstream dials in every mode

## What and why

Saved for scoping. Widened on Jeff's word on 2026-12-14, while scoping the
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
