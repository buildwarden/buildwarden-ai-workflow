# K2, vz: the vz driver becomes the binary `warden-driver-vz`, design

`warden` is the vz driver's process today: built with cgo, signed with the virtualization
entitlement, its main thread locked, and vz's doctor, image prepare, image list and image
verify its own code. This item makes `cmd/warden-driver-vz` that process, behind contract v1 as
K1 left it, so that `warden` runs vz as it runs the container driver and is built without cgo
and without a signing step. Two things K1 could not show are shown here first, on the Mac: that
the entitlement is honoured in a child of an unsigned `warden`, and that the VM does not
outlive its driver. If either fails, contract v1 changes in this item.

## Decisions

1. The brief's approach. "One whole conversion. cmd/warden-driver-vz is the entitled process:
   cgo on darwin/arm64, signed, main thread locked; make build signs it
   in place of warden, and the macos-vz native check reads its entitlement. vz's doctor, macOS
   image prepare, image list and verify move behind the driver's commands; vz's row leaves
   linked.go, and warden drops cgo, the signing and the main-thread lock. reap is written for
   vz: the relay child and the disk clones in the work directory. vz takes its relay from the
   kit's relay source and verifies it. The kit boundary is written down: a driver may import
   exactly the packages the five import today, ledger and relaycfg included; no code moves for
   it. The design names the two unknowns (the entitlement in a child process, teardown when
   warden dies) as the first things native validation must show; if either fails, contract v1
   changes in this item." Jeff's decisions of 2026-12-10 widen `reap` (decision 6), leave the
   layer stamp (decision 9) and build the driver on darwin/arm64 only (decision 13).
2. Contract v1 is not edited. `specs/driver-contract/v1.md`, its schema, the lookup (DRV-6)
   and K1's security note stay as they are, under sudo as without it. The driver meets DRV-24,
   DRV-50, DRV-51 and DRV-61 as written, and `warden` DRV-52 and DRV-54 with the exec transport
   it has. Why: K1's Decision 14 left vz to prove the process model, not to change it. The one
   exception is a failed unknown (Tests). One file under a seam path changes,
   `conformance/driver/static_test.go`: it gains a row for vz beside the container driver's,
   and no requirement and nothing the suite does changes.
3. `cmd/warden-driver-vz` is `drivercmd.Main` over one `*drivercmd.Driver` for vz, as
   `cmd/warden-driver-container` is over `container.Driver()`. On darwin/arm64 an `init` of its
   package `main` calls `runtime.LockOSThread()`, the one `cmd/warden/main_darwin_arm64.go`
   has today, which is deleted. Why: the IPSW restore services the main run loop on its
   caller's thread (`vz_darwin_arm64.m`), and the kit calls every command's function on the
   goroutine `Main` runs on. That property of the kit is stated in `drivercmd`'s
   documentation and held by a test, since vz now depends on it.
4. `describe` reports name `vz`, vendor `buildwarden`, the capabilities of today's row in
   `cmd/warden/linked.go` unchanged (`vm` true, `shell` false, `keep` `stopped`, `exited`
   false, `containerfile` `ignore`, `guest_os` `["linux"]`, `image_os` `["macos"]`,
   `default_image_os` `macos`), the `bug_url` the container driver reports, the settings
   `vz.Settings`, and the commands `run`, `reap`, `doctor`, `image-prepare`,
   `image-list` and `image-verify`. It lists no `setup`, `clean`, `attach` or `ext`, and no
   `relay_shapes`. Why: what a user saw before; vz has no host setup and no clean beyond dead
   builds today (`cmd/warden/clean.go`), and a sweep by name could remove another user's live
   build. `guest_os` stays `linux` although `run` reports `darwin` in `relay-started`:
   `warden` uses the value only as the default of `start.guest_os`, which vz does not read
   (a bundled name's `--guest-os` is checked by `warden`'s own rule), and correcting it changes
   an approved golden for no use case.
