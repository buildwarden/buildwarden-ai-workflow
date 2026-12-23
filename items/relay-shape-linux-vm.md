# The minimal Linux VM as a release shape

## What and why

M6 has the qemu, firecracker and hyperv drivers fetch the relay's image from a
release. A release can carry a shape only once the shape is specified.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: qemu, firecracker and hyperv go straight to the released image at M6;
  container and vz use the binary and can go first.
- 2026-12-23: one image per architecture, built once on Linux and tested on each
  platform; a platform's own variant only where the common one cannot serve.
- 2026-12-23: priority 4, since the vz driver now takes the image too and waits for it (vz-relay-vm).
