# K2, vz: the vz driver becomes a binary

## What and why

Scoped with Jeff on 2026-12-10, the first item of K2. `warden` is itself the vz driver's
process today: it is built with cgo, signed with the virtualization entitlement and locks
its main thread for vz, and vz's doctor, image prepare, image list and verify are
`warden`'s own code in `cmd/warden`. This item makes `warden-driver-vz` that process, so
`warden` runs vz as it runs the container driver and needs neither cgo nor signing. It is
also where K1's unproven cases are first proved: the entitlement in a child process, and
teardown when `warden` dies (K1's Decision 14).

## Decided by Jeff

- 2026-12-10: K2 is cut per driver, then by concern, seven items: vz, qemu, hyperv,
  firecracker, one each (vz then qemu on the macbook, hyperv then firecracker on
  windows-desktop, the two lanes in parallel); then "warden links no driver"; then the
  contract and suite move to buildwarden-specs; then modules with the tier-1 check. vz is
  first. Both native machines are available for it.
- 2026-12-10: the vz item is one whole conversion, and `scoped`.
- 2026-12-10: the brief, as filed. In it: done is shown on a source build on the macos-vz
  host, not on a release archive; the shared VM settings stay `warden`'s; a driver may
  import exactly the packages the five import today, `ledger` and `relaycfg` included.
- 2026-12-10: as root, `warden` uses only the driver binary beside itself, never one on
  `PATH`, and the contract says so (`sudo warden image prepare` for vz would otherwise run
  as root whichever `warden-driver-vz` is first on `PATH`).
- 2026-12-10: priority 3; it waits for no other item.
- 2026-12-10: the first native validation is run attended, on his Mac
  (`/native attended macbook`).
