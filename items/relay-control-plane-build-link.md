# A vm-mode relay answers its control plane and services only on its build link, so one build cannot end or write into another build on a shared NAT switch

## What and why

On Hyper-V every build's relay VM is on one shared Internal NAT switch. The Go relay listens on :8300 (POST /v1/complete ends a build, /v1/output writes into it) and on :80 and :443 on every interface with no authentication, the relay VM init leaves INPUT open on the NAT interface, and in vm mode the relay refuses only its own build link: build A can send Host: <relay B>:8300 through relay A and end build B with an exit code it picks, write into B's output, or put traffic into B's ledger. The Rust relay binds to the build address only, but its appliance copied the open NAT-side INPUT. Verified in code (buildwarden 848a2027, buildwarden-relay fd8c563), not yet on a live host.

The Go relay binds 8300, 80, 443 and 53 to the build-link address in vm mode, as the Rust relay does: an exception to the Go relay's freeze, for security. tools/relay-vm/init and the relay's appliance/init accept on the NAT interface only established traffic and 8301 until the claim, and drop the rest. The relay guest API gains a GUEST rule that the control plane is reachable from the build link only, with a conformance case; DRV-79 gains one sentence that another build's endpoint reached through the relay's upstream is not the relay answering. Proved natively by two concurrent builds on windows-hyperv.

## Decided by Jeff

- This fix is its own item, filed from the build-link scoping and blocking build-link-hyperv; the Go relay's change is an exception to its freeze, for security (2026-12-14).
- GUEST-57 covers every build-facing service of the guest API (DNS, the proxy, interception and the control plane), and the fix is specified as a security item in terms of the build-link contract: GUEST-57 and DRV-79's sentence. The case is another build tunnelling through its own relay to a guessed or predictable address of this one (q1.1, 2026-12-14).
- The buildwarden and buildwarden-relay entries name buildwarden-specs in `after` (q1.2, 2026-12-14).
- buildwarden-relay pins relay-guest-api at the specs PR's head commit once it merges, with no tag (q1.3, 2026-12-14).
- buildwarden-relay moves all five conformance pins and parity/driver's harness line to 3619a2c, so that every pin names one commit and GUEST-57's case runs in its CI (q2, 2026-12-16).
- The item's hosts stay windows-hyperv alone: the shared relay-VM startup script is the relay's implementation choice, and proving each platform's relay image under a real driver is a release integration test, the idea relay-release-image-driver-integration (q1.4, 2026-12-14).
- Both system-level proofs are release testing, for their cost and hardware: the conformance case runs against the appliances in qualification.yml, not the per-PR smoke set, and the two-build windows-hyperv case goes to relay-release-image-driver-integration; the item names no host (final design review, 2026-12-16).

## Decided without Jeff

- The note's What and why and Decided by Jeff were each written three times by the sitting's batch commit; one copy of each is kept, unchanged.
- GUEST-57 binds the relay's own part, serving at the relay's address alone; dropping what reaches that address over another interface is the driver's, as the redirect already is: the suite can test the one and not the host's routing.
- GUEST-57 applies to a relay with a build link (vm and host mode); container mode stays the driver's, as the brief's out_of_scope and GUEST-46 have it.
- The NAT-side firewall admits ESTABLISHED and RELATED, so the ICMP errors of the relay's own upstream connections still arrive, as the FORWARD rule already allows.
- No new flag, boot key or claim field: the vm-mode bind address follows from the claim (RELAY-08).
- buildwarden's spec pins do not move: it pins relay-guest-api v0.1.0, and the trunk's next version carries v0.2.0 cases the frozen Go relay is not held to; the new case runs in buildwarden-relay's CI, and once by hand against the Go relay's relay-vm target.
- The Go relay's vm-mode start line names its address, since ":8300" would no longer be true.
- The Go relay's vm-mode bind is a field of relay.Config, BindSelfIP, which vm mode's start step sets beside SelfIP; container and host mode leave it false. Not a flag or config key: no operator sees it.
- GUEST-57 sits in a new Transport subsection, "On the build link alone", after "On a frame link"; GUEST-2 and its kernel-interface subsection stay as they were but for the note on the Go relay's binds.
- The case reuses the suite's withBuildLink Applies (a build_link declared, not container mode), whose not-applicable reason now names the build link rather than refusals; it waits quiet (1 s) for each of the five answers, as cases do for an answer the relay must not give.
- buildwarden carries two Tier1-Allow trailers: GLOBAL-08 for relay/ (its relay-guest-api pin does not move, by decision 10) and RELAY-05 for driver-contract/v1.md (one prose sentence, no schema change, as for DRV-79 itself).
- The new case was run by hand from the specs branch against buildwarden's tools/conformance/targets/relay-vm.toml: it fails against the trunk's Go relay (TCP 53, 80, 443, 8300 and UDP 53 answer at 100.64.0.1, its claim endpoint's address) and passes against the branch's. It passes as well against relay-native's conformance/targets/relay-vm.toml in buildwarden-relay, run the same way.
- With the pins (q2), xtask's `INTERIM`, the one commit `cargo xtask conformance` lets a pin name while no tag is made, moves from 7e189d1 to 3619a2c: the check still admits one commit, now this item's. Run so in this environment, every suite passes against relay-vm.toml, GUEST-57's case among them.
- The conformance case starts one relay, as every case does: the harness on the relay's upstream side stands in for the other build's relay that tunnels to this relay's upstream address (q1.1), rather than a case that starts two relays; the two-relay version is the windows-hyperv case.

## Merge order

1. buildwarden/buildwarden-specs: GUEST-57 and its case.
2. buildwarden/buildwarden and buildwarden/buildwarden-relay, in either order.
