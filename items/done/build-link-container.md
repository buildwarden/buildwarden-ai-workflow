# The container driver enforces and proves the build-link guarantee S3 defines, in its own native validation

## What and why

S3 put the build-link guarantee into the driver contract (DRV-79 to DRV-83): only the build's own relay answers the build; each configuration is by construction or by configuration; the driver's docs state it; a per-build check refuses with a fixable error and a privileged doctor reports every part; native cases 1 to 4 prove it. The container driver does none of this: every configuration is by configuration, with no documented class, no per-build check of the link, and a doctor with no network part. Driver-side holes found in code: the build container keeps NET_RAW (no --cap-drop, no no-new-privileges); no ip6tables rules and IPv6 not disabled; docker's embedded DNS at 127.0.0.11 stays reachable (legacy-only flush, 127/8 accepted); the build reaches every port of its relay, 8301 included; and the relay container's egress is unbounded, which GUEST-46 makes the driver's job in both relays (the gateway, the LAN, metadata and other builds' /29s are reachable).

In the extracted repository, in this order: classify each configuration; fix the driver-side holes; the per-build check and doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4. buildwarden's docs/development/bootstrap.md mapping row names the class, as a second work entry. Also: reach between bridges is left to each runtime and becomes a checked part; remote engines are refused; shell mode (attach) is covered; the Linux runtime cases go to Jeff's cloud Linux machine once its host is named.

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- Reach between bridges is left to each runtime and not made a checked part: proving the rules in force inside each runtime's VM would be over-complex for the gap; the guide names it (q1.1, 2026-12-18).
- linux-any (linux-amd64-tester1) validates the Linux runtimes: docker and podman, rootful and rootless (q1.2, 2026-12-18).
- container-any runs finch on macbook and podman machine on windows-desktop (q1.3, 2026-12-18).
- buildwarden's entry is after the driver repository's (q1.4, 2026-12-18).
- A case `make build-link` does not run is shown as "not run (<why>)" (q2, 2026-12-18), and passes only when the platform cannot run it by its nature, as the tool writes down (finch: 4-engine; Windows: the shell cases, with no script(1)), or when the one variable CI's job sets, `BUILD_LINK_ALLOW_SKIP`, names it; any other fails, on a native host too. The program exits 0, 1, or 2 when it cannot start, no 3; `make build-link` stays the one command and exits 0 or make's 2 (q3, 2026-12-18).

## Decided without Jeff

