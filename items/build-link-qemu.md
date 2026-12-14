# The qemu driver enforces and proves the build-link guarantee S3 defines, in its own native validation

## What and why

S3 put the build-link guarantee into the driver contract (DRV-79 to DRV-83): only the build's own relay answers the build; each configuration is by construction or by configuration; the driver's docs state it; a per-build check refuses with a fixable error and a privileged doctor reports every part; native cases 1 to 4 prove it. The qemu driver does not meet it: the program's class table makes it by construction only once the named vlan.sock in the work directory is replaced by an inherited socket pair (another process of the same user can connect first between the relay listening and the build VM connecting); an operator --image, a FROM host path and the VNC and monitor knobs are unclassified; nothing is documented or proved natively.

In the extracted repository, in this order: classify each configuration; fix the driver-side holes; the per-build check and doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4. buildwarden's docs/development/bootstrap.md mapping row names the class, as a second work entry. vlan.sock becomes an inherited socket pair, so direct boot and a cached image are by construction; an operator --image, a FROM host path and the VNC and monitor knobs are by configuration or refused. Windows guests wait on qemu-windows-guests. Linux-host qemu cases go to Jeff's cloud Linux machine once its host is named.

A note from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden, attached 2026-12-09 on Jeff's word:
its native validation cannot include a Windows guest until `qemu-windows-guests` lands
(`build-link-subnet-qemu-windows`: a qemu Windows build on the default and a non-default
build link has never run). The qemu Windows build has also had no native validation since
K1; when K2 is scoped, its macos-qemu validation can cover moving `prepareQemuWindows` but
not a Windows build.

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