5. `run` writes the state file before it creates anything (DRV-61). It holds the run
   process's own process ID, the start time the system reports for that process, the path of
   its executable, and the temporary root the work directory is made in, resolved (the
   request's `tmpdir`, else the system's). Why: these are what `reap` needs and the build ID
   does not give; the system's temporary directory can differ between the build and a later
   `warden clean`, under sudo most of all.
6. `reap` works in this order, and exits 0 only when nothing of the build is left (DRV-24):
   1. the surviving `run` process: when a process with the recorded ID exists and its start
      time and its executable both equal the recorded ones, `reap` kills it. When any of the
      three differs, that process is not the build's and is left;
   2. the relay: every process whose executable is the build's own copy,
      `warden-relay-<build ID>` inside the build's work directory, is killed. It is found by
      that path, never by a stored process ID;
   3. the work directory `warden-vz-<build ID>-*` under the recorded root, with the disk
      clones, is removed.

   A kill is `SIGKILL`, and `reap` waits up to 10 seconds for each killed process to be gone.
   `removed` counts each process killed and each directory removed. A process list that cannot
   be read, a process that cannot be killed (another user's) or is not gone after the wait, or
   a directory that cannot be removed, is exit 1 with a `fixable` error naming it; `reap` never
   reports success for something it could not look at. A second `reap` removes 0, and so does
   a `reap` with no state file: nothing was created (decision 5). The process lookups (a
   process's start time and executable, the processes of an executable) are written for
   darwin. On Linux and Windows, where no vz build runs, a state file that names a process is
   the same exit 1. Why: Jeff's decision; the VM is an object inside the `run` process, so a
   `reap` that left that process would report success over a live VM.
7. Teardown is what `Run` does today: the VM is stopped, the relay interrupted and waited for,
   the work directory removed unless kept. The driver gains no deadline and no watchdog. When
   `warden` dies, the end of the driver's input starts the teardown (DRV-50, DRV-51; the kit
   does this). When the driver hangs while `warden` lives, `warden` kills its group after
   `teardown_timeout` and reaps; when `warden` is dead, the next `warden clean` does. Why:
   Jeff's reading of use case 2, "gone after a later `warden clean` at worst".
8. The relay comes from `relaysource.Bundled` with one built file, the `binary` role from
   `cmd/relay` for darwin/arm64, and no override. The order is: resolve, `Verify`, copy to
   `<work directory>/warden-relay-<build ID>`, ad-hoc sign the copy, start it. The driver
   declares no relay key, so `Verify` hashes nothing in this item; it is called so that the
   check is in place, before the copy, when M6 adds one. Why: K1's table for vz.
9. The layer stamp is left as it is. The driver binary has a version of its own, `dev` unless
   set at link time, which `describe` reports and which it gives to the kit's
   `driver.PreparedBy` through `driver.WardenVersion` at start. A source build stamps `warden
   dev`. No specification is edited. Why: Jeff's decision.
10. vz's code leaves `cmd/warden`: `cmd/warden` imports nothing under `driver/vz`, and a test
    holds that. `warden` sends each command to the binary with the caller K1 gave it
    (`doctorBinary`, `setupBinary`, `prepareBinary`, `runImageList`, `runImageVerify`,
    `cleanBinary`), and keeps what is its own: the config line, the upstream CA report, the
    final `ok`, `Base image ready:`, the image list's empty line and image verify's exit. Three
    of those callers gain what keeps vz's output as it was: `runImageVerify` reports qemu, vz,
    hyperv, firecracker in that one order, asking the binary or the linked cache for each name
    (merged code asks every binary first, which would put vz before qemu); `setupBinary` adds
    `; prepare a base image with 'warden image prepare'` to its line for a driver that lists no
    `setup` and lists `image-prepare`, and `prepareBinary` refuses an `--os` that is not in a
    bundled driver's `image_os` with `noImageFor`'s text. `linked.go` and the linked transport
    stay for qemu, hyperv and firecracker.
11. The shared VM settings stay `warden`'s. `run` reads `start.vm` (`cpus`, `memory_mb`,
    `build_link`, `dns`) in place of the build request's fields, and `warden` adds `dns` to
    the `vm` object of a `doctor` request, which the schema already allows, so that the
    driver's doctor reports the resolvers a build would use.
