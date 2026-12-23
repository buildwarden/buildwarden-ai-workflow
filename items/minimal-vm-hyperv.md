# The minimal Linux VM as a Hyper-V boot disk

## What and why

Hyper-V boots only from UEFI, so it needs the same files in another format.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: the hyperv driver goes straight to the released image at M6.
- 2026-12-23: the common image is the default everywhere; a build of its own is for a
  platform with no viable way to use it, as Hyper-V may be. It is built on Linux.
