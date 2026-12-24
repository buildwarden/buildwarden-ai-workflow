# The minimal Linux VM as a Hyper-V boot disk

## What and why

Hyper-V boots only from UEFI, so it needs the same files in another format.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: the hyperv driver goes straight to the released image at M6.
- 2026-12-23: the common image is the default everywhere; a build of its own is for a
  platform with no viable way to use it, as Hyper-V may be. It is built on Linux.
- 2026-12-24: the image sets its clock from Hyper-V ("File them for the new image", on a card
  about the three image faults). The fix is this item's, as the module list it changes is.
- 2026-12-24 (q1): no relay suites on Hyper-V and no launcher in the harness; the proof is real
  builds through the hyperv driver with this disk. In his words: "For testing I agree I want
  real build tests so we can ensure we're also getting reasonable performance out of the
  system". The brief is changed to say so, and buildwarden-specs leaves the item, which has
  nothing to change there.

## For the designer

- The performance case: the same builds, several times each, with this disk and with the
  driver's own on the same machine: the wait for the claim, the whole build's time, and a
  download-heavy build's throughput, one connection and many. Jeff set no limit: the evidence
  gives the figures side by side, and a clearly slower result goes to him as a question, not a
  fail. Tuning is relay-throughput-tuning's.
- That the driver on its trunk accepts this disk was read from its code, not tried: try it
  early in the round.
- hyperv-rounds-keep-service (filed 2026-12-24) leaves the network service installed, so that
  this round can run unattended: have it merged before the round.

- The clock fix: add `hv_utils` to `appliance/modules-hyperv`, loaded before the init first
  reads the clock. On windows-hyperv (2026-12-24) the guest's clock was 8 h behind UTC in all
  three boots without it, and right from the init's first reading with it. Like `hv_storvsc`
  it registers on VMBus, so it belongs in that list and not the common one. The round should
  compare the relay's clock with the host's UTC time.
- The image already boots there as a UKI on a VHDX, and takes a DHCP lease from the Default
  Switch. Results: https://claude.ai/artifact/9GeN2N7kMW48zgooc4FaTm.
- relay-vm-announce-address (filed 2026-12-24) cures a 60 s claim wait with a static address
  there: have it merged before the round.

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