12. The two report helpers of doctor that vz and the three linked drivers both need (the build
    link with its host overlap and launcher stamps, and the relay's resolvers, in
    `cmd/warden/host.go`) move to the kit's root package `driver`, one copy, called by the vz
    driver and by `warden` for the linked three, whose output does not change. Why: two copies
    of the same lines would drift. The move is for vz's `doctor`, not for the kit boundary, so
    the brief's "no code moves for it" is read as not covering it; this adds no package to the
    kit, and decision 14's list is unchanged by it.
13. `make build` builds `dist/warden` with `CGO_ENABLED=0` on every host, as a release does,
    and runs no `codesign` on it. On darwin/arm64, and nowhere else, it builds
    `dist/warden-driver-vz` with cgo and `sign` signs that file with `entitlements.plist`.
    Elsewhere the driver is compiled only by tests and lint, with the stub bindings of
    `driver/vz/vz_stub.go`, and never put in `dist`. `.goreleaser.yaml` and `release-build` do
    not change: releasing the driver is out of scope. The `integration-test-vz` target, which
    signs a test that no longer exists, is removed with its line in `CONTRIBUTING.md`.
14. The kit boundary is written in `docs/book/src/contributing/structure.md`. A driver may
    import, of this module, exactly:
    - `driver`
    - `driver/buildlink`
    - `driver/drivercmd`
    - `driver/linuxguest`
    - `driver/relaysource`
    - `driver/relayvm`
    - `driver/resolvers`
    - `driver/winguest`
    - `ledger`
    - `relaycfg`

    and its own package. This is the union of what `driver/container`, `driver/qemu`,
    `driver/vz`, `driver/hyperv` and `driver/firecracker` import today. No code moves for it,
    and no check enforces it yet: the tier-1 check comes with the split into modules.
15. `docs/development/loop-profile.yaml` changes in two places: `native.check.macos-vz` reads
    the entitlement of `dist/warden-driver-vz`, and `native.unaffected.macos-vz` loses
    `driver/relaysource/`, which vz now imports. `triggers` and the hosts do not change.
16. `image list` and `image verify` with no `--driver` keep the one lookup rule, `PATH`
    included, as merged code does (`bundledBinaries`). Why: Jeff's decision.

## How it works

One repository, buildwarden/buildwarden, `feat/k2-vz-binary` to `program/componentization`.

Main. `cmd/warden-driver-vz` locks the main thread at start on darwin/arm64, gives the kit its
version, and calls `drivercmd.Main`. `run` (its probe included), `doctor` and `image-prepare`
check the platform with `checkPlatform`, which now reads the signature of the driver's own
executable. `describe`, `reap`, `image-list` and `image-verify` do not, as image list and image
verify do not today: a driver that lost its signature still lists, verifies and cleans up.

Describe and probe. `warden` runs `describe` before any command, then a probe of `run`, as for
any driver binary. The probe is today's `Preflight`: the platform, and for a base image that
needs no restore, the image, its link stamp, the host link and the relay's resolvers.

Run. `warden` starts `run` in its own process group and sends `start` (DRV-52). The driver
resolves its settings, checks as the probe does, saves the state file (decision 5), and only
then makes the work directory, clones the disks, creates the socket pair, resolves, verifies,
copies, signs and starts the relay, and sends `relay-started` with guest `darwin`. After
`claimed` it boots the build VM and sends `environment-started`. On `stop`, or the end of its
input, it stops the VM, stops the relay, removes the work directory unless `start.keep`, and
sends `stopped` with what it kept. `--verbose` reaches it as `start.verbose` and echoes the
relay's log to its standard error, which `warden` shows.

When `warden` dies. The driver's input ends, and it tears down and exits without anyone
waiting (decision 7). If it does not, nothing kills it until a `reap`.

