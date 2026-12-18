# The vz driver moves to buildwarden-driver-vz, its own repository

## What and why

The vz driver is a standalone binary by design (Decision 4; a binary since k2-vz-binary), but its code, signing and native validation live in buildwarden/buildwarden and buildwarden-driver-vz is an empty scaffold. Until it moves, its build-link item and its M6 adoption cannot run in its own repository.

Convert and move in one step, onto the driver repository's program/componentization. It is a binary already (cmd/warden-driver-vz, cgo, signed with the virtualization entitlement): driver/vz, its command, tools/vz-image-prep and the signing in make build move; CI builds and tests what a Linux runner can, and native validation on macos-vz is the proof (the macOS-runner idea stands). The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).

## Decided without Jeff

- "Moves" is read as a copy: `driver/vz`, `cmd/warden-driver-vz`, `tools/vz-image-prep`, `entitlements.plist` and buildwarden's build and signing of `dist/warden-driver-vz` stay there, frozen; a copy its `make build` no longer signs would be the copy removed, which is out of scope.
- The kit pin is the head of buildwarden's `program/componentization` when the build starts, and every moved file is copied from that commit; `go.mod` names warden, the Go relay, `warden-io` and `driver-conformance` as tools, so every program a validation needs comes from the pin.
- Layout: `driver/vz` to `internal/vz`, `cmd/warden-driver-vz`, `tools/vz-image-prep` and `entitlements.plist` as they are: the paths the repository's profile already gates.
- The moved code differs from the pin only in import paths, the bug address and comments naming new paths; its fix texts (`make build`, `entitlements.plist`) already hold in the driver repository, so no message changes.
- `bug_url` names the driver repository's issues, as Jeff answered for extract-container (q1): reports land where fixes are made.
- `make build` on an Apple Silicon Mac builds and signs the driver and, from the pin, `warden`, `warden-relay-darwin-arm64` and `warden-io-darwin-arm64`, so `dist/` runs as it is; elsewhere it builds nothing and refuses with a line and exit 2, rather than succeeding silently with nothing built.
- `sign` is buildwarden's as it is: ad hoc by default, a failed `codesign` a warning.
- The static tier runs in `make test`, by the moved `TestStaticVZ` against the driver built for the host (the stub off a Mac), so CI and the fast gate check the contract on Linux; CI is Linux only (lint for three systems, test, tidy), as the brief says.
- The overview's `vz run` and `vz reap` pseudocode moves with the user docs to `docs/how-it-works.md`: FLOW-15 binds a flow change to its pseudocode, which must be where the change is made.
- The frozen mark is in buildwarden's `AGENTS.md`, `structure.md` and `CONTRIBUTING.md`, not in the copy's code: `driver/vz/image.go` is tier 1's bootstrap surface.
- Native validation refreshes the active image under sudo (it installs `warden-io` from beside the driver, which this repository's `dist/` now supplies) but does not restore an IPSW again: the restore path is copied unchanged and was proven in k2-vz-binary; an unattended session without sudo gives the step back.
- The moved Go files are gofmt'd, in a commit of their own after the copy: `make lint` checks gofmt here, which buildwarden's does not, and three files had drifted (layout only), beyond decision 5's import paths, bug address and comments.
- The installation page's "VZ driver" prerequisites are folded into the guide's "Requirements", and the guide gains "Building from source" (what `make build` writes here), rather than a second "VZ driver" heading.
- The describe test checks the literal `bug_url` rather than the constant, so the address of decision 6 is pinned by a test.
- On Jeff's word (2026-12-18), with no claim, buildwarden/buildwarden#192 merged `program/componentization` in after extract-firecracker made it conflict: `AGENTS.md` keeps both frozen-copy lines (firecracker's, then vz's), and the drivers guide's "Where a driver comes from" keeps the vz pointer to its repository and the frozen firecracker sentence, with both anchors.
- On Jeff's word (2026-12-18), with no claim, buildwarden/buildwarden#192 merged `program/componentization` in again after extract-container (#188) made it conflict: `AGENTS.md` keeps the three frozen-copy lines in the trunk's order (firecracker's, container's, then vz's), and `structure.md` keeps both frozen marks, container's from the trunk and vz's from the branch, in its tree and in its package list.

## Merge order

1. buildwarden/buildwarden-driver-vz: the driver, its build, CI and docs.
2. buildwarden/buildwarden: the frozen mark and the book's pointers, which name what the first adds.
