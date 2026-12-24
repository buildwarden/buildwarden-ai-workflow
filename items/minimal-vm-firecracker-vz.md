# The minimal Linux VM on firecracker

## What and why

The image of relay-minimal-vm is to run on firecracker too, and the
conformance harness cannot launch it.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: this takes the place of m3-unikernel-firecracker-vz (dropped; evidence/minimal-vm-firecracker-vz/), whose launcher
  design carries over.
- 2026-12-23: the image is built once per architecture, on Linux, and tested on each
  platform. vz boots relay-minimal-vm's arm64 files as they are (its `vmlinuz` is the
  plain `Image` already); the Mac builds no image.
- 2026-12-23: vz comes out of this item and into minimal-vm-vz, at priority 4 and ahead of this
  one, since the vz driver is to run its relay in the image (approved on a card). The item's
  name keeps the "vz".

## For the designer

- The note for vz (the DHCP client's broadcast replies) is in minimal-vm-vz's note.
