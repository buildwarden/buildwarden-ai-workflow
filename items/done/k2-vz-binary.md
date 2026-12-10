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
- 2026-12-10: no root rule. `warden` finds a driver the same way under sudo as without
  it, `PATH` included: sudo usage does not deviate from non-sudo usage. (A rule that, as
  root, `warden` takes no driver from `PATH` was proposed in the sitting and filed in the
  brief; he withdrew it the same day, and the brief no longer has it.) The lookup, DRV-6
  and K1's security note stay as they are.
- 2026-12-10: priority 3; it waits for no other item.
- 2026-12-10: the first native validation is run attended, on his Mac
  (`/native attended macbook`).
- 2026-12-10: the layer stamp is left as it is. The vz binary writes `prepared_by` in the
  form the other VM drivers write, through the kit's existing function, with no
  specification edit; the driver binary supplies the version, so a source build still reads
  "warden dev". The brief's line on the driver stamping its own name and version is taken
  out. His reason: `prepared_by` is a metadata record, not the image's recorded fingerprint
  for the environment, and cannot be kept consistent build to build; where it belongs is
  the idea `prepared-image-metadata-file`.
- 2026-12-10: `warden-driver-vz` is built and signed only on darwin/arm64. Elsewhere
  `--driver vz` gives the generic "driver not found", and `driver list` shows it as not
  found; the installation and guide pages are reworded. This reverses the specific
  platform and no-cgo messages he confirmed in vz-nocgo-build's design review. Known with
  it: until the vz driver is released, a released macOS `warden` cannot run vz.
- 2026-12-10: `reap` kills a surviving `run` process of the build. `run` records its own
  process ID, start time and executable before it creates anything; `reap` kills a
  surviving process only if all three still match, then the relay, then the work
  directory. The brief's "the relay child and the disk clones" is widened by this: without
  it `reap` would report success over a live VM, which DRV-24 forbids.
- 2026-12-10: use case 2, "do not outlive it", means gone after a later `warden clean` at
  worst. If the driver tears down on its own, nothing is left; if it hangs, the next clean
  or build-time reap removes it. No deadline inside the driver and no contract change for
  it, unless the Mac shows the VM survives a killed driver.
- 2026-12-10: `image list` and `image verify` with no `--driver` keep the one lookup rule,
  `PATH` included, as merged code does (the point K1 left to K2).
- 2026-12-10: seven points the design decided, read to him and accepted as written: the two
  doctor report helpers move from `cmd/warden/host.go` to the kit's package `driver` (not
  the brief's "no code moves", which is about the kit boundary); `warden setup`'s added
  clause and `image prepare`'s `--os` refusal are general rules for a driver binary;
  `reap` sends `SIGKILL` and waits up to 10 seconds per process; `describe`'s `guest_os`
  stays `linux`; the entitlement check still passes when the process cannot find its own
  executable path, as today; a `--keep-vms` build's kept directory is still never removed
  by `warden clean`; a later native round that owes the sudo case needs him at the Mac.
- 2026-12-10 (q1): the integration script's case `warden clean --driver vz`, which on
  Linux is now "driver not found", runs as `warden clean --driver qemu`, still expecting
  exit 0 and the project's program not run.

## Decided without Jeff

- The design moves two doctor report helpers to the kit's package `driver`. A third function
  moved with them, image verify's report of one layer cache (`LayerCache.Report`, from
  `cmd/warden`'s `verifyLayerCache`): the driver and `warden` both print those lines, and one
  copy keeps them the same.
- The design gives `warden doctor --help`'s vz text as one sentence. It is printed over two
  lines, as the help's other long entries are, to stay inside the help's width.
- `reap` compares the recorded start time before the executable, so a process of another
  user that took the recorded ID, whose executable cannot be read, is left and is no error. A
  zombie counts as gone. Relay candidates are found by command name and then by their
  executable's path; a candidate whose path cannot be read is an error, not a pass.
- A state file that names no temporary root is an error of `reap` with a fix, not `removed 0`:
  `run` always writes the root, so such a file is not one the driver wrote.
- The driver's `image-prepare` refuses an `os` other than `macos` itself as well; `warden`
  refuses it first for a bundled driver, by the design's rule.
- The design has the test that the kit calls a command's function on `Main`'s goroutine as
  one of the kit's. It is in `cmd/warden-driver-vz` instead, over the real `drivercmd.Main` in
  a process: `driver/drivercmd/` is the driver-contract seam's code, and tier 1 refuses a new
  file there without an edit of the specification, which decision 2 leaves alone.
