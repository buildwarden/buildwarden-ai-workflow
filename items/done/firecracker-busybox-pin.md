# firecracker-busybox-pin

## What and why

The `tier2` workflow fails on every pull request to the program trunk: the
firecracker boot image is built from a pinned Alpine package,
`busybox-static-1.37.0-r14`, which Alpine no longer serves. The pin moves to
`1.37.0-r15` with its checksum. What it saves: every item on the trunk,
`driver-suite-tiers` first, waiting on a check it cannot make green.

## Decided by Jeff

- 2026-12-12: the fix is the two-line pin bump, scoped now. The wider problem,
  that an exact Alpine pin goes stale when Alpine republishes, is not part of
  it.

## Decided without Jeff

- The brief names the two lines in `tools/firecracker-vm/build-initramfs.sh`;
  the build also moves the same pin in `tools/build-vm/build-initramfs.sh`
  (aarch64, checksum `47e3f057…51b76` of the file as downloaded). An existing
  test, `TestDirectBootBusyboxPins`, holds the two scripts' `BUSYBOX_VERSION`
  equal, and Alpine no longer serves the aarch64 `r14` either (404).
