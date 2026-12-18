# extract-qemu: the qemu driver becomes `warden-driver-qemu` in its own repository, design

Today the qemu driver is code in `buildwarden/buildwarden`: `driver/qemu`, its row in
`cmd/warden/linked.go`, its doctor, image and clean calls in `cmd/warden` (`host.go`,
`image.go`, `image_verify.go`, `clean.go`), its direct-boot tooling in `tools/build-vm`,
and its Windows image notes in `tools/win-image-prep`. This item makes it the binary
`warden-driver-qemu`, built in `buildwarden/buildwarden-driver-qemu` against the kit at a
commit, behind contract v1 as it stands, so that an unmodified `warden` at that commit
runs it as it runs the container, vz and firecracker drivers. What was read: both
repositories at `origin/program/componentization` (buildwarden at af0dc4b5, the driver
repository at 028169e, the scaffold with its loop profile), `specs/driver-contract/v1.md`,
the designs of `k2-vz-binary`, `extract-firecracker` and `extract-container` and the
firecracker extraction's branch.

## Decisions

1. The brief's approach, unchanged: "Convert and move in one step, onto the driver
   repository's program/componentization. It becomes cmd/warden-driver-qemu, as vz did in
   k2-vz-binary: its doctor, image and clean code move behind the driver's commands; the
   linked row in warden stays, frozen. Windows guests keep their present validation gap
   (qemu-windows-guests). The driver's tests, its image tooling and its user docs move
   with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden
   at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test,
   lint, and the driver conformance suite at the kit pin), the real make targets behind
   the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In
   buildwarden a second work entry marks the copy left there frozen (changes go to the
   driver's repository)."
2. "Moves" is a copy: nothing is removed from `buildwarden/buildwarden`. `driver/qemu`,
   `tools/build-vm` and `tools/win-image-prep` stay there, frozen, for the linked row.
   Why: the brief keeps the linked row and puts the copy's removal out of scope.
3. The module is `github.com/buildwarden/buildwarden-driver-qemu`. Its `go.mod` requires
   `github.com/buildwarden/buildwarden` at the version `go get` records for the head of
   buildwarden's `program/componentization` when the build starts, and every copied file
   is that commit's. It names `cmd/warden`, `cmd/relay`, `cmd/warden-io` and
   `conformance/driver/cmd/driver-conformance` of that module as tools, so that every
   program a validation needs is built from the pin and never from a checkout. Why: Jeff's
   decision that `warden`, the suite and the Go relay are built at the kit pin; one pin,
   moved by one ordinary item.
4. Layout: `cmd/warden-driver-qemu/main.go`; the driver's package at `internal/qemu`, a
   copy of buildwarden's `driver/qemu` at the pin (its Go files, `autounattend.xml.tmpl`
   and its tests; not `TODO.md`, whose open items are the relay's);
   `tools/build-vm/`, a copy of buildwarden's directory; `tools/win-image-prep/README.md`,
   which the copy's `autounattend.go` names. The copy differs from buildwarden's only by:
   the import paths; a package comment; the fix texts of decision 10; the build-vm script
   changes of decision 11; the test tree of decision 14; and the code decisions 5 to 9 add.
   Why: the profile's code paths are `cmd/`, `internal/` and `tools/`, and a copy that
   differs only so lets the review diff it against the pin once.
5. `describe` reports name `qemu`, vendor `buildwarden`, version `Version` (`dev` unless
   set at link time), `bug_url` `https://github.com/buildwarden/buildwarden-driver-qemu/issues/new`,
   the linked row's capabilities unchanged (`vm` true, `shell` false, `keep` `stopped`,
   `exited` false, `containerfile` `translate`, `guest_os` `["linux", "windows"]`,
   `image_os` `["linux", "windows"]`, `default_image_os` `linux`), the settings
   `qemu.Settings` unchanged, and the commands `run`, `reap`, `doctor`, `image-prepare`,
   `image-list` and `image-verify`. No `setup`, `clean`, `attach`, `ext` or
   `relay_shapes`. `main` sets `driver.WardenVersion` to `Version` before `drivercmd.Main`,
   as vz's does. Why: what the linked row reports; qemu has no host setup and no clean
   beyond dead builds today (`clean.go`), which `reap` now covers, as vz's design chose;
   the bug address is the driver repository's, as Jeff answered for container.
