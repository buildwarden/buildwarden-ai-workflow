# M2: the Linux appliance under qemu, with the VM-image launcher

## What and why

relay-core on the Linux appliance is untested until an appliance boots. The Go appliance
is built from an unpinned download, and seam 8 (FORM-32/35) contradicts how the Go init
addresses the build interface. This item builds a reproducible qemu image around
relay-native and boots it under the conformance harness through a new VM-image launcher,
so the pinned relay suites run against it. With `m2-relay-core`, it is M2's done-when.

## Decided by Jeff

All 2026-12-10, while scoping `m2-relay-core`.

- Split from M2, after `m2-relay-core`, priority 5.
- The appliance is Go's shape on a pinned, reproducible Alpine base: busybox init, the
  iptables rules unchanged, udhcpc on the upstream NIC. qemu only, x86_64 and aarch64;
  firecracker and Hyper-V come with their drivers.
- Amend relay-release-forms while it is a pre-release: FORM-32/35 allow an unaddressed
  build interface when the claimant always sends `build_link` (CLAIM-37 addresses it,
  CLAIM-38 refuses), and G3 is corrected (the Go init brings eth0 up unaddressed; its
  udhcpc runs on the upstream NIC). This item carries the amendment, since only its init
  needs it.
- No publication and no shape documents.
