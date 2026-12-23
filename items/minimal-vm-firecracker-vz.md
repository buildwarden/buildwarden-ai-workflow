# The minimal Linux VM on firecracker and vz

## What and why

The image of relay-minimal-vm is to run on firecracker and vz too, and the
conformance harness can launch neither.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: this takes the place of m3-unikernel-firecracker-vz, whose launcher
  design carries over.
- 2026-12-23: the image is built once per architecture, on Linux, and tested on each
  platform. vz boots relay-minimal-vm's arm64 files as they are (its `vmlinuz` is the
  plain `Image` already); the Mac builds no image.

## For the designer

- From relay-minimal-vm's review (f4): the init's DHCP client hears only replies sent to the
  broadcast address, as its messages' broadcast flag asks. A server that replies unicast all
  the same gives no lease, where `udhcpc` took one. Try the DHCP server of vz's network
  before relying on `warden.net=dhcp` there.
