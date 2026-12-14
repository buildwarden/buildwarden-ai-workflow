# The Hyper-V driver becomes a binary in buildwarden-driver-hyperv, converting and moving in one step (K3), the first client of warden-hyperv-service

## What and why

The Hyper-V driver is the pilot (K3): it is still linked into warden (frozen), while its privileged service now lives as warden-hyperv-service in buildwarden-driver-hyperv (hyperv-service, merged 2026-12-14). Until the driver is a binary in that repository, the service has no client there, and the driver's build-link item and its M6 adoption cannot run there.

Convert and move in one step, onto the driver repository's program/componentization. It becomes cmd/warden-driver-hyperv for Windows only, beside warden-hyperv-service, as vz did in k2-vz-binary, and becomes the service's first client over its protocol 3; its doctor, setup, image and clean move behind the driver's commands; the linked driver and service in warden stay, frozen. The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

The Hyper-V driver is the pilot (K3): it is still linked into warden (frozen), while its privileged service now lives as warden-hyperv-service in buildwarden-driver-hyperv (hyperv-service, merged 2026-12-14). Until the driver is a binary in that repository, the service has no client there, and the driver's build-link item and its M6 adoption cannot run there.

Convert and move in one step, onto the driver repository's program/componentization. It becomes cmd/warden-driver-hyperv for Windows only, beside warden-hyperv-service, as vz did in k2-vz-binary, and becomes the service's first client over its protocol 3; its doctor, setup, image and clean move behind the driver's commands; the linked driver and service in warden stay, frozen. The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

The Hyper-V driver is the pilot (K3): it is still linked into warden (frozen), while its privileged service now lives as warden-hyperv-service in buildwarden-driver-hyperv (hyperv-service, merged 2026-12-14). Until the driver is a binary in that repository, the service has no client there, and the driver's build-link item and its M6 adoption cannot run there.

Convert and move in one step, onto the driver repository's program/componentization. It becomes cmd/warden-driver-hyperv for Windows only, beside warden-hyperv-service, as vz did in k2-vz-binary, and becomes the service's first client over its protocol 3; its doctor, setup, image and clean move behind the driver's commands; the linked driver and service in warden stay, frozen. The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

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
