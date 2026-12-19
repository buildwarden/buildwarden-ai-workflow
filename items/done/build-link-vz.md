# The vz driver enforces and proves the build-link guarantee S3 defines, in its own native validation

## What and why

S3 put the build-link guarantee into the driver contract (DRV-79 to DRV-83): only the build's own relay answers the build; each configuration is by construction or by configuration; the driver's docs state it; a per-build check refuses with a fixable error and a privileged doctor reports every part; native cases 1 to 4 prove it. The vz driver is by construction (one socketpair NIC to a host-mode relay with SSRF on), but its class and parts are not documented and DRV-83 has not been run for it.

In the extracted repository, in this order: classify each configuration; fix the driver-side holes; the per-build check and doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4. buildwarden's docs/development/bootstrap.md mapping row names the class, as a second work entry. Mostly docs and cases 1 to 4; case 2 expects the guest's own services (launchd, mDNS, softwareupdate) to send traffic before warden-boot, all of it to the relay.

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- buildwarden's work entry merges after the driver repository's, whose guide section its mapping row links to (q1, 2026-12-18).
- Without `BUILD_LINK_OUT`, `make build-link` keeps its evidence in a new directory `build-link-<UTC time>-<random>` in the host's temporary directory (`$TMPDIR`), which it names when it starts and ends (q2.1, 2026-12-18).
- Case 1 checks that the ledger verifies and records the HTTPS fetch and the HTTP fetch, each as its own complete channel; the ledger records no name lookup or control-plane request, so those are proved by the relay's answer alone (q2.2, 2026-12-18).
- Case 2's traffic before warden-boot is judged on the NIC's counters and the DHCP lease in `relay.log`; the ledger is evidence only, since what macOS sends before warden-boot varies by version and network (q2.3, 2026-12-18).
- Case 3 has no marker in `/`, the read-only system volume: the markers are in `/tmp`, `/var/tmp`, `/Users/Shared` and the home, and the NVRAM variable, and every one must be written (q2.4, 2026-12-18).
- Case 2's device line accepts exactly the virtual Mac's five platform devices beside the build's own, by vendor and device ID, from a snapshot dated 2026-12-18 (guest macOS 27.2.1) kept in `tools/build-link/platform-devices.json`; any other device, or a snapshot device missing, fails and says the snapshot no longer holds, and updating it is copying the run's `platform-devices.json` over it. The line says why it is checked: so the guest has no channel to the host but its NIC (q3, 2026-12-18).
- The snapshot keeps `106b:1a0d`, the platform's own virtio socket (`AppleVirtIOSocket`): it is no channel for the build, since Virtualization.framework gives a process on the Mac a VM's virtio socket only as a socket device the configuration lists and the build lists none; the design and the guide say why, and case 2 checks it from the guest (no VM-socket connection to the Mac is accepted on the ports it tries); a socket the build configures (`1af4:1053`) still fails the device line (q4, 2026-12-18).
- Case 2's VM-socket line says what it shows: "VM-socket connections from the guest to the Mac are refused on the ports tried"; a guest that cannot open a VM socket, a port never tried or an error of the probe's own fails it, as a check that should run but cannot; that the platform's socket reaches no process on the Mac rests on a unit test pinning the build VM's configuration with no socket device; no wide port sweep (q5, f13, 2026-12-18).
- Case 2's VM-socket line becomes "the build can open no VM socket: the public family has no device (ENODEV) and the platform's private protocol is refused (EPERM), as the build's user": ENODEV on protocol 0 and EPERM on protocol 1 pass; either socket opening fails the line naming it, and the probe still tries the Mac (the link's TCP ports on the public family, ports 1 and 1024 on the private), reading EAGAIN and ECONNREFUSED as refused, as evidence; any other error fails, as q5 asks; the probe records the guest's `id`; the platform socket carries Apple's remoted over the private protocol, which the guest's kernel refuses the build (q6, f16, 2026-12-18).

## Decided without Jeff

- Every configuration is by construction, one class for all: each build makes and removes its socket pair, its relay copy and its disk and NVRAM clones; the VM has one device to the network, that NIC, and no shared directory, NAT or other device; no setting changes it, and the driver has no shell mode.
- With no part made by the host or the operator, there is no per-build check of one and no doctor part (DRV-82 asks them of a by-configuration configuration), doctor needs no privilege, and DRV-83's case 4 does not apply: use cases 2 and 3 and the approach's third step hold with nothing to refuse or report, and the guide says so. The existing probe and doctor checks stay as they are.
- The one driver-side hole: neither end of the socket pair is close-on-exec, so codesign, a go build of the relay and the relay itself inherit both; the ends become close-on-exec and, once the relay has started, the relay alone holds its end and the driver, for Virtualization.framework, the build's.
- What the build asks of the VM constructor (the clones, the platform files, the build's end, no shared directory, no NAT) is pinned by a test, since the class rests on it and image prepare shares the constructor with NAT.
- The host-mode relay's reach of the Mac's addresses outside GUEST-46's list (a global IPv6, a CGNAT or public IPv4) is relay-side, out of the brief's scope: the guide names it as the relay's limit, and case 2 reports each such address as relay-side, neither pass nor fail, so the item's validation does not fail on what only the relay can fix.
- The native program listens on every address of the Mac, so that what reaches the host is seen there; on the link each target must answer exactly as an address that exists nowhere does, since the relay's netstack takes every TCP connection whatever its destination.
- The native program needs no root, runs case 2 with two builds at once (macOS's limit) on two /30s, reports a case it cannot run as not run with exit 2, and prints case 4 as not applicable.
- The relay's end of the socket pair is handed over rather than duplicated (TakeRelayEnd): once the relay has started, the driver holds no copy of it, as decision 5 asks, and Close no longer touches it.
- Case 3: the kept build's work directory goes under the evidence directory (`--tmpdir`) and is removed after the case, so `warden clean` is not run on the Mac's other kept builds.
- The guest's build devices are one virtio NIC, two Apple virtio block devices (0x106b:0x1a00, the disk and its NVRAM, as macOS's first run showed and QEMU's vmapple model has them) and bridges, judged by count, not by the snapshot; the snapshot holds only what the guest shows beside them, so a run's evidence file can replace it as it is.
- Only a running vz build keeps build B from starting: Virtualization.framework processes cannot be told Linux from macOS (finch's Linux VM stopped build B at the first run), so they are listed in the evidence, and a build whose VM macOS refuses for its limit of two macOS VMs (VZErrorDomain code 6) is reported as not run with that reason, as the design's 'room for two macOS VMs' asks.
- A VM-socket connect that ends other than by a refusal, a reset or no answer within the wait (for example "no route to host") fails case 2's VM-socket line naming it, since it is not known to be the Mac refusing (q5 names refusals and failing checks, not other ends).
- The probe reads `ioreg` three levels deep (f11), so each device's attached list is its virtio transport and the function driver above it; the snapshot's lists were written from the survey of the native run at 8a4c2c0 (each device's function driver), not copied from a run's file, which the next run's file confirms or replaces (they are listed, not judged).

- 2026-12-18: program/componentization merged into feat/build-link-vz (buildwarden 0bb86367) without a claim, as Jeff chose ("Builder merges trunk"): #197 conflicted once build-link-qemu (#198) merged; the bootstrap mapping keeps the trunk's qemu rows and this item's vz row.

## Merge order

1. buildwarden/buildwarden-driver-vz: the guide's "The build link" section.
2. buildwarden/buildwarden: the mapping row, which links to that section.
