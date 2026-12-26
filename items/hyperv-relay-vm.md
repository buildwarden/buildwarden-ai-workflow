# The hyperv driver moves to the released relay disk

## What and why

The hyperv driver's M6 adoption, with the build VM's clock fix in the same change. It takes the
place of the idea hyperv-build-vm-clock.
Briefs: https://claude.ai/artifact/9SWkcDfNHh3KNS8Zg4RDtx.

## Decided by Jeff

- 2026-12-23: hyperv goes straight to the released image.
- 2026-12-24 (card): the driver corrects the build VM's clock when the build starts.
- 2026-12-25 (card): "Approve both, at priority 4", this brief and relay-release-hyperv-disk's.
- 2026-12-26 (q1, card): "Yes, push both": relay v1.0.0-dev.1 and kit v0.7.0-dev.8 are published.
- 2026-12-26 (card): "Yes, split the docs out": buildwarden's pages (PR 211, written and reviewed
  with this item) are the item hyperv-relay-vm-docs, after this one, so that the Mac, which
  buildwarden's changes owe a run, needs no clone of this driver.

## For the designer

- The relay VM's size comes from `relay_memory_mb` and `relay_cpus` (relay-vm-footprint, Jeff
  2026-12-25), with its
  default CPUs (4, or half the host's rounded up, whichever is lower); this driver lists and honours both keys.
- It is after relay-ecdsa-ca-windows-curl, which gives the relay's authority an RSA key
  (Jeff, 2026-12-25). The `--write-out` build here is that item's check on Windows.
- The build also needs a relay release that carries the disk, which Jeff tags once both
  items it is after have merged.
- The clock: evidence/minimal-vm-hyperv/guest-clock.patch, and the two tests it changes,
  TestStageSeedDir and TestStageSeedDirConfiguredLink. It subtracts the host's offset. It
  assumes a guest in UTC, which `image prepare` sets; a disk given with `--image` may not be.
- The kit: v0.7.0-dev.7 leaves `upstream_ca_certs` out of the claim, which the Rust relay
  refuses; 84a205622f79 works (the round's evidence has the diff).
- The seed CD the driver writes (relayseed.go) is unchanged for the new disk.
- relaysource.Get names files by role, without `.vhdx`, and does not return `memory_mib`
  (qemu-relay-vm's q1 asks about the latter).
- `tools/build-link` expects today's reach through the relay; the Rust relay answers 502 for
  private, loopback and metadata addresses.
- Figures to compare with: evidence/minimal-vm-hyperv/windows-hyperv-a597e4e0d6f8.md.

## Decided without Jeff

- The default source is the first relay pre-release with a `hyperv-vm/v1` entry, which Jeff tags
  at or after 040b345 (it also has the RSA authority); the kit pin moves to his first kit tag at or
  after 88824a2, since `module-check.sh` takes only a tag. Both tags come before the build.
- `relay_shapes` accepts `hyperv-vm/v1` alone: Hyper-V boots only a disk, and the driver no longer
  builds one.
- The tests of the driver's own disk (its recipe, stamps and doctor rows) go with it: the brief
  removes that behaviour.
- `Get`'s copy is renamed to `relay-disk.vhdx` in the work directory, and the relay VM boots a
  differencing disk over it, as today: Hyper-V opens a disk by its extension, and the cache is
  never handed to Hyper-V.
- The relay VM's Time Synchronization is turned on and read back (HYPERVVM-10), and
  `relayVMScript`'s own 512 MiB and 2 CPUs go.
- The relay VM's limits: the host's physical memory and logical processors; memory that is not a
  multiple of 2 MiB is refused, since Hyper-V takes only that, the release's figure included.
- The relay's console is kept as `relay.log`, the token replaced, and a relay VM read off before
  its claim is reported with `exited` (DRV-48); a panic that halts the VM ends at the claim's
  deadline.
- The clock line corrects by the guest's offset minus the host's, which is the tested patch's for
  the prepared (UTC) image and right for an `--image` disk in another zone too.
- doctor's `Relay boot disk` row becomes a `Relay` row: the keys, the source and the size known
  without the release.
- build-link's relay-side lines are judged: refused addresses must answer 502 in the ledger; a
  public host address is expected carried and recorded.
- A host's own public address is documented as reached and not refused, as Jeff chose for qemu
  (qemu-relay-vm, q1.2): this departs from the brief's use case on such hosts, raised for his
  review.
- Build: the relay is v1.0.0-dev.1 and the kit v0.7.0-dev.8. `Get`, run against the real release
  from Linux, gave its `hyperv-vm/v1` disk and 512 MiB, checked by its manifest.
- Build: Time Synchronization is found by the service's Id, since its name is in Windows' language.
- Build: a gone relay VM is reported as one that powered off, as the build VM is; the watch waits
  up to 2 s for the console's last output.
- Build: `relay.log` ends when the teardown has turned the relay VM off; with `--keep-vms`, when the
  build ends. A line on standard error says when part of the console could not be read.
- Build: build-link also asks the relay for its own loopback, and fails when a listener at a refused
  address hears anything, or the one at a carried address nothing. Its evidence records `warden
  doctor`'s output in place of the old disk's source stamp.
- Build: one existing check of build-link's listeners now expects a request at 127.0.0.1 to be a
  stray, since the relay refuses that address.
- Build: Hyper-V disconnects the console's pipe when the relay VM is off (error 233, seen in
  minimal-vm-hyperv's evidence); the driver takes that for the console's end, not for a failure.
- Build: the memory limit is the host's physical memory rounded down to an even MiB, and the fix for
  a `relay_memory_mb` of 1 names only 2. The design gives the host's figure and always both: either
  could name a value that is itself refused. An odd value is refused before the release is read, so
  `<n-1>` can still be below the release's figure; the next run's refusal then names that figure.

## Merge order

This item, then hyperv-relay-vm-docs, whose pages describe and link what this one adds.

## The round at 2417d7c (2026-12-26)

Cases 1 to 7 passed (`evidence/hyperv-relay-vm/windows-hyperv-2417d7c728e1.md`), and the Time
Synchronization service's Id is confirmed there. Its case 8 failed by the test's own choice of port, not
the driver's: a relay VM takes a build's connections to an address on ports 80 and 443 alone
(`appliance/firewall.nft` in buildwarden-relay) and drops the rest, whatever `upstream_allow` lists, so
nothing for port 18081 could reach the relay or the ledger. No code changes; how the round goes on:

- Case 8: the host's service listens on port 80 of the host's NAT address, and the build asks
  `http://<that address>/case8`. Without `upstream_allow`: 502, in the ledger, nothing at the service.
  With it: 200, in the ledger. If the host's firewall keeps the relay VM from the service, a
  temporary inbound rule for that program and port is Jeff's elevated step, removed after the round.
- Case 6's "within vmPoll" is the watch's reading of the VM, which nothing prints; the build's end adds
  the teardown. 8.3 s in all, with the right message, is as designed.
- Case 7: `New-VM` gives both VMs dynamic memory on that Windows, as at the trunk. The relay's image has
  no balloon driver, so the VM keeps its startup memory; the design states startup memory alone.
- Case 10's lifecycle needs the service's own NAT, so it runs in the same visit as case 9's half on it.

## What only windows-hyperv can prove

Nothing here was run on Windows or Hyper-V: the PowerShell was run on Linux against stand-ins for the
cmdlets, and the Windows files were compiled and linted. The service is not touched.

- The release's disk, as `relay-disk.vhdx` in the work directory, boots as the parent of
  `relay.vhdx`, takes the seed, and is claimed.
- Time Synchronization is found by its Id, turns on, and reads back on before the start.
- The COM1 pipe is opened early enough that `relay.log` has the image's first line, by an account
  that is not elevated; the pipe ends when the VM is off, so the teardown does not wait
  and no line says `relay.log` is not whole.
- The host's processors and memory as Windows gives them, the size `Get-VM` shows, and each refusal.
- A relay VM turned off before its claim ends the build with its last lines.
- The guest's clock on hosts east and west of UTC, and an HTTPS fetch there; curl 8.8.0 with
  `--write-out`.
- build-link's verdicts in both configurations, and `[vm] upstream_allow` with the host's NAT
  address.
- The build's time against 45 s, and the conformance smoke.