Reap. `warden` runs `reap <build ID>` with the record's values after it killed the driver's
group, and `warden clean` runs it for each dead build of a driver binary, with the file the
record names (`recordDriver`). The driver loads the state file and works in decision 6's
order. A build that ended cleanly has no record (DRV-57), `--keep-vms` included, so no `reap`
is sent for it.

The commands that move. `doctor`: `warden` prints its config line and the upstream CA report,
then the driver prints the build link and its source, the host overlap and the launcher stamp
of the prepared image, then checks the platform, then prints the relay's resolvers and returns
`blocked`; `warden` prints `ok` when neither part blocks. A platform refusal is the command's
error, after those lines, as today: exit 1 with `warden`'s `ERROR:` and `To fix:`.
`image-prepare`: the driver checks the platform and root, then restores or refreshes as
`vz.ImageCache.Prepare` does, under sudo in the invoking user's cache and handed back to that
user, and returns the path; `warden` passes the source as typed. `image-list` prints today's
lines, the active image first, and returns their count. `image-verify` reads the layer cache as
today and returns `checked` and `drift`. What stays in `warden`: the lookup, the build
sequence, the record, lock and stage directory, `warden clean`'s walk over dead builds, the
shared VM settings, and the three linked drivers.

Build and signing. Decision 13. The identity is `CODESIGN_IDENTITY`, `-` unless set.

The profile. `wf` reads a repository's profile at its trunk, so decision 15's edits act only
once this item is merged. Until then the Mac's install check reads `dist/warden` of a trunk
build, which is still signed, and a fix confined to `driver/relaysource/` does not send
`macos-vz` again by itself. After the merge the Mac's product clone is rebuilt before its
check passes.

Documents changed with the code (UX-01): the guide's `drivers.md`, `cli.md` and
`configuration.md` where they name vz's requirements, `getting-started/installation.md`,
`CONTRIBUTING.md`, `contributing/structure.md` and the pseudocode of
`concepts/overview.md`.

## What a user sees

On an Apple Silicon Mac with a source build, a vz build prints and writes what it did before.
The differences, there and elsewhere, are these.

- `warden driver list` shows `vz` with the file `<directory>/warden-driver-vz` and `beside
  warden` (or `PATH`), not `(linked into warden)`; `--json` gives `found` `beside-warden`. A
  vz build's `driver.json` holds the driver's `version`, `path` and `sha256` and the same
  `found`.
