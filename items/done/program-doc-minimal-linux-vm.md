# The program design has the minimal Linux VM in the unikernel's place

## What and why

The program document still plans for the unikernel.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: retire the Hermit unikernel and archive its forks.
- 2026-12-23: at M6 qemu, firecracker and hyperv go straight to the released image.

## Decided without Jeff

- Two passages the brief does not name are amended because they follow from
  it: the later work that listed upstreaming to `hermit-os`, and the Bootstrap
  comparison's sentence that said vz's relay moves into a VM at M6.
- Seam 8's row no longer names a unikernel among the prebuilt shapes.
- One risk is added: the minimal Linux VM is proven on linux-kvm alone, as a
  prototype.
- The Problem, a9, the M0 to M2 rows, the design review, the consolidation and
  the archive summary keep their text, as records.
