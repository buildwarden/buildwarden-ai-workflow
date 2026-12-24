# The minimal Linux VM as a Hyper-V boot disk

## What and why

Hyper-V boots only from UEFI, so it needs the same files in another format.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: the hyperv driver goes straight to the released image at M6.
- 2026-12-23: the common image is the default everywhere; a build of its own is for a
  platform with no viable way to use it, as Hyper-V may be. It is built on Linux.

## For the designer

- From relay-minimal-vm's review (f4): the init's DHCP client hears only replies sent to the
  broadcast address, as its messages' broadcast flag asks. A server that replies unicast all
  the same gives no lease, where `udhcpc` took one. Try the DHCP server of Hyper-V's networks
  before relying on `warden.net=dhcp` there.

## Decided without Jeff

- The image is a variant, x86_64 alone, at `target/appliance/x86_64-hyperv/`, built on Linux
  by `appliance build -platform hyperv` from the common image's kernel, init and relay.
- Its three further modules (`hv_storvsc`, `sr_mod`, `isofs`) are a list of their own,
  `appliance/modules-hyperv`: `hv_storvsc` fails to load where there is no VMBus, so in the
  one list it would stop every other hypervisor's boot.
- The UKI's stub is Alpine's `systemd-efistub` of the pinned branch, pinned by sha256 and
  moved by `appliance update`: the kernel's own stub needs load options a generation 2 VM's
  default boot entry does not give.
- Each launch's values come on the hyperv driver's relay seed (channel 2: `WARDENRELAY`,
  `warden-relay.conf`, `warden.seed=1`), unchanged, so its M6 adoption swaps the disk alone.
- The variant's fixed command line says so, `warden.keys=seed`, rather than the init
  guessing the channel from the hardware.
- No `panic=-1` on Hyper-V: a VM that resets is started again, and would offer its claim a
  second time with the same token.
- The CD must carry the label `WARDENRELAY`; its file is read up to 4 KiB, and it is
  unmounted before any link is up.
- The disk is the driver's layout (GPT, one 64 MiB FAT32 ESP, fixed VHDX) with no time or
  random identifier. Secure Boot stays off and the UKI unsigned, as the driver's disk is.
- `appliance check -platform hyperv` reads the disk back and boots it under qemu with OVMF
  and no seed, to the init's stop line: what a Linux runner can reach of the variant.
