# The qemu driver moves to the Rust relay, and runs on x86-64 Linux hosts

## What and why

Jeff, 2026-12-24: scope moving the qemu driver to the Rust relay. It is the driver's M6
adoption. The brief is "Brief: the QEMU driver moves to the Rust relay"
(https://claude.ai/artifact/BGukFHSsL78qMmP42PjZLr).

## Decided by Jeff

- 2026-12-23: qemu goes straight to the released image, not through the relay binary.
- 2026-12-24: the brief, approved on a card with one change: Intel and AMD hosts are part
  of this item, so the Linux machine validates it as well as the Mac. Priority 4.
- 2026-12-25 (q1.1), in words: "For the relay vm's memory and vcpu footprint, let's have it be
  configurable with sane defaults and minimum floors". That is relay-vm-footprint, merged: this
  driver honours `relay_memory_mb` and `relay_cpus`, with the release's memory and the shared
  default CPUs.
- 2026-12-25 (q1.2), on a card: "No, document it and fix it later". A host's own public address
  is documented as reached through the relay; refusing it is relay-reaches-host-public-address,
  which does not block this item.

- 2026-12-26 (q2), on a card: "Yes, push both". Relay v1.0.0-dev.1 is published, so the
  driver's pin moves to it before the driver merges, and the hosts run again.

## Read from that answer, not said by Jeff

- Intel and AMD hosts means Linux with KVM. Intel Macs are left out, since no machine here
  can validate one. The brief's page says so.

## Decided without Jeff

- The default source was release v0.1.0-dev.3, the first with the image and the refusal of
  private addresses, until q2's answer; the container driver's v0.1.0-dev.2 has neither.
- The three keys are read as the container driver reads them, in this driver's own code: a
  driver imports no other driver, and the kit has no shared reader.
- The relay VM boots with `-no-reboot` and `panic=-1`, so that a panic or a reset ends it
  instead of booting it again with the same token; and with no `warden.net` word, since
  LINUXVM-12 allows no `warden.` word beyond the token and the static ones.
- The relay's console is kept as `relay.log` in the output directory, with the claim token
  replaced: the kernel prints its command line, token included (seen in the trial below).
- A relay that stops before its claim is reported with `exited` (DRV-48), which warden
  already turns into a cancelled claim; `capabilities.exited` stays false, since the
  contract suite's case for it ends the build VM, which is qemu-build-vm-exit-watch's.
- One machine type per host architecture for every VM, Windows' included, which stay
  unvalidated on x86-64; `max` in place of `qemu64` under TCG on x86-64.
- No UEFI firmware, and a `/dev/kvm` that cannot be opened, are refused with a fix, in place
  of QEMU's failure; the absent-`/dev/kvm` fallback to TCG is kept as it is.
- The build VM's kernel is Alpine 3.21's linux-virt, pinned by digest like busybox.
- buildwarden's docs also cover `drivers.md`, `output.md` (`relay.log`) and
  `network-isolation.md`'s metadata row, which describe this driver's relay and reach
  (UX-01), beside the configuration and bootstrap pages the brief names.
- `loop-profile.yaml` keeps `qemu-any` as it is and adds `linux-kvm`.
- Filed relay-reaches-host-public-address (q1.2).
- The relay VM's limits: the host's physical memory, and 32 CPUs on every host, one number below
  what QEMU's machines take, not each accelerator's own maximum. relay-vm-footprint left both to
  this item. `macos-qemu` tries 32 under HVF.
- The pinned release, v1.0.0-dev.1 (q2), brings what v0.1.0-dev.3 lacked:
  relay-close-lost-at-completion's fix (the last response's end is in the ledger when the build
  completes right after it), the RSA authority, and `[relay] trailing_download_timeout_seconds`.
  Its image has dev.3's kernel, by digest, and memory; only its init and relay differ.
- The kit pin stays 88824a2: its relaysource reads the new release's manifest, whose Hyper-V and
  container image entries it passes over. The trailing timeout is `warden`'s to send, so it needs
  a `warden` of 0.7.0-dev.8 or later, which the guide says; `make build`'s, at the pin, has not
  the key.
- buildwarden's `cli.md` and `configuration.md` say that this driver's relay takes that key: the
  trunk merged in said that no driver's does.
- Case 5's comparison runs the linked copy from a buildwarden checkout at the pin: this
  repository's `make assets` no longer builds the Go relay VM that copy needs.
- At build: the driver finds the build VM's kernel and initramfs beside itself only. A buildwarden
  source tree above it, where it also looked, holds the Go relay VM's kernel.
- At build: x86-64 firmware is given to QEMU as read-only flash, not `-bios`, which refuses QEMU's
  own `edk2-x86_64-code.fd` and Ubuntu's `OVMF_CODE_4M.fd` by their size. The firmware list also
  has Debian's and Fedora's paths; Fedora's are untried.