6. Each command does what `cmd/warden` and the linked row do for qemu today, with the same
   lines in the same order:
   - `run` and its probe: `Run` and `Preflight` of the copy, over a request built from
     `start`: `image`, `base_image`, `guest_os`, `build_script`, `tmpdir`, `keep`, and
     `start.vm` (`cpus`, `memory_mb`, `build_link`, `dns`) as vz's `requestOf` does, with
     the settings `image-refresh-after` and `image-min-grace` put in the request as
     `settingsToRequest` does; `start.verbose` is `Verbose`.
   - `doctor`: the build link, its source and the launcher stamp
     (`driver.ReportBuildLink` with `LauncherStamps()`), then the copy's `Preflight()`,
     whose refusal is the command's error, then `driver.ReportResolvers` with `vm.dns`;
     it returns `blocked`.
   - `image-prepare`: `linux` is `linuxguest.PrepareImage(source)`; `windows` is
     `prepareQemuWindows` moved from `cmd/warden/image.go`, with `--force`, `--edition`,
     `--virtio`, `--arch` and `--keep-vms` from the settings, its lines and its empty
     path when a prepare is already running; any other `os` is a `fixable` error.
   - `image-list`: one `qemu    <os> <path>` line (`%-8s` for the os) per
     `<cache>/images/*.qcow2`, `windows` for a name that starts `windows-`, else `linux`,
     as `listLinkedImages` prints them; it returns their count.
   - `image-verify`: `LayerCache().Report(stdout, "qemu")`.
7. `run` saves the state file (`drivercmd.SaveState`) before it creates anything (DRV-61):
   the run process's own ID, the start time the system reports for it and its
   executable's path; and the temporary root, resolved (the request's `tmpdir`, else the
   system's).
