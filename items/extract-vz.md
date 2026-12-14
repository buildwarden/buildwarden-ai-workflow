# The vz driver moves to buildwarden-driver-vz, its own repository

## What and why

The vz driver is a standalone binary by design (Decision 4; a binary since k2-vz-binary), but its code, signing and native validation live in buildwarden/buildwarden and buildwarden-driver-vz is an empty scaffold. Until it moves, its build-link item and its M6 adoption cannot run in its own repository.

Convert and move in one step, onto the driver repository's program/componentization. It is a binary already (cmd/warden-driver-vz, cgo, signed with the virtualization entitlement): driver/vz, its command, tools/vz-image-prep and the signing in make build move; CI builds and tests what a Linux runner can, and native validation on macos-vz is the proof (the macOS-runner idea stands). The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

The vz driver is a standalone binary by design (Decision 4; a binary since k2-vz-binary), but its code, signing and native validation live in buildwarden/buildwarden and buildwarden-driver-vz is an empty scaffold. Until it moves, its build-link item and its M6 adoption cannot run in its own repository.

Convert and move in one step, onto the driver repository's program/componentization. It is a binary already (cmd/warden-driver-vz, cgo, signed with the virtualization entitlement): driver/vz, its command, tools/vz-image-prep and the signing in make build move; CI builds and tests what a Linux runner can, and native validation on macos-vz is the proof (the macOS-runner idea stands). The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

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

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