- Every configuration (finch, docker and podman on each host system, rootful and rootless) is by configuration, one class for all: the build network is a bridge the runtime makes on its host, with the host's gateway address, and DRV-79 holds by the namespaces' rules and the runtime's settings.
- A remote engine is one the runtime reaches other than by a unix socket, a named pipe, or ssh or tcp to a loopback address (podman machine's connection), as the runtime itself resolves it; run (its probe included) and doctor refuse it, clean, reap and attach do not, so leftovers on one can still be removed.
- The build container drops NET_RAW and runs with no-new-privileges, as the brief lists: a packet socket bypasses netfilter, and no-new-privileges costs nothing since translation refuses USER and the script runs as root.
- IPv6 is disabled and dropped in the build's and the relay's namespaces, and the build network is created with IPv6 off: both, so a runtime that ignores one is still caught by the check.
- The build namespace accepts the relay on its guest ports alone (UDP 53, TCP 53, 80, 443, 8300), drops 127.0.0.11 on every port, removes the runtime's rules in both netfilter backends, and drops inbound but loopback and replies: nothing from the host reaches the build unasked.
- The relay's egress refuses GUEST-46's host-mode list and 100.64.87.0/24 (every build's block: its gateways are the host's), and accepts port 53 to its container's own nameservers: the container relay then reaches what a host-mode relay does, and its own name resolution keeps the runtime's resolver.
- The relay's namespace is isolated right after it starts, before relay-started; the per-build check runs once, after the build container is created and before it starts, so a refusal is DRV-54's fourth row (the engine's, from the probe, its first).
- Parts made per build are reported by doctor as checked by each build, never as sound: doctor has no build to read them in.
- The native script is a Go program run by make build-link, portable to the three systems; case 4 breaks each part through a test-only build tag, since breaking it for real would change the machine's runtime settings.
- Reach between bridges is outside DRV-79 here: the build's and the relay's own filters keep both from every other network, so what is left (a non-build container reaching the relay) is named in the guide as a limit, not as a part doctor reports.
- The per-build check sees every part, since the build's privilege is the runtime's engine (it already runs the privileged sidecar), so the guide names no part it cannot see and doctor needs no privilege a build lacks.
- Build: the design ordered relay-started, then the holder, the build container and the check, a refusal being DRV-54's fourth row; the build does all of it before relay-started (the relay started and isolated first), so a refusal is the first row. warden at the pin turns a driver's failure after the claim into "lost the connection to the relay" and loses the fixable error (filed as an idea).
- Build: the engine is checked by the probe and at the start of run and doctor, not again in the per-build check: the build cannot change it between the two.
- Build: the build namespace's dump (iptables-legacy, ip6tables-legacy, nft, the IPv6 sysctls) is compared with the same script applied in a `--network none` namespace. The relay's is compared with the dump the sidecar printed right after its rules, less every rule the namespace held before them except docker's resolver (nat rules to or from 127.0.0.11, which the relay resolves through) and the tables' frame: a rule a hook or a plugin put there first is refused too (f1). A missing rule is refused too ("lacks a rule warden added").
- Build: the build container must hold neither NET_RAW nor NET_ADMIN; finch's container is read with `inspect --mode=native`, and finch is given no `--ipv6=false` (nerdctl has no such flag; IPv6 is off unless asked).
- Build: podman on Linux with neither CONTAINER_HOST nor CONTAINER_CONNECTION is asked whether it is a client of a service (`podman info`'s ServiceIsRemote: podman-remote, containers.conf's `[engine] remote`); when it is, its default connection is classified, as decision 3 says (f2). A `podman info` that does not answer refuses the build as an engine it cannot place.
- Build: the repository's loop profile gives linux-any the same `native.unaffected` paths as the other two hosts, so a change confined to docs/, .github/ and the prose files does not re-run it.
- Build: decision 3 names podman's default connection; on Linux, podman as a client of a service with no connection set (podman-remote, `remote = true`) reaches the service's default socket, as podman itself does, so that socket is its engine, local (f9).
- Build: case 2's IPv6 probes are `fe80::1%eth0` and the build having no IPv6 address, not the gateway's and the relay's link-local addresses: with IPv6 disabled those cannot be learned.
- Build: case 2's "every address of the host the runtime shows" is the machine's IPv4 addresses and the gateway of each of the runtime's networks; the fault for docker's resolver rules adds a DNAT rule where the runtime has none, and the NET_RAW fault adds `--cap-add NET_RAW` (podman's defaults lack it).
- Build: the design has the relay's refused addresses dropped; the build rejects them, so the relay answers a build's request for one at once with 502, as a host-mode relay does, instead of hanging until its dial times out.
- Build: doctor checks a named runtime's engine before asking its version, so a remote engine that does not answer is refused as remote, not reported as a runtime that is not running.
- Build: `make build-link` builds and runs its program, `dist/build-link-cases`, instead of `go run` (which turns every failure into 1), so make's `Error <code>` line tells a failed case (1) from a run that could not start (2).
- Build: a `BUILD_LINK_ALLOW_SKIP` naming no case stops the run (exit 2), so a typo skips nothing; CI's job sets it empty, since every case runs on its runner; an allowed or expected skip's line names why it may be skipped.

## Merge order

1. buildwarden/buildwarden-driver-container: the guide's "The build link" section.
2. buildwarden/buildwarden: the mapping row, which links to that section.