8. `reap` works in this order and exits 0 only when nothing of the build is left (DRV-24):
   1. the run process, killed when a process of the recorded ID exists and its start time
      and executable both equal the recorded ones; otherwise it is not the build's and is
      left;
   2. the build's QEMU processes: every process whose executable's file name starts with
      `qemu-system-` and whose command line holds a path that starts with
      `<recorded root>/warden-qemu-<build ID>-` (the work directory, where the relay and
      build VMs' `vlan.sock` and the per-build relay initrd are), found that way and never
      by a stored ID;
   3. the work directories `warden-qemu-<build ID>-*` under the recorded root.

   A kill is `SIGKILL`, with a wait of up to 10 seconds for the process to be gone.
   `removed` counts each process killed and each directory removed. Its lines, on
   standard error, are vz's: `Removing the build's driver, process <pid> (<executable>)`,
   `Removing the build's QEMU, process <pid> (<executable>)` and `Removing <dir>`. A
   process list or command line that cannot be read, a process that cannot be killed or is
   not gone after the wait, or a directory that cannot be removed is exit 1 with a
   `fixable` error naming it. With no state file `reap` removes 0. The lookups are written
   for darwin and linux; elsewhere a state file that names a process is the same exit 1.
   Why: QEMU runs in its own process group (`procGroupAttr`), so it outlives a killed
   driver and the kill of the driver's group; its work directory's path is in both VMs'
   command lines from their start, so no window is left between a start and a record.
9. A due Windows layer refresh starts the driver's own command, not `warden`'s (DRV-35).
   When `ensureFreshWindowsLayer` finds a refresh due and the prepare lock free, `run`
   writes `<cache>/images/prepare-windows-<arch>.request.json`: `{"contract":1,
   "os":"windows","source":"","config_file":"<start.config_file, when sent>",
   "args":["--arch=<arch>"],"verbose":false}`, and starts the file `os.Executable` names,
   with no search, with the one argument `image-prepare`, that file as its standard input,
   `WARDEN_DRIVER_RESULT` set to `<cache>/images/prepare-windows-<arch>.result.json`,
   `WARDEN_DRIVER_REQUEST` removed from its environment, its output in today's log
   `<cache>/images/prepare-windows-<arch>.log`, detached as `driver.StartDetached` detaches
   (its own session, released). Today's progress lines stay. A start that fails is
   reported as today and the build goes on. The child is not the build's: `reap` does not
   look for it. Why: the kit's `StartDetached` runs the current executable with `warden`'s
   command line, which a driver binary does not take; this is the shape Jeff chose for
   hyperv's refresh.
10. The fix texts that name buildwarden's tree name the driver repository's instead:
    missing relay assets, `build them in buildwarden-driver-qemu with make assets, and put
    them beside warden-driver-qemu`; missing direct-boot assets, the same, then `, or pass
    --image <qcow2> (warden image prepare --driver qemu)`; the launcher stamp's rebuild,
    `make assets in buildwarden-driver-qemu`. Every other message is unchanged.
11. `tools/build-vm/build-initramfs.sh` differs from buildwarden's in two places: it
    cross-compiles `github.com/buildwarden/buildwarden/cmd/warden-io` (the pin's) from the
    repository's root, and it reads the relay's kernel package from `RELAY_CACHE`, by
    default `.tmp/relay-vm/.cache` under the repository's root, where `make assets` builds
    the relay (decision 12); its error for a missing package names `make assets`. The
    relay VM's kernel and base initramfs are built from buildwarden's `tools/relay-vm` at
    the pin, as the module holds it, in that scratch copy, never in the module cache, with
    the script's default (aarch64, with modules). The driver repository keeps no copy of
    the relay VM's scripts. Why: the relay VM is the relay's, built from buildwarden at the
    pin by Jeff's decision.
12. The Makefile's targets (the profile's `lint` and `test` become the real ones; `EXE` is
    `go env GOEXE`, and the guest architecture is the host's, `go env GOARCH`):
    - `build`: into `dist/`, without cgo, `warden-driver-qemu$(EXE)`, and from the pin
      `warden$(EXE)`, `warden-relay-linux-<arch>`, `warden-io-linux-<arch>` and
      `warden-io-windows-<arch>.exe`. `dist/warden` then finds the driver beside it, and
      the driver its guest binaries beside itself.
    - `assets`: the relay (decision 11), then `tools/build-vm/build-initramfs.sh`, then
      copies into `dist/` as `relay-vm-vmlinuz`, `relay-vm-initramfs.cpio.gz`,
      `build-vm-vmlinuz` (the same kernel), `build-vm-initramfs.cpio.gz` and its stamp
      `build-vm-initramfs.cpio.gz.link-channel`. The scripts' caches are kept.
    - `test`: `go test ./...`. `lint`: `gofmt -l` (fails on any file listed), `go vet
      ./...` and `golangci-lint run`, honouring `GOOS`, with buildwarden's
      `.golangci.yml`.
    - `driver-conformance`: the pinned suite against `DRIVER` (default
      `dist/warden-driver-qemu$(EXE)`) with `DRIVER_CONFORMANCE_FLAGS`.
    - `clean`: removes `dist/`; the relay's scratch copy and every script's cache stay.
13. CI (`.github/workflows/ci.yml`), hardened as firecracker's (read-only token, no secret,
    checkouts without persisted credentials, actions pinned by commit, a timeout per job,
    one run per pull request), all on `ubuntu-24.04`, with `ci-ok` still the one required
    check: `lint` for Linux and with `GOOS=darwin` and `GOOS=windows`; `test`; `build`,
    then `describe`; and `conformance`, `make build` and the suite's static tier. No macOS
    job: hosted macOS runners are at times never assigned (`ci-macos-runner-unassigned`),
    which would turn `ci-ok` red with no code at fault; the darwin tests run on
    `macos-qemu` (Tests). `flow18.yml` is unchanged.
14. The copy's `TestMain` names, as the source tree the kit builds guest binaries from,
    buildwarden's module at the pin, so that the one test that stages a guest seed
    (`TestWindowsSeedDirRunScript`) stages the pin's `cmd/warden-io`. How it names it is
    the builder's. The single-script checks of buildwarden's
    `driver/buildlink/scripts_test.go` on `tools/build-vm` (the stamp it writes is the
    kit's `buildlink.StampKey` and `Channel`; the init's link lines and bans; the lease
    script writes only `/tmp/warden-lease`; the busybox pin is checked with both
    `sha256sum` and `shasum`; `af_packet` is shipped and loaded) become a test in
    `tools/build-vm`. The checks that compare it with `tools/firecracker-vm` stay in
    buildwarden, on the frozen copies.
15. Documents. The driver repository's `docs/driver.md` takes the book's "QEMU Driver"
    section, edited for where things now are (`make build`, `make assets`, the files
    beside `warden-driver-qemu`), and gains "How it works": the pseudocode of `run`, `reap`
    and the refresh below. Its `docs/installation.md` takes the installation page's "QEMU
    driver" and "First-time QEMU Setup". Its `README.md` says what the repository holds
    and how to build it. Its `AGENTS.md` keeps the pointers it has and gains how
    `macos-qemu` validates (Tests). `loop-profile.yaml` is unchanged: its paths, hosts and
    check fit.
16. The buildwarden entry marks the copy frozen and changes no code: a package comment on
    `driver/qemu` and the comment on qemu's row in `cmd/warden/linked.go` say that the copy
    is frozen, gets no changes, security fixes included, until K3b removes it, and that the
    driver is `buildwarden/buildwarden-driver-qemu`; `AGENTS.md`, `CONTRIBUTING.md` and
    `contributing/structure.md` (its `driver/qemu/`, `tools/build-vm/` and
    `tools/win-image-prep/` entries) say the same. Nothing under `tools/build-vm` changes:
    it is on tier 1's bootstrap surface. In the book, the "QEMU Driver" section of
    `guide/drivers.md` keeps its heading and its subsection headings, each a short pointer
    to the driver repository's docs on `main`; the installation page's two QEMU parts do
    the same; and "Where a driver comes from" says that `qemu` is linked and that a
    `warden-driver-qemu` from its repository, put beside `warden`, runs in its place. No
    other page, test, golden or workflow changes.

## How it works

Two repositories, each on `feat/extract-qemu` to `program/componentization`.

The driver repository. `main` sets the version and calls `drivercmd.Main(qemu.Command())`.
`warden` runs `describe`, then a probe of `run`, then `run` in its own process group
(DRV-52). `doctor`, `image-prepare`, `image-list` and `image-verify` reach the driver
through `warden`'s existing callers for a driver binary; `warden` keeps its config line,
the upstream CA report, the final `ok`, `Base image ready:` and the counts, and `warden
setup --driver qemu` prints its line for a driver that lists no `setup`. `warden clean
--driver qemu` reaps each dead build of the driver.

```
run (warden-driver-qemu, one process per build):
    request := start, start.vm and the two ages (decision 6)
    Preflight: qemu-system-<host arch> and qemu-img on PATH, a build link no host
        interface holds, the relay's resolvers
    save state {run: pid, start time, executable; tmp_root}
    work dir := <tmp_root>/warden-qemu-<build id>-XXXX
    resolve the build VM: direct boot (assets beside the driver), a cloud image or
        --image with an overlay and a CIDATA seed, or a Windows layer (a due refresh
        starts the detached image-prepare below)
    relay initrd := relay base initramfs + the relay beside the driver, in the work dir
    start the relay QEMU (own process group), claim it at its loopback-forwarded port
    start the build QEMU on <work dir>/vlan.sock; started; wait for stop or end of input
    stop both QEMUs (SIGTERM, then kill after 5 s); remove the work dir unless kept

reap <build id> (state file):
    no state -> removed 0
    run process alive with the recorded start time and executable -> SIGKILL, wait
    each qemu-system-* process whose command line names <tmp_root>/warden-qemu-<id>-
        -> SIGKILL, wait
    each <tmp_root>/warden-qemu-<id>-* -> remove

refresh, from run, when the prepared Windows layer is due and its lock is free:
    write <cache>/images/prepare-windows-<arch>.request.json
    start <own executable> image-prepare, detached, request on stdin,
        result to prepare-windows-<arch>.result.json, output to prepare-windows-<arch>.log
    report it on progress; the build continues on the current layer
```

When `warden` dies, the end of the driver's input starts the teardown (the kit, DRV-50,
DRV-51), which stops both QEMUs. When the driver dies or hangs, the QEMUs live on in
their own process groups until `warden` reaps, or the next `warden clean` does.

