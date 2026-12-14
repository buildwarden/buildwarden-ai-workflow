# Each driver repository gets its loop profile on program/componentization, so wf gates every driver item from its first build

## What and why

wf reads a repository's loop profile at the trunk, not the branch, so an item that brings its own profile is built with no gates. The driver repositories are scaffolds with no profile (hyperv's came with hyperv-service and config.yaml does not name it yet), so the five extractions would be built ungated.

One loop-profile.yaml per driver repository at the root of program/componentization, modelled on hyperv's and the relay's: version 1, trunk program/componentization, fast_gate [make, lint] and [make, test], platform_gate for the systems the driver builds for, toolchain_check, native.check for the driver's existing hosts (macos-finch and container-any; macos-vz; macos-qemu and qemu-any; linux-kvm; windows-hyperv), native.unaffected (docs and repository housekeeping), and triggers (security: .github/, Makefile, go.mod, go.sum, loop-profile.yaml and the driver's code paths; surface: cmd/ and docs/). A minimal Makefile whose lint and test do nothing until a go.mod exists, as the scaffolds' CI already does, so the gate names commands the trunk can run. hyperv's existing profile is checked and kept.

wf reads a repository's loop profile at the trunk, not the branch, so an item that brings its own profile is built with no gates. The driver repositories are scaffolds with no profile (hyperv's came with hyperv-service and config.yaml does not name it yet), so the five extractions would be built ungated.

One loop-profile.yaml per driver repository at the root of program/componentization, modelled on hyperv's and the relay's: version 1, trunk program/componentization, fast_gate [make, lint] and [make, test], platform_gate for the systems the driver builds for, toolchain_check, native.check for the driver's existing hosts (macos-finch and container-any; macos-vz; macos-qemu and qemu-any; linux-kvm; windows-hyperv), native.unaffected (docs and repository housekeeping), and triggers (security: .github/, Makefile, go.mod, go.sum, loop-profile.yaml and the driver's code paths; surface: cmd/ and docs/). A minimal Makefile whose lint and test do nothing until a go.mod exists, as the scaffolds' CI already does, so the gate names commands the trunk can run. hyperv's existing profile is checked and kept.

wf reads a repository's loop profile at the trunk, not the branch, so an item that brings its own profile is built with no gates. The driver repositories are scaffolds with no profile (hyperv's came with hyperv-service and config.yaml does not name it yet), so the five extractions would be built ungated.

One loop-profile.yaml per driver repository at the root of program/componentization, modelled on hyperv's and the relay's: version 1, trunk program/componentization, fast_gate [make, lint] and [make, test], platform_gate for the systems the driver builds for, toolchain_check, native.check for the driver's existing hosts (macos-finch and container-any; macos-vz; macos-qemu and qemu-any; linux-kvm; windows-hyperv), native.unaffected (docs and repository housekeeping), and triggers (security: .github/, Makefile, go.mod, go.sum, loop-profile.yaml and the driver's code paths; surface: cmd/ and docs/). A minimal Makefile whose lint and test do nothing until a go.mod exists, as the scaffolds' CI already does, so the gate names commands the trunk can run. hyperv's existing profile is checked and kept.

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
