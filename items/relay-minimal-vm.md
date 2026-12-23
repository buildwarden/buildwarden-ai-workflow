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
- 2026-12-23 (q1, with the design): the harness gains a target key that leaves out GUEST-4
  to GUEST-7 for this image on the Mac, so buildwarden-specs joins the item; he makes a
  development tag once it has merged.
- 2026-12-23: the design as written, in his final review, the end of the legacy iptables
  backend among it.

## Decided without Jeff

- The names of today's appliance stay (directory, commands, targets, output paths).
- The init is a workspace member at `appliance/init`, outside `crates/`: it must read files
  and start the relay, which relay code may not. It adds no crate to the lock file.
- The legacy iptables backend goes, though m2-relay-appliance's q1 asked for both: the
  brief's one init with no `unsafe` and no other program cannot carry it, and the pinned
  kernel does not have it.
- DHCP is a small client in the init, over an ordinary UDP socket. The lease is taken once
  and not renewed, as today.
- A DHCP lease with no netmask or no router stops the boot, where today's init guesses /24
  or goes on with no route.
- IPv6 goes off before the links come up, and forwarding on only after the firewall.
- The relay in the image is not stripped again (0.27 MB more), so its checksum is the
  released binary's.
- The manifest is JSON, `manifest.json` beside the two files.
- `appliance build` also runs on macOS and takes `-arch`; two commands are new, `appliance
  check` (boots, DHCP, refusals) and `appliance check-firewall` (the rules, as root).

## For the builder

- The image works unchanged at any vCPU count, which the driver chooses. Setting
  the cards' queues to it is relay-throughput-tuning's, in the init: nothing of
  it is built here, and nothing here gets in its way.