buildwarden. Decision 16 only. The linked row keeps working for a `warden` that finds no
`warden-driver-qemu` on `PATH` or beside itself.

Merge order: the driver repository's pull request first, then buildwarden's (its work
entry is `after` the driver's), whose pointers name the driver repository's docs.

## What a user sees

With `dist/warden` and `dist/warden-driver-qemu` of the driver repository's `make build`,
and its `make assets` beside them, a qemu build prints and writes what it did with the
linked driver. The differences:

- `warden driver list` shows `qemu` with `<dir>/warden-driver-qemu` and `beside warden`
  (or `PATH`), and the linked copy under it as shadowed; `--json` gives `found`
  `beside-warden`. A build's `driver.json` holds the driver's `version`, `path` and
  `sha256` and the same `found`.
- An error of the driver's is preceded on standard error by the kit's line `[warden]
  driver qemu: <message>`; `warden`'s `ERROR:` and `To fix:` lines follow as before.
- Missing relay or direct-boot assets: the errors are unchanged, `qemu relay VM assets
  (kernel + initramfs) not found` and `qemu build VM boot assets (kernel + initramfs) not
  found`, and their fixes are decision 10's. A stale or missing direct-boot stamp names
  `make assets in buildwarden-driver-qemu` as its rebuild, in `doctor` and in a build.
- A defect of the driver reports the driver repository's issue URL.
- `warden` killed mid-build: the end of its input makes the driver stop both QEMUs and
  remove the work directory; with the linked driver nothing was left to do it.
- `warden clean --driver qemu` now also reaps each dead build through the driver, with
  decision 8's lines, counted in its total; before, a dead build's QEMUs and work
  directory stayed.
- A due background refresh of the Windows layer runs `warden-driver-qemu image-prepare`;
  its progress line and log path are today's; the log no longer ends with `Base image
  ready:`, whose path is in the result file.
- With `warden-driver-vz` and `warden-driver-qemu` both binaries, `warden image list`
  prints qemu's lines before vz's (warden's order of driver binaries); with qemu linked
  it printed them after.
- On Windows, where the qemu driver is not a supported host, a killed qemu build cannot be
  reaped: `warden clean` exits 1 for it with decision 8's error.
- A prepared Windows layer says `prepared by warden dev` for a source build, as today.
- The driver repository's make targets: `build`, `assets`, `test`, `lint`,
  `driver-conformance`, `clean`. `tools/build-vm/build-initramfs.sh` reads `RELAY_CACHE`.
- The book's QEMU section and installation parts point to the driver repository's docs.

Unchanged: every flag and config key, the environment variables `WARDEN_QEMU_BUILD_VNC`
and `WARDEN_QEMU_BUILD_MONITOR`, exit codes, the lines of setup, doctor, image prepare,
image list and image verify, the build's output and ledger, and every command with a
`warden` that finds no driver binary. One documented difference (Jeff's answer to q1):
a relative socket path in either debug variable reaches QEMU, which now runs in the
work directory, made absolute against the driver's working directory, so it must fit a
unix socket path (104 bytes on macOS, 108 on Linux) and hold no comma; `docs/driver.md`
states both, and QEMU's own error reports a path that does not fit.

## Defaults and fallbacks

Added:

- The driver's version is `dev` unless set at link time; `make build` sets none.
- `reap` waits up to 10 seconds for a killed process to be gone, then exits 1.
- The refresh's request and result files, `<cache>/images/prepare-windows-<arch>.request.json`
  and `.result.json`, beside today's log.
- `RELAY_CACHE` defaults to `.tmp/relay-vm/.cache` under the driver repository's root.
- The kit pin is the version in `go.mod`; every program `make build`, `make assets` and
  `make driver-conformance` build comes from it.

Kept, and relied on:

- Boot assets: beside the driver's executable, else in a buildwarden source tree above it
  (`relayvm.Find`); guest binaries the same (`driver.GuestBinary`). A driver outside such
  a tree has only the first (`kit-lookups-outside-warden-tree`).
- `qemu-system-<host arch>` and `qemu-img` on `PATH`; the accelerator `hvf`, `kvm` (else
  `tcg` with its warning) or `whpx`; the EFI code paths the copy tries; the guest
  architecture is the host's.
- The relay VM's 2 CPUs and 512 MB; a build VM's 4 CPUs and 4096 MB unless `start.vm`
  sets them; a QEMU's stop, `SIGTERM` and a kill after 5 seconds.
- No `--image` and no `FROM` that resolves: direct boot. `FROM` names resolve to cloud
  images in `~/.cache/warden/images`; Windows bases and layers stay where the copy puts
  them; `--arch` is the host's.
- `image_refresh_after` 7 days and `image_min_grace` 24 hours (the kit's); an empty
  `vm.build_link` is the default link and an empty `vm.dns` the host's resolvers.
- `[build] teardown_timeout` is `warden`'s wait before it kills the driver's group and
  reaps.
- A `warden` that finds no driver binary runs the linked, frozen copy.

## Security

The driver now runs as its own process, found by K1's lookup (DRV-6): `PATH` first, then
beside `warden`. A file earlier on `PATH` runs in its place; that is K1's posture, which
this item neither narrows nor widens. The detached refresh runs exactly the file
`os.Executable` names, with no search, on a request the driver writes into the user's own
cache.

The relay VM's kernel and initramfs and the relay itself, the build's trust boundary, are
found beside the driver binary or in a buildwarden tree above it, by the kit's rule: who
places those files is trusted as who places the driver is. They are built from the pinned
module and buildwarden's relay scripts at the pin, which pin and hash their downloads as
today; the build VM's initramfs from the driver's copy of `tools/build-vm`, whose busybox
is pinned and hashed as today.

`reap` kills processes named by a state file the user's own `warden` keeps. The run
process is killed only on the three-way match of ID, start time and executable; a QEMU
only when its executable is `qemu-system-*` and its command line names the build's own
work directory under the recorded root, so a reused ID or another build is never touched.
Run as root, `warden clean` acts on a record a user wrote, as it already runs the driver
file a record names.

The build's isolation is unchanged: the build VM's only network is the stream socket to
the relay VM. The named `vlan.sock` in the work directory, which another process of the
same user can reach first, is `build-link-qemu`'s to replace. The frozen copy gets no
fixes, security fixes included, until K3b removes it (Jeff's decision). The new CI is
hardened as firecracker's (decision 13). BOOT-07's tier-1 check does not follow
`tools/build-vm` into the driver repository (`driver-repos-bootstrap-check`); there the
security trigger covers it.

## Tests

In `make test`, in the driver repository:

- Use case 1: the moved tests pass, changed only in their import paths and decision 14's
  tree. `describe` matches decision 5. `main`'s package imports nothing of buildwarden
  beyond the kit's boundary (`contributing/structure.md`).
- The request: a `start` with each field of decision 6, and the two ages in its settings,
  gives the request the linked row gave.
- The commands: `image-list` over a cache with a `windows-arm64.qcow2` and an
  `alpine.qcow2` prints today's two lines and counts 2; `image-prepare` refuses an `os`
  other than `linux` and `windows`; `doctor` with no `qemu-system-*` on `PATH` prints the
  build link lines and fails with today's error.
- `reap`, over a state file: all three match (a child the test started is killed); the ID
  alive with another start time or executable (left, the rest removed); a child named
  `qemu-system-test` whose arguments name the build's work directory (killed) and one
  naming another build's (left); no state file (0); a second `reap` (0). Live processes
  run on darwin and Linux; elsewhere a state file naming a process is exit 1. A test that
  `run` saves its state before the work directory exists.
- The refresh, with the start replaced: the request written decodes as the kit's `Request`
  with `os` `windows`, `args` `["--arch=<arch>"]` and the run's `config_file`; the child is
  the driver's own executable with `image-prepare`, `WARDEN_DRIVER_RESULT` set and
  `WARDEN_DRIVER_REQUEST` unset; a failed start is reported and the build goes on.
- `tools/build-vm`'s checks (decision 14).
- `make lint`, and with `GOOS=darwin` and `GOOS=windows`.
- In CI, the suite's static tier against `dist/warden-driver-qemu`.

In buildwarden: `make test` and `make lint` pass; no test changes; each pointer links to a
file and heading that exist on the driver repository's branch.

On host `macos-qemu`, from the driver repository at the pushed head (its `AGENTS.md`
states these as how `macos-qemu` validates), with no other `warden-driver-qemu` on `PATH`,
after `make test`, `make build` and `make assets`, with `dist/warden`. Linux guests only:
Windows guests keep their gap (`qemu-windows-guests`).

1. Host: `dist/warden doctor --driver qemu` ends with `ok`; `dist/warden driver list`
   shows the driver beside warden; `dist/warden setup --driver qemu` prints its one line.
2. Builds: a direct-boot build and `warden inspect`; a Containerfile `FROM alpine:3.21`
   with a `COPY` and an HTTPS fetch, then `warden inspect --verify-disks`; `warden image
   prepare --driver qemu ubuntu:24.04`, then a build with `--image` on it, `image list`
   and `image verify`. `driver.json` names the moved driver (use case 2).
3. Ends: a build ended by `SIGINT` (exit 130) and by `SIGTERM` (exit 1); `kill -9` of
   `warden` mid-build, after which the driver stops both QEMUs by itself; `kill -9` of the
   driver alone, after which `warden` reaps both QEMUs; the driver stopped with `kill
   -STOP` and `warden` killed, after which `warden clean --driver qemu` kills the run
   process and both QEMUs and removes the work directory, and a second clean removes 0;
   `--keep-vms`, then `warden clean`, which leaves the kept directory. After each, `ps
   -A -ww -o pid,args` shows no `qemu-system-*` naming the build's work directory, and
   the temporary root holds no `warden-qemu-<id>-*` but a kept one.
4. The suite: `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux ..."`, both
   tiers, the flags used recorded.
5. Comparison: doctor, setup, image list, image verify and a direct-boot build's output,
   against a `warden` at the same pin with no driver binary (the linked copy) on the same
   Mac: they differ only as "What a user sees" lists.

The Linux-host qemu cases (`qemu-any`) wait for Jeff's cloud Linux machine, which this
item does not name; CI's Linux jobs are the Linux run meanwhile.
