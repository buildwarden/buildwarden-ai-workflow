# warden picks the driver

## What and why

With nothing configured, `warden` picks the first installed driver that fits the guest and the
machine, and says which, in place of always using the container driver. Second part of K5.
Brief: https://claude.ai/artifact/BVSemYn4MFuBVmXnVf2zJA. Registry design: buildwarden's
docs/design/driver-registry.md, "Guest specs" and "Selection".

## Decided by Jeff

- 2026-12-26 (card): "Yes, file all four", at priority 4, as the briefs describe them.

## For the designer

- Until the explicit build input lands, a project with only a Containerfile goes to a VM driver by
  default, on the program trunk only. The brief told Jeff so.
- A linked or bundled copy counts as installed here; that ends with K5's `install = "auto"` step.
- DRV-5, DRV-11, DRV-38 and the reserved flag `guest-os` change, as the design's "Rules" lists.
