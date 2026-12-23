# The appliance becomes a minimal Linux VM

## What and why

The appliance does its job with 544 files, a shell and a package manager among
them. The prototype does the same job with 18, on the same kernel. This item
puts it in the appliance's place, on qemu.

On linux-kvm (2026-12-23, prototype at b6aa73a) all five suites passed with 0
failed, at the appliance's speed on 1 and 2 CPUs, and it started in 1.75 s
against 1.83 s.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: the image is open about its construction: which distribution's kernel
  and version, and interfaces it does not need, such as ssh, are taken out.
- 2026-12-23: firewall rules that the init sends to the kernel itself are fine; a 2 s
  boot is fast enough.
- 2026-12-23: it replaces the unikernel as the relay's ready-made image.