- At build: "the console's last lines" are five, ending at a kernel panic's own line.
- At build: a relay that refuses a claim field gets the fix "set relay_source to a newer relay
  release", since no relay is built here any more.
- At build: the CPU under WHPX on x86-64 stays `qemu64` (Windows image preparation alone).
- At build: a kernel module missing from linux-virt fails `make assets`; it was skipped.
- At build: build-link's host listeners answer `204`, so that a carried address is told from a
  refused one, and an address the relay carries must be heard there. A router that is not private
  is someone else's: recorded, its answer relay-side. q35's own SATA controller and SMBus, which
  QEMU cannot leave out, are allowed among the guest's devices, one of each, and the controller
  only when the guest's kernel shows nothing on its ports (f1): a drive there shows nowhere else.
- At build: buildwarden's `cli.md`, `corporate-networks.md` and `first-build.md` changed too, where
  they said that no driver takes `upstream_allow` or that qemu writes no `relay.log`.

## Merge order

buildwarden-driver-qemu first, then buildwarden, whose pages describe and link what the first adds.

## Tried (2026-12-25, a cloud Linux x86-64 sandbox, Ubuntu 24.04, qemu 8.2.2, TCG, no KVM)

- The v0.1.0-dev.3 amd64 image on `q35`, 2 CPUs, 512 MiB, the build link as an inherited
  stream socket (fd 3, the driver's netdev) and the user network with the claim port
  forwarded: `relay 0.1.0-dev.3 started: mode vm, claim address 10.0.2.15:8301, build
  interface eth0`, and the claim port answered 404 to a GET within 6 s.
- With no claim token: `init: stopped: warden.claim_token is missing: ...`, an ACPI S5
  power-off, and QEMU exited 0.
- The kernel printed `Command line:` and `Kernel command line:` with the token.
- Ubuntu 24.04's OVMF is `/usr/share/OVMF/OVMF_CODE_4M.fd` (split) and
  `/usr/share/ovmf/OVMF.fd` (combined); none of the driver's three x86-64 paths exists.
- Later that day, the pinned image under TCG with user networking on both NICs: it started its
  relay with 1 CPU and 512 MiB on `q35` and on arm64's `virt`, and with 32 CPUs in 19 s on
  `q35` and 15 s on `virt` (4 host cores); with 64 on `virt` it took more than 150 s.
  QEMU refused 513 CPUs on `virt` (`max ... is 512`), 256 on `q35` (`APIC ID 255 is
  invalid`), and more memory than the host has (`cannot set up guest memory`, exit 1).
- Not tried: a build VM on the other end, KVM, HVF.
- 2026-12-26, v1.0.0-dev.1 as the driver's default, direct-boot builds under TCG on `q35`: the
  pinned kit downloaded the release, and with `relay_verify = "manifest"` built with it; an
  `upstream_allow` address was carried and 169.254.169.254 answered 502. With kit v0.7.0-dev.8's
  `warden` and a 60 s trailing timeout, a download still running at the end was waited for and
  recorded whole. All ledgers verified.

## For the designer

- The relay VM's size comes from `relay_memory_mb` and `relay_cpus` (relay-vm-footprint, Jeff
  2026-12-25), with its
  default CPUs (4, or half the host's rounded up, whichever is lower); this driver lists and honours both keys.
- A relay release that carries the image must exist before the build: relay-shape-linux-vm
  gives the release its shape, and Jeff makes the tag.
- The driver boots `virt` everywhere (vm.go, prepare.go, winacq.go). `cpuForAccel` gives
  x86-64 `qemu64` without KVM. The relay's own check boots x86_64 on `q35`.
- `efiCodePath` looks for x86-64 firmware in three places only. OVMF's file names differ
  between distributions; check the Linux machine's.
- `tools/build-vm/build-initramfs.sh` is aarch64 throughout, and takes linux-virt.apk from
  the Go relay VM's build cache (RELAY_CACHE). Alpine keeps only a branch's current package.
- loop-profile.yaml has no native check for linux-kvm, only macos-qemu and qemu-any. Add it,
  and the Linux steps in AGENTS.md, "Tests". The Linux machine has 2 vCPUs, nested KVM.
- The image has booted under QEMU on the Mac with the same user network and forwarded claim
  port (evidence/relay-minimal-vm/macos-qemu-2dc0bf8c4c01.md), but not with this driver's
  inherited stream socket as the build link: try that first.
- How a driver reads the three relay keys and pins its default release is shared with the
  container driver's adoption. Reuse whichever is built first.
- `tools/build-link` expects today's reach (10.0.2.2, the LAN, 169.254.169.254) to be
  carried upstream; the Rust relay answers 502.
- On qemu's user network the host is 10.0.2.2, which is what `upstream_allow` lists for it.
