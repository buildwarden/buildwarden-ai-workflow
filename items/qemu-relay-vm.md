# The qemu driver moves to the Rust relay, and runs on x86-64 Linux hosts

## What and why

Jeff, 2026-12-24: scope moving the qemu driver to the Rust relay. It is the driver's M6
adoption. The brief is "Brief: the QEMU driver moves to the Rust relay"
(https://claude.ai/artifact/BGukFHSsL78qMmP42PjZLr).

## Decided by Jeff

- 2026-12-23: qemu goes straight to the released image, not through the relay binary.
- 2026-12-24: the brief, approved on a card with one change: Intel and AMD hosts are part
  of this item, so the Linux machine validates it as well as the Mac. Priority 4.

## Read from that answer, not said by Jeff

- Intel and AMD hosts means Linux with KVM. Intel Macs are left out, since no machine here
  can validate one. The brief's page says so.

## For the designer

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
