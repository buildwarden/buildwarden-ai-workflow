# The qemu driver becomes a binary in buildwarden-driver-qemu, its own repository, converting and moving in one step

## What and why

The qemu driver is meant to be a standalone binary (Decision 4), but it is still linked into warden (cmd/warden/linked.go), with its doctor, image and clean code in cmd/warden, and buildwarden-driver-qemu is an empty scaffold. Until it is a binary in its own repository, its build-link item and its M6 adoption cannot run there.

Convert and move in one step, onto the driver repository's program/componentization. It becomes cmd/warden-driver-qemu, as vz did in k2-vz-binary: its doctor, image and clean code move behind the driver's commands; the linked row in warden stays, frozen. Windows guests keep their present validation gap (qemu-windows-guests). The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- buildwarden's work entry is after buildwarden/buildwarden-driver-qemu, so the driver's PR merges first; added to all five extract items (extract-container's q1, 2026-12-16).
- A relative `WARDEN_QEMU_BUILD_MONITOR` or `unix:` `WARDEN_QEMU_BUILD_VNC` path is made absolute against the driver's working directory, with no link in the work directory; `docs/driver.md` documents both variables and the absolute path's limits (a unix socket path's length, 104 bytes on macOS and 108 on Linux; no comma), which QEMU's own error reports: a documented difference for these debug-only settings (q1, 2026-12-18, after review f7 and f8).
- The docs only, no code: `docs/driver.md` says QEMU's refusal of a too-long or comma-holding debug socket path is shown only with `-v`, and that otherwise the build waits until `--timeout` or an interrupt; the limits are 103 bytes on macOS and 107 on Linux. Watching the build QEMU's early exit is its own change, the idea qemu-build-vm-exit-watch (q2, 2026-12-18, after review f9 and f10).

## Decided without Jeff

- "Moves" is read as a copy, as for firecracker: `driver/qemu`, `tools/build-vm` and `tools/win-image-prep` stay in buildwarden, frozen, for the linked row, whose removal is out of scope (K3b).
- The kit pin is the head of buildwarden's program/componentization when the build starts, as `go get` records it, and every copied file is that commit's (af0dc4b5); after macos-qemu's fail it moved to 3f4b578e, whose suite sends a 64-hex claim token (buildwarden#193), and no copied file differs between the two; `go.mod` names `cmd/warden`, `cmd/relay`, `cmd/warden-io` and the driver conformance command as tools: one pin builds every program a validation uses.
- The driver's package is `internal/qemu`, a copy of `driver/qemu` at the pin (not `TODO.md`, whose open items are the relay's), with `tools/build-vm` and `tools/win-image-prep/README.md` (which `autounattend.go` names): the profile's code paths, and a copy the review can diff once.
- `describe` reports the linked row's capabilities and settings, version `dev` unless set at link time, the driver repository's issue URL as `bug_url` (Jeff's answer for container, taken by firecracker too), and lists no `setup` and no `clean`, as vz: qemu had neither beyond dead builds, which `reap` now covers.
- `reap` follows vz's order (the run process on a three-way match, then the build's processes, then its work directories), over a state file `run` saves before it creates anything; QEMU is found by `qemu-system-*` executables whose command line names the build's own work directory, since QEMU runs in its own process group and outlives a killed driver, and that path is in its command line from its start, leaving no window a stored ID would.
- `reap`'s lines are vz's DRV-27 lines (`Removing the build's driver/QEMU, process <pid> (<exe>)`, `Removing <dir>`): qemu had no clean lines of its own to keep.
- A due Windows layer refresh writes its own image-prepare request and starts the driver's own executable detached (DRV-35), the shape Jeff chose for hyperv: the kit's `StartDetached` runs `warden`'s command line, which a driver binary does not take. Windows guests are not natively validated (their gap); unit tests hold the request.
- The fix texts naming buildwarden's tree name `make assets` in buildwarden-driver-qemu, as firecracker's; every other message is unchanged.
- `make assets` builds the relay VM from buildwarden's `tools/relay-vm` at the pin in a scratch copy (`.tmp/relay-vm`), and the moved `tools/build-vm` script builds the pin's `cmd/warden-io` and reads the relay's kernel package from `RELAY_CACHE`, by default that scratch copy's cache: the relay VM is the relay's, built at the pin.
- `make build` writes `dist/warden`, the driver and the guest binaries for the host's architecture, Windows' `warden-io` included, so Windows guests keep what they had; `dist/` runs as it is.
- CI runs lint (Linux, darwin, windows), test, build and the suite's static tier, on Linux only: hosted macOS runners are at times never assigned (`ci-macos-runner-unassigned`); the darwin process tests and the lifecycle tier run on macos-qemu.
- The copy's test tree is buildwarden's module at the pin, so the one test that stages a guest seed builds the pin's `warden-io`; the single-script checks of buildwarden's `scripts_test.go` on `tools/build-vm` move into the driver repository, the cross-driver comparisons stay on the frozen copies.
- The driver's docs take the book's QEMU section and the installation page's two QEMU parts, with the pseudocode of run, reap and the refresh (FLOW-15); the book's overview keeps its shared VM-driver pseudocode, which describes the frozen copy.
- buildwarden's entry changes comments and docs only; nothing under `tools/build-vm`, which is on tier 1's bootstrap surface.
- The profile is unchanged: its check (`qemu-system-aarch64 --version`), hosts and paths fit.
- `run` makes the work directory in the root its state file records (the request's `tmpdir`, or the system's, made absolute), so that the path in QEMU's command line starts with what `reap` looks for.
- `docs/driver.md` also gains "Cleaning up": what `warden clean --driver qemu` now reaps and its lines, which the book never had to say.
- On a system the driver does not look processes up on (Windows), `run` saves the state file with `tmp_root` and no `run`, so builds run as with the linked copy; reap of such a build is exit 1 at the QEMU listing, decision 8's error (review f1).
- Both QEMUs run in the work directory and name `vlan.sock` relative to it, each with its pid file there (`relay.pid`, `build.pid`): under the suite's long temporary root the absolute socket path passed macOS's 104-byte limit and no build reached the relay (macos-qemu at 96c5e23; the linked copy has the same defect and stays frozen). The pid file keeps the work directory in each command line from its start, a direct-boot build VM's included, so reap finds both QEMUs as decision 8 says.
- buildwarden's program/componentization was merged into feat/extract-qemu again (a253df4e) on Jeff's word ("Builders, both now", 2026-12-18), without a claim, after extract-container (#188) merged and put #190 in conflict: AGENTS.md keeps every frozen-copy line in merge order (firecracker, container, qemu), and structure.md takes the trunk's container line and this branch's qemu line, in the list's own order.

## Merge order

The driver repository's pull request first, then buildwarden's, whose pointers name the driver repository's docs.
