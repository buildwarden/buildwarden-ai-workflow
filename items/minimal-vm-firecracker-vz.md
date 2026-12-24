# The minimal Linux VM on firecracker

## What and why

The image of relay-minimal-vm is to run on firecracker too, and the
conformance harness cannot launch it.

## Decided by Jeff

- Design review, 2026-12-24: "All approved" (seam, security, surface). It waits for relay-vm-restart-without-power-off (relay PR 23), recorded in `after`.
- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: this takes the place of m3-unikernel-firecracker-vz (dropped; evidence/minimal-vm-firecracker-vz/), whose launcher
  design carries over.
- 2026-12-23: the image is built once per architecture, on Linux, and tested on each
  platform. vz boots relay-minimal-vm's arm64 files as they are (its `vmlinuz` is the
  plain `Image` already); the Mac builds no image.
- 2026-12-23: vz comes out of this item and into minimal-vm-vz, at priority 4 and ahead of this
  one, since the vz driver is to run its relay in the image (approved on a card). The item's
  name keeps the "vz".
- 2026-12-24 (q1, on a card): firecracker boots the common `vmlinuz` as it is, with no unpacked
  copy. The brief is changed to say so.
- 2026-12-24 (q1, second part): not put to him, needing no answer: minimal-vm-vz merged, so the
  launcher builds on the trunk's shared `vm.go` with no wait and no copy.

## For the designer

- q1's second part needs no wait: minimal-vm-vz merged on 2026-12-24 (relay PR 21, specs PR 24),
  so its shared `vm.go` is on the trunk to build on.
- Decision 9 (a guest that resets ends firecracker) does not hold with the image as merged: its
  init asks for power-off, which firecracker has not, and the VM halts and stays up (Linux
  tester, firecracker 1.18.0, 2026-12-24). relay-vm-restart-without-power-off (filed
  2026-12-24) makes the init restart there: have it merged before the round.
- That tester booted the image's `vmlinuz` as it is, to its claim port in 3.2 s, with
  256 and 512 MiB. Results: https://claude.ai/artifact/9GeN2N7kMW48zgooc4FaTm.
- The note for vz (the DHCP client's broadcast replies) is in minimal-vm-vz's note.

## Decided without Jeff

- The launcher's table is `[firecracker]` with `binary`, as `[qemu]`'s, not `runner`: firecracker is an outside program, as qemu is, and vz's `runner` is the harness's own.
- firecracker is fetched to `target/conformance/bin/firecracker`, beside the suites and vzrun, and `[firecracker]` sits before `[appliance]` in `pins.toml`, whose tables `appliance update` keeps last.
- `-smoke` on x86_64 takes the firecracker target by its rule as it stands (the images of the host's architecture on their kernel link), so it needs `/dev/kvm`: no special case leaves it out on a host without KVM.
- The target's command line has `reboot=k`, so that a guest that resets ends firecracker, as `-no-reboot` ends qemu; `pci=off` is firecracker's own word, not the target's.
- The old design's throughput rows, vz and Hermit parts do not carry over: throughput is relay-throughput-tuning's, vz is minimal-vm-vz's.
- Decision 9 rests on relay-vm-restart-without-power-off: the design's merge order puts its PR
  (relay PR 23) first, and the linux-kvm round runs at a relay head that has it. This item's
  `after` does not name it; the item file is not the designer's to edit.
- The target's `kernel` is `target/appliance/x86_64/vmlinuz`, the file the qemu target boots,
  and `[firecracker].kernel` takes what firecracker's boot-source takes, a `bzImage` or an ELF.
- Build: every VM launcher's start makes the instance a directory of its own (mode 0700, removed
  by Stop), which vm.go hands the program's argv; only firecracker writes to it (its
  configuration), so the token file has one shared home and lifetime.
- Build: `relay.pre_claim_address = false` on a non-`ip` link is allowed for firecracker as for
  qemu and vz, so that a firecracker target on `frames` gets the launcher's own refusal, not the
  generic one.
- Build: `launch.Attach` takes a firecracker target before the darwin branch, so that on any
  host but linux/amd64 the refusal is the design's wording.
- Build: the launcher's stand-in tests run on the host process's socket links (no root, tier 0),
  like vz's; the persistent taps were checked by hand as root here (reopened by name with
  `IFF_VNET_HDR`, as firecracker opens them). The real boot is linux-kvm's round.

## Merge order

1. buildwarden-specs PR 26.
2. buildwarden-relay PR 26, whose pins name specs PR 26's head (`INTERIM`) until its tags are
   made; its last commit then moves the pins to the tags.
