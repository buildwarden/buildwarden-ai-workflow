# extract-firecracker: the firecracker driver becomes `warden-driver-firecracker` in its own repository, design

Today the firecracker driver is code in `buildwarden/buildwarden`: `driver/firecracker`, its
row in `cmd/warden/linked.go`, its doctor, setup, image and clean calls in `cmd/warden`, and
its boot-asset tooling in `tools/firecracker-vm`. This item makes it the binary
`warden-driver-firecracker`, built in `buildwarden/buildwarden-driver-firecracker` against
the kit at a commit, behind contract v1 as it stands, so that an unmodified `warden` at that
commit runs it as it runs the container and vz drivers. What was read: both repositories at
`origin/program/componentization` (buildwarden at 848a2027, the driver repository at
474efd9), `specs/driver-contract/v1.md`, `k2-vz-binary`'s design, and the program doc on
`main` of the loop's repository.

## Decisions

1. The brief's approach, unchanged: "Convert and move in one step, onto the driver
   repository's program/componentization. It becomes cmd/warden-driver-firecracker, as vz
   did in k2-vz-binary: setup, doctor, image and clean move behind the driver's commands,
   and tools/firecracker-vm moves; the linked row in warden stays, frozen. The driver's
   tests, its image tooling and its user docs move with it; the book keeps a pointer.
   go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version,
   moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at
   the kit pin), the real make targets behind the profile driver-loop-profiles added, and
   AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy
   left there frozen (changes go to the driver's repository)."
2. "Moves" is a copy: nothing is removed from `buildwarden/buildwarden`. `driver/firecracker`
   and `tools/firecracker-vm` stay there, frozen, for the linked row (removing them is
   K3b's). Why: the brief keeps the linked row and puts the copy's removal out of scope.
3. The driver repository's module is `github.com/buildwarden/buildwarden-driver-firecracker`.
   Its `go.mod` requires `github.com/buildwarden/buildwarden` at the pseudo-version of
   buildwarden's `program/componentization` head when the build starts, and names
   `cmd/warden`, `cmd/relay`, `cmd/warden-io` and
   `conformance/driver/cmd/driver-conformance` of that module as tools, so that every
   program a validation needs is built from the pin and never from a checkout. Why: Jeff's
   decision that `warden`, the suite and the Go relay are built at the kit pin; the repository
   is public, so the Go proxy and checksum database serve the pin.
4. Layout: `cmd/warden-driver-firecracker/main.go`; the driver's package at
   `internal/firecracker`, a copy of buildwarden's `driver/firecracker` at the pin with its
   tests and `testdata`; `tools/firecracker-vm/`, a copy of buildwarden's whole directory.
   The copy differs from buildwarden's only by: the import paths; the package comment; the
   fix texts that name a path or command (decision 10); and the code decisions 5 to 8 add. Why: the profile's code paths are `cmd/`, `internal/` and `tools/`, and a copy that
   differs only so lets the review diff it against the pin once.
5. `describe` reports name `firecracker`, vendor `buildwarden`, version `Version` (`dev`
   unless set at link time), `bug_url`
   `https://github.com/buildwarden/buildwarden-driver-firecracker/issues/new`, the linked
   row's capabilities unchanged (`vm` true, `shell` false, `keep` `running`, `exited` true,
   `containerfile` `translate`, `guest_os` `["linux"]`, `image_os` `["linux"]`,
   `default_image_os` `linux`), the settings `firecracker.Settings` (setup's `--slots`), and
   the commands `run`, `reap`, `doctor`, `setup`, `image-prepare`, `image-list`,
   `image-verify` and `clean`. No `attach`, `ext` or `relay_shapes`. `main` sets
   `driver.WardenVersion` to `Version` before `drivercmd.Main`, as vz's does, so a prepared
   image's layer is stamped `prepared by warden <driver version>`. Why: what the linked
   row reports today; defects now belong to the driver's repository.
6. Each command does what `cmd/warden` does for the linked driver today, with the same lines
   in the same order:
   - `run` and its probe: `Run` and `Preflight` of the copy, the request built from `start`
     and `start.vm` (`cpus`, `memory_mb`, `build_link`, `dns`), `start.verbose` for
     `Verbose`, as vz's `requestOf` does.
   - `doctor`: the build link, its source and the launcher stamp (`driver.ReportBuildLink`
     with `LauncherStamps()`), then `doctor` of the copy with the link and `vm.dns`; it
     returns `blocked`.
   - `setup`: `RunSetup` with `--slots`.
   - `image-prepare`: `PrepareImage(source)`; an `os` other than `linux` is refused with a
     `fixable` error.
   - `image-list`: one `firecracker linux <path>` line per image of `ListImages()`.
   - `image-verify`: `LayerCache().Report(stdout, "firecracker")`.
   - `clean`: `Clean` of the copy over the request's `tmpdir`, leaving every build in
     `keep_ids` as well as those whose own build lock is held. `cache: true` removes nothing
     more: `warden clean --cache` removes the whole cache directory, the driver's included,
     as today. Its lines are today's (decision 15).
7. `run` saves the state file (`drivercmd.SaveState`) before it creates anything, and again
   once it holds a slot, before it starts a VMM (DRV-61). It holds the run process's own
   ID, the start time the system reports for it and its executable's path; the temporary
   root, resolved (the request's `tmpdir`, else the system's); and the slot, once held.
8. `reap` works in this order and exits 0 only when nothing of the build is left (DRV-24):
   1. the run process, killed when a process of the recorded ID exists and its start time
      and executable both equal the recorded ones; otherwise it is not the build's and is
      left;
   2. the recorded slot: when its lock is free, each live VMM its pid file records (the
      copy's three-way match: ID, start time, executable) is killed, kept ones included, and
      the pid file removed; when another process holds the lock, the slot is another
      build's and nothing of this build is on it;
   3. the work directories: `<cache>/firecracker/work/<build ID>` and
      `warden-firecracker-<build ID>-*` under the recorded root, removed when the build's
      own lock is free.

   A kill is `SIGKILL`, with a wait of up to 10 seconds for the process to be gone.
   `removed` counts each process killed and each directory removed. A process list that
   cannot be read, a process that cannot be killed or is not gone after the wait, a build
   lock still held after step 1, or a directory that cannot be removed, is exit 1 with a
   `fixable` error naming it. With no state file `reap` removes 0. Off Linux a state file
   that names a process is the same exit 1. Its lines are clean's for the same resource.
   Why: the contract requires `reap`; this is vz's order, which Jeff chose, over the copy's
   own records and its existing three-way match.
9. Teardown is what the copy's `Run` does today. When `warden` dies, the end of the driver's
   input starts it (the kit, DRV-50, DRV-51); a VMM dies with the thread that started it
   (its `Pdeathsig`) unless kept. The driver gains no watchdog.
10. The fix texts that name buildwarden's tree name the driver repository's instead: the
    boot assets' fix reads `build them in buildwarden-driver-firecracker with make assets,
    and put them beside warden-driver-firecracker`, and the launcher stamp's rebuild reads
    `make assets` (in buildwarden-driver-firecracker). Every other message is unchanged.
11. The relay's base initramfs is built from buildwarden's `tools/relay-vm` at the pin, as the
    module holds it, with `ARCH=x86_64 NO_MODULES=1`, in a scratch copy, never in the module
    cache. The driver repository keeps no copy of the relay VM's scripts. Why: the relay VM
    is the relay's, built from buildwarden at the pin by Jeff's decision; M6 replaces it.
12. The Makefile's targets (the profile's `lint` and `test` become the real ones):
    - `build`: into `dist/`, `warden-driver-firecracker` for the host, and from the pin
      `warden` (`CGO_ENABLED=0`, for the host), `warden-relay-linux-amd64` and
      `warden-io-linux-amd64`. `dist/warden` then finds the driver beside it, and the
      driver its guest binaries beside itself.
    - `assets`: `tools/firecracker-vm/build-kernel.sh`, the relay base initramfs (decision
      11) and `tools/firecracker-vm/build-initramfs.sh`, then copies them into `dist/` as
      `firecracker-vmlinux`, `firecracker-relay-initramfs.cpio.gz` and
      `firecracker-build-initramfs.cpio.gz`, with the launcher's stamp as
      `firecracker-build-initramfs.cpio.gz.link-channel`. The scripts' caches are kept.
    - `test`: `go test ./...`. `lint`: `gofmt`, `go vet ./...` and `golangci-lint run`,
      honouring `GOOS`, with a `.golangci.yml` whose rules the moved code passed in
      buildwarden.
    - `driver-conformance`: the pinned suite against `DRIVER` (default
      `dist/warden-driver-firecracker`) with `DRIVER_CONFORMANCE_FLAGS`, as buildwarden's
      target is.
    - `clean`: removes `dist/`.
13. CI (`.github/workflows/ci.yml`), hardened as hyperv's (read-only token, no secret,
    checkouts without persisted credentials, actions pinned by commit, a timeout per job,
    one run per pull request), with `ci-ok` still the one required check: `lint` on Linux
    and with `GOOS=darwin` and `GOOS=windows`; `test`; `build`; and `conformance`, which
    runs `make build` and the suite's static tier against the driver. The lifecycle tier runs
    in native validation. `flow18.yml` is unchanged. Why: TEST-05 runs the static tier
    against every driver binary built, and the lifecycle tier on a host that runs it.
14. Documents. The driver repository's `docs/` takes the book's "Firecracker Driver"
    section and the installation page's Firecracker part, edited for where things now are
    (`make build`, `make assets`, the files beside `warden-driver-firecracker`). Its
    `README.md` says what the repository holds and how to build it. Its `AGENTS.md` keeps
    the pointers it has and gains how `linux-kvm` validates (Tests). Its `loop-profile.yaml`
    gains `native.check.linux-kvm: [[firecracker, --version]]`; nothing else in it changes.
15. Clean's and reap's lines are today's, by Jeff's answer to q1: `Killed <n> VMM(s) on
    firecracker slot <s>`, `Removed firecracker work dir: <dir>` and `Removed partial
    firecracker image: <file>`, on standard error, not DRV-27's `Removing ...` wording.
    Why: the brief changes no behaviour, and the suite does not check the wording.
16. The buildwarden entry marks the copy frozen and changes no code: the package comments of
    `driver/firecracker` and `tools/firecracker-vm`, and the comment on firecracker's row in
    `cmd/warden/linked.go`, say that the copy is frozen, gets no changes, security fixes
    included, until K3b removes it, and that the driver is
    `buildwarden/buildwarden-driver-firecracker`. `AGENTS.md` says the same in one line. In
    the book, the "Firecracker Driver" section of `guide/drivers.md` and the Firecracker part
    of `getting-started/installation.md` each become a short pointer to the driver
    repository's docs, and "Where a driver comes from" says that `firecracker` is linked and
    that a `warden-driver-firecracker` from its repository, put beside `warden`, runs in its
    place. `CONTRIBUTING.md` and `contributing/structure.md` say where firecracker's code now
    changes. No other page, test, golden or workflow changes.

## How it works

Two repositories, each on `feat/extract-firecracker` to `program/componentization`.

The driver repository. `main` sets the version and calls `drivercmd.Main(firecracker.Command())`.
`warden` runs `describe`, then a probe of `run`, then `run` in its own process group
(DRV-52). The driver saves its state, holds a build lock and a slot, saves its state again,
boots the relay VM from the kernel and the relay initramfs with the relay appended, claims
it, boots the build VM, and tears both down on `stop` or the end of its input. Its boot
assets and guest binaries are found as the kit finds them, beside the driver's own
executable first (Defaults). `doctor`, `setup`, `image-prepare`, `image-list`,
`image-verify` and `clean` reach the driver through `warden`'s existing callers for a driver
binary (`doctorBinary`, `setupBinary`, `prepareBinary`, `runImageList`, `runImageVerify`,
`cleanBinary`); `warden` keeps its config line, the upstream CA report, the final `ok`,
`Base image ready:` and the counts. `warden clean` reaps each dead build of the driver
(decision 8), then runs its `clean`. Under `sudo`, `warden setup` finds the driver beside
itself, and the driver gives the slots to `SUDO_USER`, as the linked code does.

buildwarden. Decision 16 only. The linked row keeps working for a `warden` that finds no
`warden-driver-firecracker` on `PATH` or beside itself.

Merge order: the driver repository's pull request first, then buildwarden's, whose pointers
name the driver repository's docs.

## What a user sees

With `dist/warden` and `dist/warden-driver-firecracker` of the driver repository's `make
build`, and its `make assets` beside them, a firecracker build prints and writes what it did
with the linked driver. The differences:

- `warden driver list` shows `firecracker` with `<dir>/warden-driver-firecracker` and
  `beside warden` (or `PATH`), and the linked copy under it as shadowed; `--json` gives
  `found` `beside-warden`. A build's `driver.json` holds the driver's `version`, `path` and
  `sha256` and the same `found`.
- `warden doctor --driver firecracker` ends with `ok` when nothing blocks; the linked driver
  printed no final line.
- An error of the driver's is preceded on standard error by the kit's line `[warden] driver
  firecracker: <message>`; `warden`'s `ERROR:` and `To fix:` lines follow as before.
- Missing boot assets: the error is unchanged, `firecracker boot assets (vmlinux, relay and
  direct-boot initramfs) not found`, and its fix is decision 10's. A stale or missing
  launcher stamp names `make assets` as its rebuild.
- A defect of the driver reports the driver repository's issue URL.
- `warden clean --driver firecracker` now also reaps each dead build's leftovers through the
  driver, counted in its total, with clean's lines (decision 15).
- `warden image list` prints the same lines, firecracker's first: `warden` lists each
  driver binary's images before the linked drivers', so firecracker's line moves ahead of
  qemu's while a linked driver has a cached image, until every driver is a binary (Jeff's
  answer to q2; `warden` is not changed).
- A prepared image's layer says `prepared by warden dev` for a source build, as today.
- The driver repository's make targets: `build`, `assets`, `test`, `lint`,
  `driver-conformance`, `clean`.
- The book's Firecracker section and installation part point to the driver repository's
  docs.

Unchanged: every flag and config key (`--slots` is still firecracker's only flag), exit
codes, the lines of setup, doctor (but its final `ok`), image prepare, image list (but their
order) and image verify, the build's output and ledger, and every command with a `warden` that finds no
driver binary.

## Defaults and fallbacks

Added:

- The driver's version is `dev` unless set at link time; `make build` sets none.
- `reap` waits up to 10 seconds for a killed process to be gone, then exits 1.
- The kit pin is the pseudo-version in `go.mod`; every program `make build` and
  `make driver-conformance` build comes from it.

Kept, and relied on:

- Boot assets: beside the driver's executable, all three, else all three from a buildwarden
  source tree above it (`relayvm.Find`). A driver outside such a tree has only the first.
- Guest binaries (`warden-relay-linux-amd64`, `warden-io-linux-amd64`): beside the driver's
  executable, else a cached or fresh build from a buildwarden source tree above it
  (`driver.GuestBinary`). The same holds.
- `--slots` 16 by default, at most 256; the default image `ubuntu:24.04`; images in
  `~/.cache/warden/firecracker/images` and work in `~/.cache/warden/firecracker/work`;
  Firecracker v1.17.0 or later; a VM's CPUs and memory as the copy defaults them when
  `start.vm` sets none; an empty `vm.build_link` is the default link and an empty `vm.dns`
  the host's resolvers.
- `[build] teardown_timeout` is `warden`'s wait before it kills the driver's group and
  reaps.
- A `warden` that finds no driver binary runs the linked, frozen copy.

## Security

The driver now runs as its own process, found by K1's lookup (DRV-6): `PATH` first, then
beside `warden`, the same under `sudo`, where `warden setup` runs it as root. A file earlier
on `PATH` runs in its place; that is K1's posture, which this item neither narrows nor
widens. The slots' owner is still `SUDO_USER`, checked to be in the `kvm` group.

The relay VM's kernel and initramfs and the relay itself, the build's trust boundary, are
found beside the driver binary or in a buildwarden tree above it, by the kit's rule: who
places those files is trusted as who places the driver is. They are built from the pinned
module and the driver's own scripts, which pin and hash their downloads as today; the relay
initramfs takes Alpine 3.21's packages as today.

`reap` kills processes named by a state file the user's own `warden` keeps. A process is
killed only on the three-way match of ID, start time and executable, and a VMM only on a
slot whose lock is free, so a reused ID or another live build is never touched. Run as root,
`warden clean` acts on a record a user wrote, as it already runs the driver file a record
names.

The build's isolation is unchanged: the build VM's only NIC is on its slot's bridge, whose
only other port is the relay. The frozen copy gets no fixes, security fixes included, until
K3b removes it (Jeff's decision). The new CI is hardened as hyperv's (decision 13).

## Tests

In `make test`, in the driver repository:

- Use case 1: the moved tests pass with only their import paths changed. `describe`
  matches decision 5. `main`'s package imports nothing of buildwarden beyond the kit's
  boundary (`contributing/structure.md`).
- The commands: tests of `doctor`, `setup`, `image-list` and `image-verify` over the copy's
  fake host give the lines the linked path gives today (`testdata/setup-2-slots.txt` and the
  like); `image-prepare` refuses an `os` other than `linux`; `clean` leaves a build in
  `keep_ids`.
- `reap`, over a state file: all three match (a child the test started is killed); the ID
  alive with another start time or executable (left, the rest removed); a slot whose lock
  another process holds (left); no state file (0); a second `reap` (0). Live processes are
  Linux-only; elsewhere a state file naming a process is exit 1. A test that `run` saves its
  state before the work directory exists and again before a VMM starts.
- `make lint`, and with `GOOS=darwin` and `GOOS=windows`.
- In CI, the suite's static tier against `dist/warden-driver-firecracker`.

In buildwarden: `make test` and `make lint` pass; no test changes.

On host `linux-kvm`, from the driver repository at the pushed head (its `AGENTS.md` states
these as how `linux-kvm` validates), after `make build` and `make assets`, with `dist/warden`:

1. Setup and doctor: `sudo dist/warden setup --driver firecracker --slots 2`, then `dist/warden
   doctor --driver firecracker` as root and as the user; `dist/warden driver list` shows the
   driver beside warden. A session that cannot run `sudo` gives the step back with the
   reason.
2. Builds: a direct-boot build and `warden inspect`; an Ubuntu 24.04 build with a `COPY` and
   an HTTPS fetch and `warden inspect --verify-disks`; `warden image prepare --driver
   firecracker`, then `image list` and `image verify`.
3. Ends: a build ended by `SIGINT` (exit 130), by `SIGTERM` (exit 1) and by its VMMs killed
   (exit 1); `kill -9` of `warden` mid-build, after which the driver tears down by itself;
   `kill -9` of the driver alone, after which `warden` reaps; the driver stopped with `kill
   -STOP` and `warden` killed, after which `warden clean --driver firecracker` kills the run
   process and the VMMs and removes the work directories, and a second clean removes 0;
   `--keep-vms`, then `warden clean`. After each, `pgrep -x firecracker` finds nothing of
   the build and the work root is empty.
4. The suite: `make driver-conformance` with both tiers, the flags used recorded.
5. Comparison: setup, doctor, image list, image verify and a direct-boot build's output,
   against a `warden` at the same pin with no driver binary (the linked copy) on the same
   host: they differ only as "What a user sees" lists.
