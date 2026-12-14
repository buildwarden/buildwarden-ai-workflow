# A vm-mode relay answers its control plane and services only on its build link, so one build cannot end or write into another build on a shared NAT switch

## What and why

On Hyper-V every build's relay VM is on one shared Internal NAT switch. The Go relay listens on :8300 (POST /v1/complete ends a build, /v1/output writes into it) and on :80 and :443 on every interface with no authentication, the relay VM init leaves INPUT open on the NAT interface, and in vm mode the relay refuses only its own build link: build A can send Host: <relay B>:8300 through relay A and end build B with an exit code it picks, write into B's output, or put traffic into B's ledger. The Rust relay binds to the build address only, but its appliance copied the open NAT-side INPUT. Verified in code (buildwarden 848a2027, buildwarden-relay fd8c563), not yet on a live host.

The Go relay binds 8300, 80, 443 and 53 to the build-link address in vm mode, as the Rust relay does: an exception to the Go relay's freeze, for security. tools/relay-vm/init and the relay's appliance/init accept on the NAT interface only established traffic and 8301 until the claim, and drop the rest. The relay guest API gains a GUEST rule that the control plane is reachable from the build link only, with a conformance case; DRV-79 gains one sentence that another build's endpoint reached through the relay's upstream is not the relay answering. Proved natively by two concurrent builds on windows-hyperv.

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- GUEST-57 covers every build-facing service of the guest API (DNS, the proxy, interception and the control plane), and the fix is specified as a security item in terms of the build-link contract: GUEST-57 and DRV-79's sentence. The case is another build tunnelling through its own relay to a guessed or predictable address of this one (q1.1, 2026-12-14).
- The buildwarden and buildwarden-relay entries name buildwarden-specs in `after` (q1.2, 2026-12-14).
- buildwarden-relay pins relay-guest-api at the specs PR's head commit once it merges, with no tag (q1.3, 2026-12-14).
- The item's hosts stay windows-hyperv alone: the shared relay-VM startup script is the relay's implementation choice, and proving each platform's relay image under a real driver is a release integration test, the idea relay-release-image-driver-integration (q1.4, 2026-12-14).

## Decided without Jeff

- The note's What and why and Decided by Jeff were each written three times by the sitting's batch commit; one copy of each is kept, unchanged.
- GUEST-57 binds the relay's own part, serving at the relay's address alone; dropping what reaches that address over another interface is the driver's, as the redirect already is: the suite can test the one and not the host's routing.
- GUEST-57 applies to a relay with a build link (vm and host mode); container mode stays the driver's, as the brief's out_of_scope and GUEST-46 have it.
- The NAT-side firewall admits ESTABLISHED and RELATED, so the ICMP errors of the relay's own upstream connections still arrive, as the FORWARD rule already allows.
- No new flag, boot key or claim field: the vm-mode bind address follows from the claim (RELAY-08).
- buildwarden's spec pins do not move: it pins relay-guest-api v0.1.0, and the trunk's next version carries v0.2.0 cases the frozen Go relay is not held to; the new case runs in buildwarden-relay's CI, and once by hand against the Go relay's relay-vm target.
- The new case joins the appliance's x86_64 smoke set, the only per-PR check that the appliance serves nothing on its upstream address.
- The Go relay's vm-mode start line names its address, since ":8300" would no longer be true.
- The conformance case starts one relay, as every case does: the harness on the relay's upstream side stands in for the other build's relay that tunnels to this relay's upstream address (q1.1), rather than a case that starts two relays; the two-relay version is the windows-hyperv case.

## Merge order

1. buildwarden/buildwarden-specs: GUEST-57 and its case.
2. buildwarden/buildwarden and buildwarden/buildwarden-relay, in either order.
