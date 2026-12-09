# The qemu driver supports Windows guests

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

A potential feature, unscoped: Windows guests under qemu (on the Mac, macos-qemu). Today a
Windows build under qemu does not work: the guest boots to the desktop with no network,
never fetches `/bootstrap`, sends the relay nothing and powers off (native gap
`qemu-windows-guest-package`, attended run on main cc6119e, 2026-10-31; the prepare half
passes since buildwarden/buildwarden#73, seed as removable media). Nothing since has
touched the guest side apart from K1 (136be78). COM1 is silent on qemu virt, so the
investigation needs `C:\warden\warden-run.log` from inside the guest.

The old backlog's deferred qemu Windows gaps become its validation cases, once a Windows
guest builds:

- the shared Windows guest package and prepare-time tuning (`qemu-windows-guest-package`);
- a build on the default build link and on a non-default `build_link`
  (`build-link-subnet-qemu-windows`; its `--ip` half is stale since 152b1d8);
- `warden-run.log` shows `initialize --gateway=<relay>` with no `--ip`, and the NIC holds
  the relay's lease (`hyperv-relay-per-build-channel-qemu-windows`);
- a Windows build through warden's own build sequence, unvalidated natively since K1
  (`driver-contract-qemu-windows`);
- a build that starts the background refresh, or fails to, still completes; the freshness
  half passed on 2026-11-20 (`detached-prepare-windows-exe-qemu`);
- the Windows ENVIRONMENT record verifies with `inspect --verify-disks`, disk and nvram,
  source prepared; the Linux half passes (`qemu-environment-descriptors`).

`prebuilt-artifacts-qemu-windows` stays with the held item `prebuilt-artifacts`. The exit
watch is its own idea, `qemu-build-vm-exit-watch`. S3, `build-link-qemu` and M6 change
qemu's network path, so the investigation is done against the driver as the program leaves
it, in buildwarden/buildwarden-driver-qemu.

## Decided by Jeff

- 2026-11-23: cross-OS validation (a Windows guest under qemu on the Mac) deferred until he
  reopens it.
- 2026-12-09: kept as an unscoped item, to potentially support Windows over qemu in the qemu
  driver.
