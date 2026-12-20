# The hyperv driver enforces and proves the build-link guarantee S3 defines, in its own native validation

## What and why

S3 put the build-link guarantee into the driver contract (DRV-79 to DRV-83): only the build's own relay answers the build; each configuration is by construction or by configuration; the driver's docs state it; a per-build check refuses with a fixable error and a privileged doctor reports every part; native cases 1 to 4 prove it. The Hyper-V driver meets part of it: durable slots are re-verified each build (VerifyNetwork, checkSlotAdapters), but no class is documented; ephemeral and delegate are meant to be by construction yet rest on COM1 wired to a host pipe, integration services (KVP puts the host name into the guest) and the reuse of an existing switch of the build's name; and kept running builds share the NAT switch with later ones.

In the extracted repository, in this order: classify each configuration; fix the driver-side holes; the per-build check and doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4. buildwarden's docs/development/bootstrap.md mapping row names the class, as a second work entry. Ephemeral and delegate settled as by construction or by configuration with those parts named; durable slots by configuration; cases 2 and 3 include a build kept running and its relay on the shared NAT switch.

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- q1, 2026-12-18: "1b, 2a, 3a". Both configurations (the service's NAT, a durable network's NAT) are by construction: the shared NAT is relay-side and Hyper-V sockets are a platform channel, each named in the guide, with no part, per-build check or doctor part for them; the build VM gets no COM port; buildwarden's entry is after the driver repository's.
- q2, 2026-12-18: "Run both, swapping NATs": the native round runs make build-link on the service's NAT, then Jeff, elevated, swaps to a durable buildlink NAT, reruns with BUILD_LINK_NETWORK=buildlink, and restores the host's NAT.
- q3, 2026-12-20: "silence passes for link-local only": a link line for a 169.254.0.0/16 target also passes when nothing answers on any protocol, since a Windows guest treats that range as on-link and ARPs for it on the build's switch, and the line says why; every other link address must still answer exactly as 192.0.2.1. Jeff: with it, the round at c199af6 "actually did fully pass", and the change is small enough not to want a full build/review/validation cycle again.

## Decided without Jeff

- The configurations are the extracted driver's: one way to make a build's network (the service's), on the service's NAT or a durable network's NAT. The brief's "ephemeral" and "durable slots" are the copy left in buildwarden, which k3-hyperv-binary did not move (Jeff's "No slots"), so there is nothing of them to classify here; the guide says so.
- Hyper-V's management (VMConnect, the synthetic keyboard, connecting an adapter) is named in the guide as the build's own user's control of its VMs, not a path that answers: a build's user must be in Hyper-V Administrators to run it at all, as a process of the same user can reach a qemu build's QEMU.
- The build VM's integration services are all off, read back before it starts: a build uses none of them, and Key-Value Pair Exchange and Guest Service Interface are host channels into the guest. The prepare VM keeps them: it runs outside any build and reports its progress over Key-Value Pair Exchange.
- A build whose switch the service found rather than created is refused before any VM: a switch made before the build asked for it is not made for it (DRV-80).
- An `--image` chain is read and refused where an element is off a local volume or in a hyperv build's work directory, as Jeff decided for qemu's `--image` (build-link-qemu, q1 and q2): a kept build's overlay would show a later build what it wrote, and a parent on a share is served by an endpoint beyond the relay.
- The relay VM keeps its COM1: it is the relay's console, no path of the build environment, and its init reads nothing from it.
- The shared NAT's reach through a relay (the host's vNIC, the LAN, metadata) is the relay's limit, named in the guide and reported `relay-side`, as for qemu and vz; bounding it is relay-refuses-self-dial.
- The native program follows the qemu and container programs Jeff reviewed: a case that cannot run fails, never a pass; exit 0, 1 or 2; the evidence under `dist\build-link-evidence\<UTC time>\` by default; case 1's ledger check covers the HTTPS and HTTP fetches only, since the ledger records no name lookups (Jeff's answer to build-link-firecracker q2.2).
- The Hyper-V socket line of case 2 fails on a connection the host accepts, as vz's case 2 fails on a VM socket that opens: by construction names the channel, and the native case still shows that nothing on the validation host answers there. A refusal, a time-out or a socket family the guest cannot open passes, with the error kept as evidence.
- `make build-link` takes the configuration from `BUILD_LINK_NETWORK` (none: the service's NAT), and its first line and the evidence name it, so that one program proves each configuration DRV-83 asks for; Jeff chose to run both in a round, swapping NATs (q2).
- `make build-link` exits as make does: the program's own exit (0, 1 when a line fails, 2 when it cannot start) is make's "Error 1" or "Error 2" line, and make itself then exits 2; the design gave the program's codes as the target's.
- Case 1's control plane is the probe's result posted as the artifact `result.json` through the relay: the result the program reads is the evidence that the control plane answered.
- The round's last elevated step removes the durable network and leaves the host with no NAT: the service makes its own again at the next build, so the host's NAT is as the round found it once a build runs, not at the round's end.
- The build VM's read-back before its start covers its COM ports as well as its integration services: a port wired to a host path refuses the start as a service that is on does.
- The probe asks every through-relay and relay-side URL at the relay's port 80, with the target's address and port in its Host, all at once within 180 s, as vz's probe does: dialled directly, as first built, only port 80 reached the relay and the first native round read no 502 (design: "through the relay ... each answer 502").
- The link's TCP try is an HTTP request on port 80 for a name that resolves nowhere, which the relay takes on every address, its own included, so each answers with the relay's own response as the design says; the UDP try stays on the listeners' port (f1). On the listeners' port the relay's own address refused where 192.0.2.1 timed out (f5), and a direct path now differs from the reference's answer however the host drops it.

## Merge order

1. buildwarden/buildwarden-driver-hyperv, `feat/build-link-hyperv`: the guide's "The build link" and the driver's changes.
2. buildwarden/buildwarden, `feat/build-link-hyperv`: the mapping row, which links to that section.
