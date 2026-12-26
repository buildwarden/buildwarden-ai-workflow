# A tag releases a driver

## What and why

Each driver repository publishes its driver and the registry entries for it when Jeff pushes a tag.
This item sets the pattern in the kit and qemu; container-release, firecracker-release,
hyperv-release and vz-release follow it. Row 7 of K5's plan.
Brief: https://claude.ai/artifact/596G8AzWTJfKttwEDsS7SV. Registry design: buildwarden's
docs/design/driver-registry.md, "The registry".

## Decided by Jeff

- 2026-12-26 (card): "Yes, starting at v1.0.0-dev.1": the five items at priority 4, with the relay's
  terms for the kernel's source. He said earlier that the relay's wording may change once other
  maintainers and a lawyer have seen it; the drivers follow any change.
- 2026-12-26 (card on K5's plan): no GitHub Mac runners; vz's releases are built on his Mac.

## For the designer

- The pattern to follow is buildwarden-relay's release.yml, its hardening included, and its
  CONTRIBUTING.md, "Releasing".
- Alpine keeps only a branch's current package, so qemu's pinned kernel and BusyBox can be gone when a
  tag is pushed: say what a release does then.
- Check every program in the initramfs for its licence, not only the kernel and BusyBox.
- Native check: the dry run's file, installed alone, runs a build.
