# Each driver repository gets its loop profile on program/componentization, so wf gates every driver item from its first build

## What and why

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
- hyperv's triggers widen to the other drivers' code paths: security's internal/service/ and cmd/warden-hyperv-service/ become cmd/, internal/ and tools/, surface's cmd/warden-hyperv-service/ becomes cmd/, every other key kept, and AGENTS.md's list of security paths follows (q1, 2026-12-14).

## Decided without Jeff

- The note's "What and why" and "Decided by Jeff" were written three times by the sitting; kept once.
- The four new profiles are one file but for the hosts and vz's entitlements.plist: one shape for the drivers.
- platform_gate lists linux, darwin and windows for all four: each driver's code compiles for all three today, and the gate runs a system only when a changed file is tagged for it.
- native.check copies buildwarden's check for the same host; container-any and linux-kvm, which it gives none, get none: a new check is the extraction's.
- native.unaffected is hyperv's housekeeping list plus .entire/ and .gitignore: no host builds or runs them.
- The driver's code paths are cmd/, internal/ and tools/, the layout hyperv has; an extraction that puts code elsewhere adds the path in its own change to the profile, which already reaches Jeff.
- triggers.security adds .golangci.yml (it decides what make lint checks), .entire/ (where sessions are recorded, FLOW-18) and, for vz, entitlements.plist (the signing entitlement).
- The minimal Makefile, with a go.mod present, runs go vet and go test as CI's go job does, so a go.mod without real targets is never passed silently.
- Each scaffold's AGENTS.md swaps "not adopted yet" for a pointer to LOOP.md and loop-profile.yaml; README and CI are left to the extractions.
- config.yaml now names hyperv's profile, so the design says the hyperv entry's own build is gated by it at the trunk, raises security for its loop-profile.yaml change and needs no native step.

## Merge order

The five pull requests are independent and merge in any order: container #1, vz #1, qemu #1, firecracker #1, hyperv #3, each to program/componentization.
