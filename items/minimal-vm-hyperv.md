# The minimal Linux VM as a Hyper-V boot disk

## What and why

Hyper-V boots only from UEFI, so it needs the same files in another format.

## Decided by Jeff

- Design review, 2026-12-24: "All approved" (security, surface).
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
- 2026-12-24 (q2, on a card): "Local kit for this round only". The round pins the driver to kit
  trunk 84a20562 in its worktree only, uncommitted, for both disks, and case 2 uses warden-dev.
  The driver's real pin move waits for its M6 move.
- 2026-12-24 (card, after round 2 failed on HTTPS): "Driver corrects it when the build starts".
  The driver's start script moves the build VM's clock from the host's local time to UTC; its integration
  services stay off. The round tries it locally (evidence/minimal-vm-hyperv/guest-clock.patch);
  it ships in the driver's M6 move, not before: the old relay's clock has the same error, so alone
  it breaks HTTPS on hosts far enough east of UTC.
- 2026-12-25 (q3, card): "A follow-up item" releases the Hyper-V disk: the idea
  relay-release-hyperv-disk, due before the hyperv driver's M6 move. This item merges with
  the disk as a CI artifact only.
- 2026-12-25 (q4, card): "Use public downloads only" for case 5: Alpine's netboot tarball over 1
  and 8 connections with each disk; no server on the host.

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
- Its further modules (`hv_utils`, `hv_storvsc`, `sr_mod`, `isofs`) are a list of their own,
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
- `appliance check -platform hyperv` reads the disk back and boots it under qemu with OVMF,
  to `init: stopped: loading hv_utils: `: with no VMBus the variant's first module cannot
  load, so the seed's stop line, which the design first named, is out of qemu's reach.
- The clock fix is `hv_utils`, first in `appliance/modules-hyperv`, so the clock is the
  host's before the relay starts.
- The windows-hyperv round boots CI's `appliance-x86_64-hyperv` of the pushed head, put
  beside a copy of the driver from its trunk under the driver's disk name with a stamp the
  round writes; the relay repository gains no file of the driver's. The round's scripts
  and the throughput build are kept verbatim in the evidence.
- The round's cases: adoption first (a fail there is a driver change, Jeff's); the
  driver's `make build-link`; the relay's log times within 2 s of the host's UTC; five
  alternated builds per disk for the claim wait and the build's time; throughput of
  the pinned netboot tarball over HTTPS, one connection and 8.
- relay-vm-announce-address is merged into this branch, and hyperv-rounds-keep-service
  into the driver's trunk, before the round.
- Build: the disk's formats (the UKI's PE sections, FAT32, GPT, fixed VHDX) are written by
  xtask itself: mformat, sgdisk and qemu-img each put a serial, a random GUID or a time in
  theirs. Every identifier is derived from the UKI's sha256; the VHDX's block size is qemu-img's
  for a disk this small (8 MiB), which Hyper-V boots the driver's disk with.
- Build: the FAT has no volume label (the driver's says WARDENESP): a label wants a twin entry
  in the root, beside EFI, which the read-back refuses.
- Build: a word of the seed that is not a `warden.` key is refused, named by its key alone
  (the command line skips the kernel's words; the seed holds only keys). `warden.keys` in a
  seed is "not a boot key"; a CD with no ISO 9660 primary volume descriptor stops with "the
  CD's label is none: ...".
- Build: `appliance update` takes the stub's sha256 from its download: Alpine's index gives
  none for the package file. A stub that moves alone, or changes its sha256 at one version, is
  not a simple update.
- Build, merging the trunk with relay-shape-linux-vm: the variant's `manifest.json` carries the
  kernel's `license` and `source_offer`, since it has the common manifest's keys, and
  `docs/running.md` says that the variant is not of the shape `linux-vm/v1` and that no release
  carries it. The design has relay-shape-linux-vm publish the variant's files; that item left
  Hyper-V's disk to its own item, so neither has built its release.
