# The firecracker driver moves to the Rust relay

## What and why

It is the firecracker driver's M6 adoption, the last driver's: it boots the relay's released Linux
VM image in place of a VM built from the Go relay. The model is qemu-relay-vm.

## Decided by Jeff

- 2026-12-24: Firecracker boots the common kernel as it is, with no unpacked copy.
- 2026-12-26: the brief, approved in words in the thread "Move Firecracker driver to new relay":
  "Makes sense if it's the default across the other drivers. I think we should file a later item on
  considering the firecracker driver from a multi-build perspective (I.e. based on slot count,
  tuning and balancing capacity between relay and guest vms). Otherwise, it's approved". So the
  relay VM's size follows the shared rules; the later item is firecracker-many-builds-tuning.
  Priority 4.
- 2026-12-26, on a card: "Approve both designs", this one and linux-vm-reset-machines's, as written
  at that date. `wf` takes no mark here until that item merges: this is his final design review, to be
  marked then if the design has not changed.

## Decided without Jeff

- `firecracker-firewalld-refused` is closed with this brief: build-link-firecracker took it in, and
  setup, doctor and the per-build check ask firewalld the zone of each upstream TAP.
- buildwarden's pages are an item of their own, as he chose for hyperv-relay-vm.
- What linux-vm-reset-machines's q1 settled (LINUXVM-22) leaves the design unchanged: a relay image
  that stops before it reads the kernel's log halts, and its Firecracker process stays up. The
  driver sees no exit then, so the build ends when the claim's wait does, and teardown kills the VM.
- Every stop of the relay VM is reported in the early stop's form, not only one before its claim.
- `lastLines` gives 8 lines, not qemu's 5: the kernel's and Firecracker's own closing lines come
  after the reason.
- Both VMs' consoles are followed from their private files, the build VM's too, so `-v` with
  `--keep-vms` breaks no pipe under either.
- `doctor` prints its whole report before it refuses the relay VM's size, and adds no line for it.
- `tools/build-link` tells the relay's refusal from a dial that failed by the reason in
  `relay.log`, since both are `502`. So "carried" holds on a host with no metadata service. A
  host whose gateway is not private also tries 192.168.255.254. Its `upstream_allow` build is
  direct boot only: the key changes the relay, not the slot.
- `hold-tap`'s always-true error check is gone from `tools/build-link`: the trunk's own `make lint`
  fails on it under Go 1.27, though not in CI (Go 1.26).
- AGENTS.md's timing case uses the head's kernel and launcher, and case 5's Go relay initramfs, for
  the trunk's builds, so that no kernel is built twice.
- The design's Tests item 6 said that with `--keep-vms` both VMs still run after the driver ends.
  Native case 3 and the guide now say that the relay VM does: a finished build's VM ends with its
  script, on the trunk too, as the linux-kvm round at 2aad888 saw. By the code, the guest resets
  (direct boot: warden-io, its init, exits and the kernel panics; a disk image: the seed's last
  command is `reboot -f`). The case still protects that what is kept outlives the driver and that `warden
  clean` removes it.

## Known

- The image booted on Firecracker 1.18.0 with this driver's command line, with 256 and 512 MiB, and
  its claim port answered in 3.2 s. No build has run through it there.