- Where there is no `warden-driver-vz` (Linux, Windows, an Intel Mac, a released macOS
  archive), `--driver vz` on any command is the lookup's existing error, `driver "vz" not
  found (searched ...)` with its `To fix:` line, exit 1; `driver list` shows `vz`, `-`, `not
  found`; `image list` and `image verify` with no `--driver` pass vz over. The platform and
  no-cgo messages `warden` gave there are gone. Until the vz driver is released, a released
  macOS `warden` cannot run vz.
- A driver without the entitlement is refused with `vz driver requires warden-driver-vz to be
  signed with the com.apple.security.virtualization entitlement`, and the fix `sign it:
  codesign --sign - --entitlements entitlements.plist <the driver's path> (make build does
  this)`.
- A darwin/arm64 driver built without cgo is refused with `this warden-driver-vz was built
  without cgo, so it cannot run vz builds`, and the fix `build it from source on this Mac
  (xcode-select --install, then make build), or use --driver container or --driver qemu`.
- An error of the driver's is preceded on standard error by the kit's line `[warden] driver
  vz: <message>`, as the container driver's are; `warden`'s `ERROR:` and `To fix:` lines follow
  as before.
- `warden clean --driver vz` now removes what a killed vz build left (a surviving `run`
  process, the relay, the work directory with the disk clones) and counts it; before, it
  stayed. What a `--keep-vms` build kept stays until the user removes it, as today.
- `make build` on the Mac prints `Signed warden-driver-vz with virtualization entitlement
  (identity: <identity>)`, or the warning it prints today when `codesign` fails.
- `warden doctor --help` reads, for vz, `Apple Silicon macOS; warden-driver-vz built with cgo
  and signed with the virtualization entitlement`.
- The guide and installation pages say that vz is the program `warden-driver-vz`, built and
  signed by `make build` on an Apple Silicon Mac and found beside `warden`; that `container`
  and `vz` are binaries and `qemu`, `hyperv` and `firecracker` linked; and that a release has
  no vz driver, so `--driver vz` is not found there.

Unchanged: every flag and config key (`--update` is still vz's only flag), exit codes, the
lines of doctor, image prepare, image list and image verify and their order (image verify
still reports qemu, vz, hyperv, firecracker in that order), `warden setup --driver vz` (`needs
no host setup; prepare a base image with 'warden image prepare'`), `sudo warden image prepare
--driver vz` as the way to prepare, the ledger, and `warden inspect`'s `prepared by warden
<version>`.

## Defaults and fallbacks

Added:

- `reap` waits up to 10 seconds for a process it killed to be gone, then exits 1. `warden
  clean` sets no limit of its own on a `reap`.
- The driver's version is `dev` unless set at link time; `make build` sets none.

Kept, and relied on:

- `CODESIGN_IDENTITY` is `-`; a `codesign` that fails in `make build` is a warning, and the
  driver then refuses `run`, `doctor` and `image-prepare` with the entitlement error above.
- `checkPlatform` passes the entitlement check when the driver cannot find its own executable
  path, as `warden`'s does today.
- The ad-hoc signing of the relay's per-build copy ignores its own failure, as today.
- The relay binary is found beside the running binary, now the driver, else in the per-tree
  cache, else built with `go build` (`driver.GuestBinary`).
- A build VM has 4 CPUs and 8192 MB unless `start.vm` sets them.
- An empty `vm.build_link` is the default link and an empty `vm.dns` the Mac's resolvers, in
  `run` and in `doctor`. An empty `--image` is the cache's active image.
- Under sudo the image cache is the invoking user's, from `SUDO_USER`
  (`vz.DefaultCacheDir`), for image prepare, image list and image verify.
- `[build] teardown_timeout`, 60 s, is `warden`'s wait before it kills the driver's group. An
  IPSW URL given as `--image` is restored inside `run` only when the build runs as root;
  otherwise the build fails with the prepare fix. A stop is not noticed until the restore
  ends; the wait then ends it. The image directory a killed restore leaves in the cache is
  not the build's, and no `reap` removes it.
- A work directory that a `--keep-vms` build kept, one of a build the linked vz ran, and one
  with no record is never removed by `warden clean`, as today.

## Security

The virtualization entitlement moves from `warden` to `warden-driver-vz`, a file the lookup
finds: on `PATH` first, then beside `warden`, the same under sudo. A file earlier on `PATH`
runs in its place, as root under `sudo warden image prepare`; that is K1's posture (DRV-6 and
its security note), which this item neither narrows nor widens. `warden` itself holds no
entitlement any more. What the driver runs as root, and that the prepared image is handed back
to the invoking user, is unchanged.

`reap` now kills a process. The state file that names it is the user's own, in their cache
directory, and is not trusted beyond the three-way match: a process is killed only when its
ID, its start time and its executable all equal the recorded ones, so a reused ID is never
killed, and the relay only by the path of the build's own copy. Run as root, `warden clean`
acts on a state file a user wrote, as it already runs the driver file a user's record names;
the kill adds nothing a user who can write that record could not already have root do.

An orphaned relay, a host process with network access, lives until a `reap`. The build's
isolation (DRV-79) is not changed: the VM's only path is still the socket pair to its relay.
`prepared_by` stays free text that nothing checks.

## Tests

In `make test`, on every platform:

- Use case 1: a test that `cmd/warden`'s dependencies hold nothing under `driver/vz`. The
  no-cgo build itself is held by CI's `release-build` job, not by `make test`. The tests in
  `cmd/warden` that select vz keep what they expect and reach it through a `warden-driver-vz`
  built beside the test binary, as the container driver's is. One whose expectation would have
  to change is a question for Jeff, not the builder's edit.
- Use case 2: unit tests of `reap` over a state file: all three match (a child process the
  test started is killed); the ID alive with another start time, or another executable (left
  alone, the rest removed); no state file; a second `reap` removes 0. The cases that need a
  live process run on darwin (CI's macOS runner and the Mac); on Linux and Windows the test is
  that a state file naming a process is exit 1. A test that `run` saves the state before the
  work directory exists, and one that the kit calls a command's function on `Main`'s
  goroutine.
- Use case 3: `warden`'s tests of doctor, setup, image prepare (`--os`), image list and image
  verify against the test's driver, and the driver's own tests of the lines it prints, moved
  from `cmd/warden` to `driver/vz` (`TestFormatVZImages` of `image_vz_test.go`; its
  `TestImageUpdateIsVZs` tests `warden` and stays).
- Use case 4, and the static tier: a vz row in `conformance/driver/static_test.go`, beside the
  container driver's, runs the suite's static tier against the driver built for the host. Off
  darwin/arm64 that is the build with the stub bindings: `describe` is valid, `image-list`
  exits 0, each probe is exit 0 or a `fixable` error, nothing is created.
- `make lint`, and `GOOS=darwin`, `GOOS=linux` and `GOOS=windows make lint`.

On host `macos-vz`. The first validation is attended (`/native attended macbook`), by Jeff's
decision. Case 1 uses sudo, which the unattended session's settings deny, and its prepare asks
for his password, so a later round that runs case 1 needs him at the Mac too. Case 1 restores
one IPSW, about 25 GB. The cases, in order, at the pushed head after `make build`:

1. Unknown 1, the entitlement. `dist/warden` is built without cgo (`go version -m`) and carries
   no virtualization entitlement (`codesign -d --entitlements -`); `dist/warden-driver-vz`
   carries it. Then `dist/warden build --driver vz` runs a build to its end and `warden
   inspect` verifies its ledger; its output and the ledger's environment metadata are compared
   with a trunk build's on the same Mac, and differ only in `driver.json`'s fields. Then, with
   the image cache (`~/.cache/warden/images`) moved aside so that a restore is owed, `sudo
   dist/warden image prepare --driver vz` restores from an IPSW, which also exercises the
   main-thread lock: the evidence shows the line `Restoring macOS from IPSW`, and a build from
   that image passes with `prepared by warden dev`; the cache moved aside is then put back.
   If the VM does not start, or the restore fails for the entitlement, in either: contract v1
   changes in this item, and it goes to Jeff as a question.
2. Unknown 2, the VM does not outlive the driver. The suite checks only files, so each step
   records `ps -A -ww -o pid,ppid,lstart,args` before and after, and names the framework's VM
   process seen during a build. (a) `kill -9` of `warden` mid-build, plain and again with
   `--verbose`: the driver exits by itself, and no `warden-driver-vz run`, VM process,
   `warden-relay-<id>` or `warden-vz-<id>-*` is left. (b) `kill -9` of the driver alone:
   `warden` reports the defect and reaps; nothing is left. (c) The driver stopped with
   `kill -STOP`, so that it cannot tear down, then `kill -9` of `warden`, then of the driver:
   the VM process must be gone though nothing reaped; the relay may remain; `warden clean
   --driver vz` removes it and the directory, and a second clean removes 0. (d) The driver
   stopped with `kill -STOP`, then `kill -9` of `warden`: `warden clean` kills the `run`
   process on the three-way match, and the VM, relay and directory are gone. If a VM
   survives its killed driver in (b), (c) or (d), `reap` has no handle on it and DRV-24 cannot
   be met as designed: contract v1 changes in this item, and it goes to Jeff as a question.
3. The suite: `make driver-conformance DRIVER=dist/warden-driver-vz`, both tiers, with the
   flags the run used recorded. Its keep case, which keeps the state file itself, is the proof
   that `reap` removes a kept build.
4. The commands: `doctor`, `image list`, `image verify` and `driver list`, each compared with
   the trunk's output on the same Mac; only `driver list` differs.
