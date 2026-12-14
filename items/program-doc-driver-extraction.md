# The program doc: every driver converts and moves to its own repository in one step, in parallel, K2 and K4 folded into one extraction per driver

## What and why

docs/program/componentization.md says K2 decides after the pilot how qemu and firecracker leave buildwarden, that vz stays an in-tree binary, and that K4 extracts the rest later. Jeff decided on 2026-12-14 that every driver converts and moves to its own repository in one step, as the Hyper-V pilot does, and that the five move in parallel; items built against the old text would follow stale phases.

Amend the decisions, the phases table (K2 and K4 become extract-<driver>, converting and moving in one step; K3b generalized: each in-tree or linked copy is removed in a later step once the install design lands), the waves, cross-driver impact and the risks, each marked amended 2026-12-14. State: a driver repository pins the kit by commit (relaxed pinning); the in-tree copy is frozen and gets no fixes, security fixes included, until it is removed; registry publishing is a later step per driver; the tier-1 public-packages check is moot for a driver that has left.

docs/program/componentization.md says K2 decides after the pilot how qemu and firecracker leave buildwarden, that vz stays an in-tree binary, and that K4 extracts the rest later. Jeff decided on 2026-12-14 that every driver converts and moves to its own repository in one step, as the Hyper-V pilot does, and that the five move in parallel; items built against the old text would follow stale phases.

Amend the decisions, the phases table (K2 and K4 become extract-<driver>, converting and moving in one step; K3b generalized: each in-tree or linked copy is removed in a later step once the install design lands), the waves, cross-driver impact and the risks, each marked amended 2026-12-14. State: a driver repository pins the kit by commit (relaxed pinning); the in-tree copy is frozen and gets no fixes, security fixes included, until it is removed; registry publishing is a later step per driver; the tier-1 public-packages check is moot for a driver that has left.

docs/program/componentization.md says K2 decides after the pilot how qemu and firecracker leave buildwarden, that vz stays an in-tree binary, and that K4 extracts the rest later. Jeff decided on 2026-12-14 that every driver converts and moves to its own repository in one step, as the Hyper-V pilot does, and that the five move in parallel; items built against the old text would follow stale phases.

Amend the decisions, the phases table (K2 and K4 become extract-<driver>, converting and moving in one step; K3b generalized: each in-tree or linked copy is removed in a later step once the install design lands), the waves, cross-driver impact and the risks, each marked amended 2026-12-14. State: a driver repository pins the kit by commit (relaxed pinning); the in-tree copy is frozen and gets no fixes, security fixes included, until it is removed; registry publishing is a later step per driver; the tier-1 public-packages check is moot for a driver that has left.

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
