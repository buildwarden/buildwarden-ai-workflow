# The firecracker driver becomes a binary in buildwarden-driver-firecracker, its own repository, converting and moving in one step

## What and why

The firecracker driver is meant to be a standalone binary (Decision 4), but it is still linked into warden (cmd/warden/linked.go), with its setup, doctor and image code in cmd/warden, and buildwarden-driver-firecracker is an empty scaffold. Until it is a binary in its own repository, its build-link item and its M6 adoption cannot run there.

Convert and move in one step, onto the driver repository's program/componentization. It becomes cmd/warden-driver-firecracker, as vz did in k2-vz-binary: setup, doctor, image and clean move behind the driver's commands, and tools/firecracker-vm moves; the linked row in warden stays, frozen. The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- The firecracker binary's clean and reap keep today's lines on standard error (`Killed <n> VMM(s) on firecracker slot <s>`, `Removed firecracker work dir: <dir>`, `Removed partial firecracker image: <file>`), not DRV-27's `Removing ...` wording (q1, 2026-12-16).
- `warden image list` printing firecracker's line before the linked drivers' (driver binaries first, while any driver is linked) is a listed difference of the design; `warden` is not changed (q2, 2026-12-17).

## Decided without Jeff

- "tools/firecracker-vm moves" is read as a copy, as the driver's code is: `driver/firecracker` and `tools/firecracker-vm` stay in buildwarden, frozen, for the linked row, whose removal is out of scope (K3b).
- The driver's package is `internal/firecracker`, a copy of `driver/firecracker` at the pin that differs only by import paths, its package comment, the fix texts naming buildwarden's tree, and the command wiring, state file, `reap` and `clean`'s `keep_ids`: the profile's code paths, and a copy the review can diff once.
- `go.mod` names `cmd/warden`, `cmd/relay`, `cmd/warden-io` and the driver conformance command of the pinned module as tools, and `make build` writes `dist/warden`, the driver and the two guest binaries: every program a validation needs comes from the pin, never from a checkout, and `dist/` runs as it is.
- `make assets` builds the kernel and launcher from the driver's own scripts and the relay's base initramfs from buildwarden's `tools/relay-vm` at the pin, and puts all three beside the driver under the names the kit looks for: the kit's lookup finds them beside the driver's executable, and the relay VM is the relay's, built at the pin.
- `reap` follows vz's order (the run process on a three-way match, then the build's slot when its lock is free, then its work directories), over the state file `run` saves before it creates anything and again once it holds a slot: the contract requires `reap`, and this is the shape Jeff chose for vz over the copy's existing records.
- `describe` reports the linked row's capabilities, version `dev` unless set at link time, and the driver repository's issue URL as `bug_url`; `driver.WardenVersion` is the driver's version, as vz's.
- The boot assets' fix and the launcher stamp's rebuild name `make assets` in the driver repository; every other message is unchanged.
- CI runs lint (Linux, darwin, windows), test, build and the suite's static tier; the lifecycle tier and buildwarden's firecracker tier-2 checklist run in native validation on `linux-kvm`, and buildwarden's `firecracker.yml` stays for the frozen copy.
- The profile gains `native.check.linux-kvm: [[firecracker, --version]]`, the driver's one host requirement a machine's install can check.
- buildwarden's entry changes comments and docs only (frozen notes, `AGENTS.md`, the book's pointers, `CONTRIBUTING.md`, `structure.md`): no check enforces the freeze.
- Filed the idea `kit-lookups-outside-warden-tree`: the kit's guest-binary and boot-asset lookups fall back to warden's source tree and name it in their fix, which a driver built in its own repository does not have; changing them is a kit change, out of scope.
- The kit pin was buildwarden's `program/componentization` head when the build started, 848a2027 (`v0.7.0-dev.6`), and moved to its head 3f4b578e (`v0.7.0-dev.6.0.20261217222548-3f4b578ec7ca`) once `suite-claim-token-relay-vm` merged there: at the old pin the relay VM's init refused the suite's claim token, so the lifecycle tier could not pass on `linux-kvm`. `driver/firecracker` is the same at both pins, so the copy is unchanged. No tag was made.
- `reap` prints `Killed the firecracker driver of build <id> (pid <pid>)` when it kills the run process: clean has no line for that resource to reuse (decision 15), and a kill is never silent.
- The book's Firecracker pointer keeps one-line "Upstream DNS" and "Images" subsections pointing to the driver's docs, so the links from `first-build.md` and `examples.md` still land, with no other page changed.

## Merge order

The driver repository's pull request first, then buildwarden's, whose pointers name the driver repository's docs.
