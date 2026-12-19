# k3-hyperv-binary design

The Hyper-V driver, today linked into `warden` in buildwarden/buildwarden, becomes
`warden-driver-hyperv.exe`, a standalone binary built from
buildwarden/buildwarden-driver-hyperv (trunk `program/componentization`), validated on host
`windows-hyperv`. It speaks driver contract v1 through the kit, takes every build's network
from `BuildWardenHyperVService` over protocol 3, carries the guest executor inside itself,
and finds its relay boot disk beside itself. Nothing in buildwarden/buildwarden changes in
this item: the linked copy stays frozen there until a later removal item.

Each decision is marked: **[Jeff]** is recorded as his in the item's decided record
(the conversion sitting of 2026-12-14 and 2026-12-16, his answers of 2026-12-16 to this
design's sixteen questions, the brief sitting of 2026-12-11, the suite sitting, the
service sitting). Text in quotation marks under a [Jeff] mark is the
decided record's wording of what he chose; it is his own words only where the record
quotes him;
**[mine]** is decided without Jeff, with its reason. "(Q<n>)" names one of the sixteen
questions this design put to him. He answered all sixteen on 2026-12-16; each answer is
written into its decision, and "What goes to Jeff" lists them. Eleven of them he took
together, as shown to him, with the words "The others are all reasonable". No question
is open.

What is read and what is inferred. `CORE/` is buildwarden/buildwarden at the pinned tag
`v0.7.0-dev.6` (848a2027), the pin this design was read at; the pin is now
`v0.7.0-dev.7` (df101cf9, decision 6). `DRV/` is buildwarden/buildwarden-driver-hyperv at its trunk head
(8c08437). `LOOP/` is buildwarden/buildwarden-ai-workflow. `EVID` is the hyperv-service
item's native evidence, `LOOP/.dev/queue/evidence/hyperv-service/windows-hyperv-445920ae564a.md`.
Every `path:line` was read in those copies. A module probe was cross-compiled on Linux with
a local `replace` to `CORE/` (decision 8 names what it showed). Nothing was run on Windows:
every statement about Hyper-V, PowerShell, the service control manager, WSL, Git Bash, the
hosted runner or any duration is inferred, and carries an unknown (`U<k>`, at the end of
Tests) that a native case or CI settles.

## Decisions

1. **[Jeff]** The approach. The conversion happens in buildwarden/buildwarden-driver-hyperv,
   "converting and moving in one step". "Drivers are standalone binaries, not importable Go
   modules, so each is built only for the operating systems it can run on." The linked
   driver "stays frozen in core until the standalone binary passes native validation";
   its removal is a separate, later item. Core does not change in this item.
2. **[Jeff]** "Changes to driver behaviour should happen only in the driver repositories,
   and buildwarden/buildwarden records at most the migration instructions." This design
   ends with those instructions as a hand-over list; nothing is written into core now.
3. **[Jeff]** Wave 4's gate "Pilot driver released" (`LOOP/docs/program/componentization.md:397`)
   stays open after this item. It is met later, with the install design. This item makes
   no release, adds no publishing workflow and no driver tag line (small choice 16, 17).
4. **[mine]** The code is moved from `CORE/driver/hyperv` and the Hyper-V parts of
   `CORE/cmd/warden` by copying at the pin and then changing it here. No check ties the
   copy back to core. Reason: decision 2; the driver repository is the one home of the
   driver's behaviour from this item on.
5. **[mine]** The item `hyperv-service-install-idempotent` is in flight in the same
   repository. Nothing here depends on whether a repeated `install` of the same file exits
   0: no text of this driver tells a user to install over a registered service, and the
   native procedure uses `uninstall` then `install` where it replaces one (decision 118).

### Module, pin and build

6. **[Jeff]** "Require core at one pinned version": the driver repository requires
   `github.com/buildwarden/buildwarden` at one pinned version and imports the kit; no new
   code in core. "A new core pre-release tag, pin only tags": the pin is `v0.7.0-dev.7`. It was `v0.7.0-dev.6` until his answer to
   q2 (2026-12-18): "The tag v0.7.0-dev.7 is pushed"; the pin stays a tag and was moved by
   `make pin-core`.
7. **[Jeff]** "One module makes sense": the driver and the service share one Go module, and
   the driver imports `internal/service/client` and `internal/service/protocol`. Nothing
   is importable from outside the module: "drivers are standalone binaries, not
   importable Go modules" (2026-12-11).
8. **[Jeff]** "Add four tool lines" (Q4): `go.mod` carries four `tool` lines so that
   `warden.exe`, the relay program, the executor and the suite build from the one pin with
   checksums in `go.sum`. **[mine]** The mechanics. `go.mod` gains the `require` line and
   one `tool` block naming four packages of core: `cmd/warden-io`, `cmd/warden`, `cmd/relay`
   and `conformance/driver/cmd/driver-conformance`. Every program is built by package path
   with `go build -o`; `go tool` and `go run` are not used. Reason, from the probe: with a
   plain requirement `go mod tidy` keeps `go.sum` lines only for what this module's own
   packages import, so `cmd/warden` fails for want of `fatih/color`, `spf13/cobra` and
   `spf13/pflag`, and `cmd/relay` for `gvisor.dev/gvisor`; the other two build only by what
   tidy happens to keep. With the four lines, all four built with `GOFLAGS=-mod=readonly
   -trimpath`, `go mod tidy -diff` was clean and `go mod verify` passed. The cost he
   accepted with it, against the trunk's files (`DRV/go.mod` has no indirect requirement,
   `DRV/go.sum` has 4 lines): indirect requirements go from 0 to 19 and `go.sum` from 4 to
   about 57 lines, in files reviewed under the security paths. A plain requirement alone
   would give 7 and about 24; the four tool lines add 12 and 33. The counts are the probe's,
   taken with a local `replace`, which leaves out the two `go.sum` lines of
   buildwarden/buildwarden itself; they are added in the figures here, and the builder's `go
   mod tidy` gives the real ones. At this pin `golang.org/x/sys` stays v0.47.0 and
   `go-winio` v0.6.2, the service's versions (`DRV/go.mod:5-8`). Not run: resolving the tag
   through the module proxy. The builder's `go get` and the first CI run are the proof; if
   the tag does not resolve the item stops with that as a question and does not fall back to
   a pseudo-version.
9. **[mine]** The kit packages imported, and no others: `driver`, `driver/buildlink`,
   `driver/drivercmd`, `driver/resolvers`, `driver/winguest`, `ledger`, `relaycfg`,
   `driver/relaysource`. The first seven are what `CORE/driver/hyperv` imports today
   outside its tests; `relaysource` is for decision 73. The driver imports nothing under
   core's `cmd/`, `conformance/` or another `driver/<name>`. The kit's Go API is
   unversioned (`CORE/driver/drivercmd/drivercmd.go:17-18`), so the pin is what fixes it.
10. **[mine]** `make pin-core CORE_TAG=v<major>.<minor>.<patch>[-<pre>]` is the only way the
    pin moves. It refuses an empty value, a value not of that form and a pseudo-version
    (ending in a 14-digit time and a 12-digit hash), prints the usage and exits 2 with
    nothing changed; otherwise it runs `go get github.com/buildwarden/buildwarden@$(CORE_TAG)`
    and `go mod tidy`. No default, no `latest`. One move changes the kit, the executor,
    the suite, `warden.exe` and the relay program together. Reason: one pin, one way to
    move it; `go.mod` and `go.sum` are security paths (`DRV/loop-profile.yaml:24-25`), so
    each move is Jeff's review.
11. **[mine]** The Makefile exports `GOWORK=off`, and `make lint` refuses a `go.mod` with a
    `replace` or `exclude` directive or a pinned version that is not a tag. Reason: "built
    from the pin" must be true on a machine that also holds a core clone.
    How this stands under GLOBAL-12 (`CORE/docs/development/global.md:259-285`): the pin
    is a source requirement on the kit, his choice (decision 6), with the Go toolchain's
    `go.sum` check that his Q4 answer names. It is not a run-time dependency and not a
    trust anchor: the built driver fetches and checks no release, digest or key of
    BuildWarden's. `module-check.sh` is a lint of this repository's own tracked `go.mod`
    and runs only in `make lint` and CI. `make build` does not run it, and the built
    driver refuses nothing about which core it was built from. An operator who builds
    against their own core does so with their own `go.mod`, a `replace` included, or by
    passing `GOWORK` on make's command line, and the result is used as any other
    (decisions 15, 93).
12. **[mine]** Layout. Every package is under `internal/` or `cmd/`.
    - `cmd/warden-driver-hyperv/main.go`: package `main`, no build tag; it sets
      `driver.WardenVersion = hyperv.Version` and calls `drivercmd.Main(hyperv.Command())`,
      as `CORE/cmd/warden-driver-vz/main.go:14-18`. What that line carries, judged
      under GLOBAL-12: the kit's `driver.PreparedBy()` is `"warden " + WardenVersion`
      (`CORE/driver/envdesc.go:18-21`), and a prepared layer's source in the signed
      vm-disk-chain payload requires `prepared_by`
      (`CORE/specs/environment-vm-disk-chain/v1.md:55`; `CORE/driver/hyperv/prepare.go:279`).
      So a layer this driver prepares is recorded as `warden <the driver's version>`.
      The string is what the pinned kit and specification require of a prepared layer
      and what the vz binary does; this item carries it unchanged and adds nothing, and
      no reader needs it. Whether a driver's version belongs in signed content is core's
      specification to say, not this item's: it is a point for Jeff's final review and
      note 19 of the removal hand-over.
    - `internal/hyperv/`: the moved package, named `hyperv` as in core (not
      `internal/driver`, which would shadow the kit's package in every file).
      **[Jeff]** "code keeps non-Windows stubs so lint and tests run on Linux; only a
      Windows binary is built and released" (small choice 3).
    - `internal/hyperv/executor/`: the embedded executor (decision 13).
    - `tools/relay-disk/`: the relay disk recipe (decision 83). `tools/conformance/` and
      `tools/native/`: the scripts a round runs (decisions 113, 119).
    - `internal/service/...`, `cmd/warden-hyperv-service/`, `specs/`: unchanged.
13. **[Jeff]** "I like option 2": the Windows guest executor is built from the pinned core
    version and embedded in the driver binary with `go:embed`, with a build-tag stub for
    builds that lack it. **[mine]** The mechanism, three files in
    `internal/hyperv/executor`:
    - `embedded.go`, `//go:build executor`: `//go:embed warden-io-windows-amd64.exe` on a
      byte slice;
    - `stub.go`, `//go:build !executor`: the same variable, empty;
    - `executor.go`, untagged: `Bytes() ([]byte, error)` returns the bytes or a fixable
      error; `Version() string` is the module version read from the embedded bytes' build
      information (`debug/buildinfo`), for doctor.
    The embedded file keeps core's name for it (`CORE/driver/hostutil.go:28-29`), is
    written by `make executor` (windows/amd64; `CGO_ENABLED=0` and `-ldflags "-s -w"` as
    core builds its executors, `CORE/.goreleaser.yaml:9-11`, `CORE/driver/hostutil.go:68-69`;
    `-trimpath` is this design's addition, and core releases no windows/amd64 executor
    there) and is never tracked (`DRV/.gitignore:4`
    already ignores `*.exe`). The seed stager takes the bytes as an argument and writes
    `seed/warden-io.exe`; it no longer calls `driver.GuestBinary`
    (`CORE/driver/hyperv/winseed.go:58-63`), whose later steps need core's source tree
    (`CORE/driver/hostutil.go:55-75`). No file is looked for beside the binary and nothing
    is built at run time. Probe: with the tag and no file, compilation stops (`pattern
    warden-io-windows-amd64.exe: no matching files found`); it never embeds nothing.
14. **[mine]** A binary built without the tag runs `describe`, `doctor`, `setup`, `reap`,
    `clean` and the image commands. `run` and its probe refuse before anything is created:
    message `this warden-driver-hyperv.exe was built without the guest executor`; fix
    `build it with 'make build' in this driver's source, which embeds warden-io`. The
    fix names no repository or version as the expected source (GLOBAL-12). doctor's executor row fails with the same text.
    Reason: `go vet`, lint and tests must run with no executor file present; a build that
    cannot run a guest says so. Only the build seed carries the executor (the one
    `GuestBinary` call is `winseed.go:58`); image preparation does not (inferred from
    that grep). The driver takes the executor as a value, a function that returns the
    bytes, which `Command()` sets to `executor.Bytes`; tests of `run` pass fixed bytes
    through it, and one test keeps the real stub to prove the refusal.
15. **[mine]** A hand build with a stale file in place (`go build -tags executor`) is not
    refused at run time. `make build` always rebuilds the file from the pin first, doctor
    prints the embedded executor's module version, and CI prints it. Reason: one build
    path is supported; a second check would be a second statement of the pin.
16. **[Jeff]** "version as vz: set at link time from git describe; vendor buildwarden; bug
    address the driver repository's issues" (small choice 2). **[mine]** The mechanics:
    `VERSION ?= $(shell git describe --always --dirty --match 'v[0-9]*')`, linked with
    `-X github.com/buildwarden/buildwarden-driver-hyperv/internal/hyperv.Version=$(VERSION)`.
    `--match` keeps the service's `service/v*` tags out of the driver's version; until a
    driver tag line exists the value is the abbreviated commit, with `-dirty` when the
    tree is. The recipe passes `-X` only when `VERSION` is not empty. So a build without
    `make`, and one with `make` where git gives nothing (a source archive), both report
    `dev`, the variable's default in the source, as vz
    (`CORE/driver/vz/command.go:17-20`); an empty version is never linked, and a test
    holds that describe's version is not empty. The bug address is
    `https://github.com/buildwarden/buildwarden-driver-hyperv/issues/new`. The service's
    build is not changed and still sets no version (`DRV/Makefile:8-9`).
17. **[mine]** Makefile targets. Each cross-built target fixes its own `GOOS`, `GOARCH`
    and `CGO_ENABLED` with target-specific exports, as `DRV/Makefile:10-14`; `test` and
    `lint` still honour the caller's `GOOS`.

    | Target | Writes | From |
    |---|---|---|
    | `executor` | `internal/hyperv/executor/warden-io-windows-amd64.exe` | the pin, `cmd/warden-io` |
    | `driver` (needs `executor`) | `dist/warden-driver-hyperv.exe`, `-tags executor -trimpath`, version linked | `./cmd/warden-driver-hyperv` |
    | `service` | `dist/warden-hyperv-service.exe`, today's recipe unchanged | `./cmd/warden-hyperv-service` |
    | `build` | `driver` and `service` | |
    | `warden` | `dist/warden.exe`, windows/amd64, `-trimpath -ldflags "-X main.version=<pinned version>"` (`CORE/cmd/warden/main.go:19`) | the pin, `cmd/warden` |
    | `relay` | `tools/relay-disk/.cache/warden-relay`, linux/amd64, `-trimpath -ldflags "-s -w"` | the pin, `cmd/relay` |
    | `relay-disk`, `relay-disk-check` | `dist/hyperv-relay-boot.*` (decision 88) | `tools/relay-disk/make-disk.sh` |
    | `conformance` | `dist/driver-conformance.exe` | the pin |
    | `conformance-static`, `conformance-smoke`, `conformance-qualification` | run it (decision 112) | |
    | `pin-core` | `go.mod`, `go.sum` | decision 10 |
    | `test`, `test-live`, `lint` | | as today; `lint` adds decision 18; `test-live` is decision 114 |

    **[Jeff]** `make warden` is "Build from the pin": the round's `warden.exe` is built in
    the driver repository from core's `cmd/warden` at the pinned version. The pinned
    version is read with `go list -m -f '{{.Version}}'`. `warden` looks for a driver on
    PATH first and then beside itself, and the first one found runs
    (`CORE/cmd/warden/driverlookup.go:245-279`). `dist/` holds the pair a round uses, and
    a `warden-driver-hyperv.exe` on PATH would run in its place, so a round and the CI
    `build` job first check with `dist\warden.exe driver list` that the file found is
    the one in `dist` (Tests, preparation). The `driver` is linked without `-s -w`, as the service is; only the embedded
    executor is stripped.
18. **[mine]** The import boundary, as two scripts under `.github/scripts/` (already a
    security path):
    - `module-check.sh`, run by `make lint`: `go mod tidy -diff` is empty; decision 11's
      refusals; `GOOS=windows go list -deps -test ./internal/service/...
      ./cmd/warden-hyperv-service` names exactly three modules (this one, `golang.org/x/sys`,
      `github.com/Microsoft/go-winio`), and any other module, the kit included, fails it
      by name. Verified today: the list is those three, with and without `-test`.
    - `service-deps.sh <exe>`: the `dep` lines of `go version -m` are exactly those two
      modules. The service's `release-archive.sh` calls it after its build
      (`DRV/.github/scripts/release-archive.sh:17-19`), so the check runs on the binary
      that would ship.
    Reason: the service is the part meant to change rarely; its independence from the kit
    is held on source and on the built binary, with no linter configuration. A pin move
    can still raise the version of `x/sys` or `go-winio` the service links, since the
    module graph is shared; the `go.mod` diff shows it under Jeff's review.

### The command layer

19. **[mine]** One `Command()` over the kit, as vz's (`CORE/driver/vz/command.go:32-48`).
    `Describe.Commands` stays nil, so the kit lists the commands whose function is set
    (`CORE/driver/drivercmd/drivercmd.go:116-119`): `run`, `reap`, `doctor`, `setup`,
    `image-prepare`, `image-list`, `image-verify`, `clean`. `Attach` and `Ext` are nil.
    **[Jeff]** The driver lists `clean` (2026-12-11). **[Jeff]** "no ext command; the
    service is managed only by warden-hyperv-service.exe" (small choice 8).
20. **[mine]** describe's content, beyond decision 16:
    - `name` `hyperv` (it must equal the looked-up name, DRV-38,
      `CORE/specs/driver-contract/v1.md:418-423`); `contract` `[1]`.
    - capabilities: `vm` true, `shell` false, `keep` `running`, `exited` true (today's
      row, `CORE/cmd/warden/linked.go:117-119`), `image_os` `["windows"]`,
      `default_image_os` `windows`. **[Jeff]** `guest_os` is `[windows]` (2026-12-11;
      small choice 4). **[Jeff]** no relay key listed (choice 28), so no `relay_shapes`.
      No `reserved_ranges`: the NAT's prefix is read from the host, not fixed.
    - **[Jeff]** `containerfile` is `ignore` (Q3; "The others are all reasonable").
      **[mine]** The reading behind it: today's row says `translate`
      (`linked.go:118`), which served the Linux guest. warden resolves no Containerfile
      for a Windows guest (`CORE/cmd/warden/config.go:566-569`), so nothing changes
      through warden, and `ignore` is the true value for another orchestrator
      (`v1.md:395`).
    - no `help` map: no reader of it was found in `CORE/cmd/warden` (a grep; inferred).
21. **[mine]** The settings. The declaration moves from `CORE/driver/hyperv/settings.go:14-62`
    with these changes:

    | Setting | Flag | Key | Old name | Commands | Change |
    |---|---|---|---|---|---|
    | image-refresh-after | - | `driver.image_refresh_after` | `vm.image_refresh_after` | run | none |
    | image-min-grace | - | `driver.image_min_grace` | `vm.image_min_grace` | run | none |
    | network | `--network` | `driver.hyperv.network` | `vm.network` | run, doctor, setup | no default (decision 34) |
    | windows-image | - | `driver.hyperv.windows_image` | `vm.windows_image` | run, image-prepare | none |
    | windows-image-update | - | `driver.hyperv.windows_image_update` | `vm.windows_image_update` | run, image-prepare | none |
    | cache-dir | none | `driver.hyperv.cache_dir` | none | run, doctor, image-prepare, image-list, image-verify, clean | new (decision 95) |
    | nat-prefix, host-ip | yes | - | - | setup | none |
    | slots | - | - | - | - | not moved (decisions 36, 49) |
    | sha256, force, name, keep-vms | yes | - | - | image-prepare | none |

    Read from the frozen warden's code: a key under `driver.hyperv.` passes unless its
    name is a common key's, and an old name must be one of the five in warden's table
    (`CORE/cmd/warden/drivercall.go:298-335`), so `cache_dir` with no old name is
    accepted and no new old name can be added. Every flag is outside warden's reserved
    names (`drivercall.go:277-284`); `keep-vms` is reserved on `run` only. The two image
    keys stay listed for `run` so a bad value is refused at a build's probe; `run` no
    longer reads them (decision 30).
22. **[Jeff]** "the driver reads no environment variable; the cache directory becomes a
    key of the driver's own; the three developer overrides are dropped" (small choice 7),
    and the driver's own environment-variable lookup of the relay disk goes (choice 28).
    **[mine]** Each of the five, and what replaces it:

    | Variable (read at, under `CORE/driver/hyperv`) | Becomes |
    |---|---|
    | `WARDEN_HYPERV_CACHE_DIR` (`buildassets.go:24`) | `[driver.hyperv] cache_dir` |
    | `WARDEN_RELAY_BOOT_VHDX` (`buildassets.go:49`) | dropped: the disk is beside the binary; no key |
    | `WARDEN_HYPERV_BUILD_IMAGE` (`buildassets.go:117`) | dropped: `--image` is the one way |
    | `WARDEN_HYPERV_BUILD_GEN` (`buildassets.go:134`) | dropped: the generation comes from the image (decision 29) |
    | `WARDEN_HYPERV_BUILD_COM_PIPE` (`buildhost.go:281`) | dropped: the pipe is `\\.\pipe\<build VM name>` |

    The kit still reads the contract's own two variables for the request and result
    files; those are not settings. Every text that names a dropped variable names the key
    or the recipe. A source test holds the rule (Tests).
23. **[mine]** What leaves `cmd/warden`, per command. Core does not change; this is the
    code the driver writes behind the kit's slots. What stays warden's when a binary
    answers: doctor's config line, upstream CA report and final `ok`
    (`CORE/cmd/warden/host.go:69-97`, `:358-379`), `Base image ready:`
    (`CORE/cmd/warden/image.go:409-413`), image list's empty line (`image.go:370-372`),
    clean's dead-build reaping, count and cache line (`CORE/cmd/warden/clean.go:148-196`).

    | Command | In `cmd/warden` today | In the driver |
    |---|---|---|
    | run, probe | the row and closures (`linked.go:117-129`), `settingsToRequest` (`linked.go:198-208`) | `requestOf` as vz's (`CORE/driver/vz/command.go:73-82`) |
    | doctor | build link and stamps, `Detect`, `Doctor`, `os.Exit` (`host.go:102-120`, `:277-287`) | `driver.ReportBuildLink` with the request's `vm`, then decision 26's rows; returns `blocked` |
    | setup | build link, the flags, the defaulted network, `RunSetup` (`host.go:199-212`) | decisions 49 to 51 |
    | image-prepare | name default, `auto`/`reuse`, `hypervImageSource`, the tolerant fetch, the "already running" line (`image.go:278-337`) | all of it behind `Prepare`; first `req.OS == "windows"`, else a fixable refusal as `vz/command.go:151-154` |
    | image-list | the lines from `hyperv.Status()` (`image.go:476-487`) | decision 103 |
    | image-verify | `hyperv.LayerCache()` (`CORE/cmd/warden/image_verify.go:39-55`) | `LayerCache().Report(stdout, "hyperv")`, as `vz/command.go:204-207` |
    | clean | `hyperv.Clean` (`clean.go:63-78`), the whole-cache removal (`clean.go:98-128`) | decisions 66 and 106 |
    | reap | none (`clean.go:83-94`) | new: decisions 53 to 65 |
    | `warden hyperv service` | `host.go:216-268` | nothing (decision 19) |

24. **[Jeff]** "Design for limits now": the probe reads the host in one PowerShell start.
    **[mine]** Today's `Preflight` makes up to five serial starts
    (`CORE/driver/hyperv/capability_windows.go:57`, `:64`, `:74`, `:90`;
    `driver_windows.go:154`) and `Run` repeats them and adds one for the host's resolvers
    (`CORE/driver/hyperv/hostdns_windows.go:13-21`). Here the probe's order is cheapest
    first; the first check that fails is the refusal, and doctor is where all are shown:
    1. settings: the network name rule (decision 35); `--image`'s extension and that it
       can be read (decision 29);
    2. files: the relay disk and its stamp (decisions 75 to 79), the executor (decision
       14), the cache directory (decision 96), the prepared chain and its grace refusal
       (`driver_windows.go:163-189`), without starting a refresh: a probe creates nothing
       (DRV-30);
    3. the token: Hyper-V Administrators or elevated, read in-process
       (`capability_windows.go:19-41`);
    4. the service: dial and `ping` (decision 44);
    5. one host read: one script that prints the hypervisor flag, whether the Hyper-V
       management service and PowerShell module are there, the account's group
       membership when the token lacks it, every NAT's name and prefix, the candidate
       NAT's switch and host addresses, whether a switch named
       `buildwarden-hyperv-service-nat` exists, and the default route's resolvers, then the done
       marker (`CORE/driver/hyperv/powershell.go:26-34`). A host without the module
       prints that fact; it does not fail the script.
    `Run` makes the same one read once, before it asks the service; doctor makes it once.
    `powershell.exe` is started by its full path under the system directory, as the
    service does.
25. **[mine]** Every refusal of a probe is a fixable error, including a host read that
    cannot be made (PowerShell does not start, ends without the marker, prints what
    cannot be parsed, or passes its limit): `could not read this host's Hyper-V state:
    <reason>`, fix `run "warden doctor --driver hyperv"`. The read's limit is 20 s, under
    warden's 30 s for a probe (`CORE/cmd/warden/drivercall.go:33-37`). Reason: the
    suite's static tier accepts exit 0 or a fixable refusal for a listed guest
    (suite sitting, q6; `CORE/conformance/driver/guests.go:259-271`), and the kit reports
    a plain error as `internal` (`CORE/driver/drivercmd/errors.go:35-45`); "could not
    look" is said, not hidden.
26. **[mine]** doctor changes nothing on the host (DRV-25, `v1.md:296-298`) and prints, in
    order:
    1. the kit's build-link lines (`CORE/driver/doctor.go:19-47`), with no launcher
       stamp passed (decision 77);
    2. `Hyper-V hypervisor present`, `Hyper-V feature enabled`, `Token read`, `Hyper-V
       Administrators` with the stale-token note (`CORE/driver/hyperv/doctor.go:49-61`);
       `Full Administrator` stays as a row that says what it is for now: `setup` only;
    3. `Network service` (decision 44's states); every state but answering blocks;
    4. `Earlier service WardenHyperV` (decision 52), only when that name is registered;
       never blocks;
    5. `Relay boot disk` (decision 79);
    6. `Guest executor`: `embedded, buildwarden <version>`, or the failing row of
       decision 14;
    7. `Image cache`: the directory and where it came from (`default` or `[driver.hyperv]
       cache_dir`); doctor does not create it (decision 105);
    8. `Prepared base`: today's summary and grace rule
       (`CORE/driver/hyperv/imagestatus.go:50-86`);
    9. `VM lifecycle`: OK by Hyper-V Administrators or elevation, else BLOCKED with the
       group fix;
    10. `Build network` (decision 45's verdict), then `NAT and build link` when they
        overlap, and `Relay resolvers` (`CORE/driver/hyperv/doctornet.go:33-67`);
    11. `Not ready: <first reason>` when blocked.
    The strategy section and the slot rows (`doctor.go:82-86`, `:195-224`;
    `doctornet.go:131-156`) are not moved: there is one strategy. A network name outside
    the rule is the command's fixable error with no rows after it, the same as `run` and
    `setup` ("refused everywhere").
27. **[mine]** An image manifest that exists and cannot be read is a fixable error naming
    the file in every command, `image-list` included, and a blocking row in doctor.
    Reason: report or refuse; "no images" is a different fact
    (`imagestatus.go:29-34` is where the two meet today). A missing manifest stays "none".
28. **[Jeff]** "host locks, VM and work-directory names, VM Notes format unchanged until
    removal from core" (small choice 5). **[mine]** The list, so two copies on one host
    keep seeing each other: locks `hyperv-build-<id>` (`CORE/driver/hyperv/clean.go:17`),
    `hyperv-network` (`allocate.go:24`), `hyperv-iso`, `hyperv-prepare` (`prepare.go:30`),
    all in the kit's lock directory `<UserCacheDir>\buildwarden\locks`
    (`CORE/driver/hostlock.go:33-39`); VMs `warden-build-<id>` (`buildhost.go:199`),
    `warden-relay-<id>` (`provision.go:11`) and `warden-prepare-<stamp>`; the work
    directory `warden-hyperv-<id>-*` under the request's tmpdir (`driver_windows.go:72`);
    the Notes `warden-relay-ip=<addr> warden-relay-switch=<switch>` (`allocate.go:26-34`).
    The build switch is `warden-<id>`, now the service's to name
    (`DRV/specs/hyperv-service/v3.md:41-42`).
29. **[Jeff]** "Linux-guest code removed (guest list [windows]); VM generation handling
    stays for an explicit --image" (small choice 4). **[mine]** The `isWindows`
    parameters and branches go (`buildassets.go:107-110`, `:156`;
    `winseed_windows.go:17-24`; `environment.go:30-35`; `buildhost.go:182`, `:369`;
    `provision_local_windows.go:196`; `relayhost.go:56-58`); the kit refuses any other
    guest before the driver's code runs (DRV-84, `drivercmd.go:379-387`). A prepared
    chain's generation comes from the manifest (`buildassets.go:177`); an explicit
    `--image` is `.vhd` for generation 1 and `.vhdx` for generation 2, and any other
    extension or an unreadable file is a fixable refusal. A `.vhdx` that must boot
    generation 1 is no longer possible; the docs say so.
30. **[Jeff]** "background image refresh: driver-private code writes its own image-prepare
    request and starts the driver's own executable detached" (small choice 10; DRV-35,
    `v1.md:355-357`). **[mine]** How. The kit's helper is not used: it runs the current
    executable with warden's command line (`CORE/driver/detach.go:23-41`, `:68-73`). When
    a refresh is due and no prepare holds the lock (`CORE/driver/hyperv/freshness.go:23-47`),
    `run` writes `<cache>\prepare-request.json`:
    `{"contract":1,"os":"windows","source":"","config_file":"<start.config_file, when one
    was sent>","args":[],"verbose":false}` (the kit requires `os`,
    `CORE/driver/drivercmd/main.go:141-147`; the run's flags are not image-prepare's).
    It starts the file `os.Executable` names with the one argument `image-prepare`, the
    request file as standard input (`main.go:205-214`), output to `<cache>\prepare.log`,
    `WARDEN_DRIVER_RESULT` set to `<cache>\prepare-result.json` and
    `WARDEN_DRIVER_REQUEST` removed from the child's environment, with no console and in
    its own process group (the flags of `CORE/driver/detach_windows.go:13-17`). The
    progress lines stay (`freshness.go:39-45`) and name the log. A start that fails is
    reported on the build's progress and in the log, and the build goes on with the
    current base, as today. The child is not the build's: reap's match names the run
    process only.
31. **[mine]** Two builds that start inside the child's start-up window can both start a
    child, as today (`freshness.go:34-38`). The second child finds the lock held, prints
    decision 102's lines and writes an empty-path result, which the first child's result
    later replaces. Stated, not closed: a start lock would be a new lock name against
    decision 28.

### The network: through the service only

32. **[Jeff]** "Service first, every build asks the service." There is no in-process
    per-build network. With no service installed the driver refuses with the install fix.
    Installing the service is the operator's own setup script, not something the driver
    does. An elevated caller takes the same path as any other.
33. **[mine]** The driver imports `internal/service/client` and `internal/service/protocol`
    and changes neither. `Target.Do` has fixed waits and no cancellation
    (`DRV/internal/service/client/dial_windows.go:128-143`), so the driver has one small
    function of its own, `ask(ctx, request, wait)`, made of the exported `Target.Dial`
    (`dial_windows.go:49-64`) and `RoundTrip` (`DRV/internal/service/client/client.go:18-31`):
    it sets the connection's deadline to `wait` and closes the connection when `ctx`
    ends. `Dial` already makes HVS-4's and HVS-5's checks before anything is sent
    (`dial_windows.go:49-82`). Reason: `internal/service/` is a security path and the
    service binary links the client, so a change there would force an attended reinstall
    (decision 116).
34. **[Jeff]** "the driver names a network to the service only when the user configured
    one (--network or [driver.hyperv] network); warden-dev stops being an implicit
    default" (choice 10). **[mine]** `DefaultDevSwitch` and the fallback
    (`CORE/cmd/warden/host.go:292-297`; `CORE/driver/hyperv/driver_windows.go:16-21`) are
    not moved. An empty value is "none configured": an empty flag is not set by the
    contract, and what an empty string in the file means is the driver's to say
    (`v1.md:1052-1057`); this driver reads it as not set. With none,
    the request has no `network` member (`DRV/internal/service/protocol/protocol.go:160-167`)
    and the service uses its own NAT (`v3.md:253-258`).
35. **[Jeff]** "network names HVS-14 refuses are refused everywhere (setup, doctor, run)
    with a fix stating the migration" (small choice 6). **[mine]** The check is the
    service's own function, `protocol.ValidNetwork` (`protocol.go:120-123`), made first
    in each of the three commands: before any read of the host, before `setup`'s check
    for elevation, and before the name is put in any script. One text for all three
    (What a user sees).
36. **[Jeff]** "No slots" (Q1): `setup` makes and verifies only the NAT, `--slots` is not
    declared, and existing slot switches are left and named as not used. **[mine]** What
    that makes of the words. "Durable network" now means: the NAT `<network>-nat`, its
    Internal switch of the same name and the host address on it, the specification's own
    definition (`v3.md:43-44`). It is not a way to build without the service. The durable
    build switches `<network>-<i>` ("slots") are not made, read or used by this driver;
    every build's switch is the service's `warden-<build ID>`. What goes with the slots
    is their allocation (`CORE/driver/hyperv/allocate.go:89-108`), their verification
    (`buildhost.go:287-301`) and their doctor rows; none is moved. A host that builds
    non-elevated on slots with no service today is refused by this driver until the
    service is installed (decision 32).
37. **[mine]** `ensure_network` is sent once per build: after the build's host lock is
    held, after the state file is saved (decision 53), after disks, work directory and seeds as today (`driver_windows.go:66-104`), and
    before the host lock `hyperv-network` is taken. It is not sent under `hyperv-network`:
    the service runs one operation at a time itself (HVS-27, `v3.md:330-334`), a measured
    `ensure_network` is 21 to 27 s (`EVID:123-125`), and holding the driver's lock across
    it would queue every other build's address allocation behind it.
38. **[mine]** The wait for `ensure_network` is the specification's: 5 s to connect, then
    165 s (HVS-29, `v3.md:343-344`; `protocol.go:49-55`). When the driver's context ends
    first, it closes the connection and goes to teardown. A request still waiting its
    turn is then dropped by the service without touching the host (HVS-7, HVS-27). One
    in progress runs to its end: that is read in the service's code, which looks for a
    client that left once, when the request's turn comes
    (`DRV/internal/service/server.go:225-241`); the specification states only the drop.
    The driver's `teardown_network` waits behind it.
39. **[mine]** How the answer is used. Every string has already matched its pattern
    (`DecodeResponse`, `DRV/internal/service/protocol/wire.go:249-263`, `:305-323`).
    - `build_switch` must equal `protocol.BuildSwitch(id)`, and `nat` must equal
      `<network>-nat` when a network was sent, else `protocol.ServiceNAT`. Anything else
      fails the build, with one `teardown_network`. The driver does not go on with a
      network it did not ask for.
    - `build_switch_id` and `nat_switch_id` are what the VMs attach by (decision 40). The
      two names are for messages, the relay VM's Notes and the kept list.
    - `nat_prefix` and `host_ip` are the relay's prefix and gateway. They feed the
      overlap check against the build link and the resolver rule
      (`CORE/driver/hyperv/buildnet.go:144-160`) and the address allocation
      (`allocate.go:54-87`, `:121-151`). No constant of the driver is used for either.
      A refusal by either check fails the build, with one `teardown_network`.
    - `build_switch_created` and `nat_created` are shown under `--verbose` and decide
      nothing. The NAT is never the driver's to remove (HVS-25, `v3.md:285-286`).
40. **[mine]** Attachment is by Id and read back. The service design handed this to this
    item (`LOOP/.dev/queue/items/done/hyperv-service.design.md:792-796`; HVS-26,
    `v3.md:321-326`).
    - Relay VM: both adapters are connected to the switches found by `build_switch_id`
      and `nat_switch_id`; each adapter's switch Id is read back in the same PowerShell
      start and must equal the Id asked for.
    - Build VM: the build switch is read again by Id and must be exactly one Private
      switch; the VM's one adapter is connected to it; the switch's adapters are then
      read and must be exactly this build's relay VM and build VM, once each (the check
      `CORE/driver/hyperv/buildhost.go:305-330` makes for a shared switch, applied to
      the build's own).
    - An Id that is gone, a switch that is not Private, or another adapter fails the
      build before the build VM starts, with teardown (HVS-26, MUST).
    Reason: the relay being the build VM's only peer is the build-link guarantee, and
    HVS-26 requires attachment by the Ids the service read back (`v3.md:321-326`). The
    attachment code is written new here. How PowerShell connects by Id is U8; the read-back is the proof
    either way.
41. **[mine]** The address allocation, the Notes format and the `hyperv-network` lock are
    unchanged (decision 28). Their inputs are the service's `nat_prefix` and `host_ip`,
    and the switch written to Notes is `build_switch`. The slot half of `allocateRelay`
    (`allocate.go:139-150`) is not moved. The lock's scope (one user) is unchanged.
42. **[mine]** One mapping from the service's answer to the driver's outcome, by
    `error.code` only. The service's `message` is shown and never acted on (HVS-17,
    `v3.md:177-180`), and is passed through `protocol.CleanText` before printing. The
    fix is chosen by the code and by whether a network was sent, never by the message:
    the table says, per row, whether the service's fix is shown as it is, replaced by
    the driver's, or followed by the driver's sentence that puts the service's client
    words ("send the durable network's name", "ask again") in warden's terms. A test ranges over
    `protocol.Codes` (`protocol.go:83-88`) and fails when a code has no row for either
    operation. The tables are in "What a user sees".
43. **[mine]** After a failed `ensure_network` the driver sends exactly one
    `teardown_network` for the build ID before it reports `failed`, except where the
    service guarantees it touched nothing: the six codes of HVS-12's eight checks
    (`request_too_large`, `bad_request`, `version_mismatch`, `unknown_op`,
    `invalid_build_id`, `invalid_network`; `v3.md:115-131`, HVS-13), and a dial that
    sent nothing. Reason: `failed`
    promises the driver has torn down (`v1.md:637-638`), and after `timeout`, no answer,
    or `host_failed` the host's state is not known to the driver (HVS-28, `v3.md:336-341`).
    One rule costs one read by the service (2.5 to 8.5 s measured, `EVID:124-125`) on a
    failing path.
44. **[mine]** The service's state, for the probe and doctor: the dial and a `ping` (5 s
    to connect, then 2 s, `protocol.go:52`), and on failure a status query of the service
    control manager with connect and query-status rights through the client's
    `ServicePID` (`dial_windows.go:101-124`); no PowerShell. The states are the ones the
    unchanged client lets the driver tell apart without reading a message or a fix text:
    - the pipe's server is not the service: `errors.Is(err, client.ErrNotTheService)`
      (`dial_windows.go:28-30`, `:66-82`);
    - not registered: `ServicePID`'s error is `ERROR_SERVICE_DOES_NOT_EXIST` (its errors
      wrap with `%w`, `dial_windows.go:104-121`);
    - registered and not running: process ID 0;
    - running, and the pipe did not open or `ping` was not answered in its wait;
    - state unreadable: any other error of `ServicePID`;
    - another protocol: the answer's `version_mismatch` or integer `version`.
    A refused open (access denied) is not a state of its own: `Dial` formats its cause
    into a message (`dial_windows.go:50-57`; `protocol.go:172-184`, no `Unwrap`), so the
    driver cannot test for it, and it does not match on text. It shows as "running,
    did not open" with the client's message, which carries the host's error, and a fix
    that names the group. A service that serves at most 16 connections (HVS-11,
    `v3.md:103`) may also give no answer in time because it is busy, so that row's fix
    says to try again before any restart. Each state has its own message and fix (What a
    user sees). A failed read of the state is never reported as "not installed". Every
    state but answering refuses a build.
45. **[mine]** The probe predicts the service's NAT rule (HVS-22, `v3.md:247-258`) from its
    one host read, with one pure function shared by `run`'s probe and doctor:
    - a configured network must have `<network>-nat`, else the refusal pointing at
      `setup`;
    - with none configured, three branches as the specification has them: the service's
      own NAT when it exists; on a host with no NAT, none yet (the service would make
      one on `protocol.NATPrefix`, `protocol.go:40`), unless a switch named
      `buildwarden-hyperv-service-nat` exists without its NAT, which is the refusal with
      the command that removes the switch (`v3.md:384-386`); else the refusal naming the
      other NAT.
    The NAT the build would use is then checked against the build link
    (`driver_windows.go:145-159`; `doctornet.go:122-129`). The service stays the
    authority: the build still asks it and its refusal is reported in its own words.
    Reason: the read is needed anyway for the overlap check, and the prediction moves
    the commonest refusal ahead of the build's lock and stage directory (DRV-33). Risk
    stated: two statements of one rule in one repository can drift; the function is
    tested against the specification's cases.
46. **[mine]** With `--keep-vms`, no VM is removed and no `teardown_network` is sent. The
    kept list names `switch warden-<id>` beside the VMs. Today's entry reads `ephemeral
    network warden-<id>` (`driver_windows.go:252-255`); the text changes because there is
    one kind of build network now, and it is an output line. `warden clean` removes them
    later.
47. **[mine]** Nothing about the network goes in the state file. reap needs only the build
    ID, which it is given, and `teardown_network` takes nothing else (`v3.md:108-113`);
    so reap resolves no setting (DRV-C10, `v1.md:1063-1070`).
48. **[mine]** The driver holds no code that makes or removes a switch or a NAT, other than
    `setup`'s. Removing a build switch is always a `teardown_network` request. With no
    service answering there is no direct read or removal of the switch in its place: the
    command says it could not look (decision 62).

### setup

49. **[Jeff]** "setup stays an elevated in-process command that makes the durable network,
    for hosts that configure one" (small choice 18). **[Jeff]** "No slots" (Q1).
    **[mine]** What it is now:
    - It needs an elevated token and refuses otherwise. It never asks the service: the
      protocol has no operation that makes a durable network.
    - It makes or adopts exactly three things: the Internal switch `<network>-nat`, the
      host address on that switch's own host adapter, and the NAT `<network>-nat` on
      `--nat-prefix` (default `192.168.240.0/20`, host `192.168.240.1`, as today,
      `CORE/driver/hyperv/setup.go:17-20`).
    - It makes no build switch and no slot. `--slots` (`settings.go:46-49`) is not
      declared. Through warden it never reaches the driver: warden registers only the
      flags describe declares (`CORE/cmd/warden/driverflags.go:13-21`) and refuses the
      rest itself, `unknown flag --slots for driver "hyperv"` (`driverflags.go:437-445`).
      A direct call with `--slots` in `args` is refused by the kit
      (`CORE/driver/drivercmd/settings.go:499`). Slot switches
      and an old shared switch already on the host are left untouched, and one output
      line names them as not used by this driver. The trim-and-retire logic
      (`setup.go:113-132`) is not moved.
    - It removes nothing it did not make in this run.
50. **[Jeff]** `setup` with no network name is refused, `pass --network <name>` (Q2; "The
    others are all reasonable"). **[mine]** The name comes from `--network` or
    `[driver.hyperv] network`. The reading behind the refusal: `warden-dev` is no
    implicit default for what builds send (decision 34); a setup that
    quietly made `warden-dev` would be followed by a build that sends no name and is
    refused. A host that configures no network needs no setup: the service makes its own
    NAT.
51. **[mine]** `setup`'s NAT rule is written so that "ready" means the service will take
    the network. It reads first and refuses before any change.
    - `--host-ip` must lie inside `--nat-prefix`; otherwise `setup` refuses before any
      read, naming both. The two defaults fit each other; a `--nat-prefix` given alone
      is refused with the fix `pass --host-ip <an address in that prefix>`. No address
      is derived from the prefix (the defaults are `setup.go:17-20`).
    - `--nat-prefix` must not overlap the build link, today's check
      (`CORE/driver/hyperv/setup.go:183-197`). The link is the setup request's
      `vm.build_link`, which warden sends to `setup` as it does to `doctor`
      (`CORE/cmd/warden/host.go:333-351`); an empty value is the kit's default link,
      read as doctor reads it (decision 23). The check comes after the `--host-ip`
      check and before the elevation check and any read. Message `--nat-prefix <prefix>
      overlaps the build link <link>`; fix `pass another --nat-prefix with a --host-ip
      inside it, or set [vm] build_link in warden.toml to a /30 outside it`. An adopted
      NAT sits on `--nat-prefix`, so the one check covers it.
    - `<network>-nat` exists: it must pass the checks the service makes of a durable NAT
      (HVS-23, `v3.md:265-271`), sit on `--nat-prefix` (`setup.go:170-176`), and its host
      address as read must equal `--host-ip`, else it is refused naming both. It is
      adopted unchanged.
    - `<network>-nat` absent and the host has any other NAT: refused, naming that NAT,
      nothing changed. Whether Windows accepts a second NAT is U12; a refusal before the
      switch and address are made leaves nothing half made.
    - Otherwise: create, then read back with the same checks.
    `setup` ends by naming the key to set and by saying whether the service answers now
    (one `ping`). A service that does not answer is reported with its fix and does not
    fail `setup`: the network is `setup`'s whole scope. The two never contend for one
    NAT: the service only reads `<network>-nat` (`v3.md:250-252`, `:271`), and `setup`
    never touches `buildwarden-hyperv-service-nat`. Read: a NAT made by core's setup
    passed the service's checks on windows-desktop (`EVID:43-51`).

### Beside the earlier service and the linked copy

52. **[Jeff]** "doctor: one informative row when WardenHyperV is registered (not used by
    this driver; both can stay installed)" (small choice 9); its wording is settled after
    the Windows machine shows it (2026-12-11). **[mine]** The draft row: `Earlier service
    WardenHyperV: registered (<state>); not used by this driver. Both can stay installed;
    on a host that runs both, run warden setup once and configure the durable network`
    (the advice of `DRV/docs/service.md:233-237`). The read is one query-status call.
    Nothing else in this driver names `WardenHyperV` or its pipe. On a host with both, a
    build's switch is `warden-<build ID>` for both (`DRV/docs/service.md:231-232`) with
    build IDs random per build, and a NAT that is neither the configured durable one nor
    the service's is "another NAT" to this driver, whoever made it.

### Lifecycle: state, kill, teardown, reap, clean

53. **[mine]** The state file is `drivercmd.SaveState`'s JSON
    (`CORE/driver/drivercmd/state.go:15-41`, atomic by temporary file and rename) with
    three members, as vz's: `run` (`{pid, created, image}`); `build_id`; `tmp_root` (the
    request's tmpdir, else the system's as the build saw it, resolved, as
    `CORE/driver/vz/reap.go:25-28`). It is saved once, after the probe's checks and
    before the build's host lock, the work directory or anything else (DRV-61,
    `v1.md:680-684`). A save that fails refuses the build before anything is created.
    It holds no record of how far the build got: reap looks everywhere every time
    (decision 63), so nothing in the file can make it skip a place. For reference, the
    order in `run` is work directory (`driver_windows.go:72`), network (`:104`), relay
    VM (`buildhost.go:167`), build VM (`:227`).
54. **[Jeff]** "Port the vz rule": the state file holds PID, creation time and image path;
    reap kills the run only on a three-way match; no job object. **[mine]** `created` is
    the process's creation FILETIME from `GetProcessTimes`, stored as its 64-bit count in
    decimal; `image` is what `QueryFullProcessImageName` (flags 0) returns. `run` records
    itself with the same two calls on its own handle, and reap compares for exact
    equality. Reason: `os.Executable` and a second API can spell one path two ways, and
    a false mismatch leaves a live run.
55. **[mine]** Reap's process check goes through one handle:
    `OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION|PROCESS_TERMINATE|SYNCHRONIZE)`, then
    the two values are read on that handle, then `TerminateProcess` on it, then
    `WaitForSingleObject` on it for 10 s (vz's `reapWait`, `CORE/driver/vz/reap.go:71-72`).
    Reason: an open handle pins the process, so the ID cannot be reused between the match
    and the kill. A process whose handle is already signalled counts as gone. A run that
    is not gone after the wait is exit 1 fixable naming the process.
56. **[mine]** Open failures. `ERROR_INVALID_PARAMETER` (no such process): not found, go
    on. `ERROR_ACCESS_DENIED`: reopen with `PROCESS_QUERY_LIMITED_INFORMATION` alone; if
    the three values match, exit 1 fixable, `cannot end the build's driver, process <n>`,
    fix `run warden clean from an elevated shell, or as the user who ran the build`; if
    they do not match, the process is not the build's and is left; if that open is denied
    too, exit 1 `could not look at process <n>` with the same fix (DRV-24,
    `v1.md:288-295`).
57. **[mine]** The process code is `procs_windows.go` with a `procs_other.go` stub whose
    every lookup is an error, as `CORE/driver/vz/procs_other.go:11-23`; off Windows a
    state file that names a process is exit 1. All the calls are in
    `golang.org/x/sys/windows`, which the module requires (`DRV/go.mod:7`). No lookup of
    processes by name is ported: the relay here is a VM.
58. **[Jeff]** "each PowerShell run is tied to the command's context". **[mine]** One
    PowerShell runner replaces the three context-less functions of
    `CORE/driver/hyperv/powershell.go:15-48`. It takes a context and a limit and starts
    with `exec.CommandContext` and `WaitDelay` 5 s (the form of
    `DRV/internal/service/powershell_windows.go:53-67`). No start without a context
    remains; a test holds that the package has no `exec.Command(` call. A start that
    passes its limit is a fixable error naming the step and the limit. For every command
    but `run` the kit passes `context.Background()` (`CORE/driver/drivercmd/main.go:106`),
    so there the only bound on a child is the limit the driver sets.
59. **[mine]** Teardown runs under a fresh context with decision 65's deadline: not the
    run's cancelled one, and not an unbounded one (the form at `buildhost.go:213`,
    `relayhost.go:207`, `driver_windows.go:259`). Each result is read.
60. **[Jeff]** "Strict, no retry": remove VMs, ask the service for the switch, read each
    removal back; if anything stayed, run's teardown ends failed with a fixable error
    naming the object and the fix, reap exits 1 fixable, clean counts the build as not
    cleaned and keeps its work directory. **[Jeff]** Teardown removes both VMs in one
    PowerShell start (choice 14). **[mine]** One removal routine, called by run's
    teardown, reap and clean, in this order:
    1. One PowerShell start that, for each VM name of the build (`warden-build-<id>`,
       `warden-relay-<id>`), turns off and removes every VM of that name, then reads the
       host again and prints one line per name (`absent`, `removed`, or `present` with
       the host's error text) and the done marker. The same start reads whether a
       switch named `warden-<id>-nat` exists and prints one more line for it, `absent`
       or `present`; it is read only, never removed (decision 69).
    2. A VM still present is recorded as stayed, by name, and the pass goes on.
    3. Exactly one `teardown_network` with the build ID, whatever step 1 found: the
       service is always asked for the switch. `ok` with `removed` or `absent`: gone.
       `not_removed`: stayed; when a VM that stayed is still attached, that is the
       service's `in_use` with its count (`v3.md:296-300`), and it is reported as the
       switch's outcome. No `teardown` member, an error, no answer, the driver's wait
       passing, or no service: not known, which is treated as stayed.
    4. The settle and the second read-back, when owed (decision 61).
    5. The work directories `warden-hyperv-<id>-*` under the root, last, and only when
       nothing stayed (decision 64).
    The outcome names every object that stayed: the VMs first, then the switch
    `warden-<id>`, then a `warden-<id>-nat` that was read present. The routine takes a
    set of builds: run's teardown and reap pass one, and clean passes every build it
    did not skip, so steps 1 and 4 are one start each for the whole set and steps 3 and
    5 are per build (decision 66). Only names derived from
    a build ID that matches `^[a-z0-9]{8}$` (`CORE/driver/hyperv/clean.go:23-37`) enter
    a script. Reason for one routine: three callers with one order.
61. **[Jeff]** "reap removes by name, waits, and reads back a second time". **[Jeff]** A
    VM that appears at reap's second read is reported, exit 1, and not removed in the same
    command (Q10; "The others are all reasonable"). **[mine]** The rest. In reap this
    happens every time there is a state file, whatever the build did: the wait is a settle
    of 10 s, counted from the end of the removal start (time spent waiting on the service
    counts toward it), followed by one read-only start that reads the two VM names. Run's
    teardown and clean are not reap, and his sentence does not cover them. There: run's
    teardown owes the settle and the second read only when a creating start ended without
    its result being known (cut by the context or its limit); clean owes one settle and one
    read per sweep, when it removed anything. A VM read then is exit 1 fixable, `appeared
    after the build's removal`, fix `run warden clean --driver hyperv again`. It is not
    removed in the same command (Q10), which keeps "no retry" whole; a user can then need
    two `warden clean` runs after a kill. The 10 s is a first value, set from native case 9.
    The switch needs no second read: the service runs requests one at a time, so the
    routine's `teardown_network` runs after a late `ensure_network`. Not chosen: a shortcut
    by a recorded stage (reap skipping the look, the settle or the second read where the
    state file says nothing was begun). It would narrow his sentence. The cost of the
    rule as chosen: every reap costs two PowerShell starts, one read by the service (2.5
    to 8.5 s measured, `EVID:124-125`) and the 10 s, and the suite reaps once after every
    clean stop and twice after a kill (`CORE/conformance/driver/lifecycle.go:772-779`,
    `:1104-1108`), each inside the 120 s it allows a reap (`lifecycle.go:763-764`).
62. **[mine]** With no service answering (any state of decision 44 but answering): reap
    and clean still remove the VMs, then report that they could not look for the switch
    `warden-<id>`, with the state's fix followed by `, then run warden clean --driver
    hyperv, or warden-hyperv-service.exe request teardown_network --build-id <id>`; reap
    exits 1 fixable (DRV-24), clean counts the build as not cleaned and keeps its work
    directory. clean's probe checks the contract, flags and keys only and starts neither
    PowerShell nor a dial. Reason: a host whose service is down can still get its VMs
    off, and nothing is reported as success for a place that was not looked in. The
    alternative, refusing clean in its probe until the service answers, would leave VMs
    running for want of a switch read.
63. **[mine]** Reap with no state file removes 0: the file is saved before anything is
    created (decision 53), vz's rule (`CORE/driver/vz/reap.go:88-95`). It refuses a
    state file whose `build_id` is not the ID it was sent. With a state file it always
    does all of it: the run process (decisions 54 to 56), decision 60's routine over
    both VM names, the switch and the directories, and decision 61's settle and second
    read. A reap of a build that ended cleanly, or was kept, does the same. A second
    reap does the same and removes 0.
64. **[mine]** The work directory is removed last and only when everything before it
    passed, in run's teardown as in reap and clean. Reason: after `failed` warden removes
    the build's record and sends no reap (`v1.md:630-638`;
    `CORE/cmd/warden/drivercall.go:938-948` marks leftovers only after a kill), and clean
    finds a build by its VMs or its work directory (`CORE/driver/hyperv/clean.go:66-92`).
    The directory is then the one thing that leads a later clean to a switch that stayed.
    Stated once, here and in `docs/driver.md`: clean finds a build again only while a
    VM of it exists or a work directory of it is under the tmpdir that clean is given,
    which is that invocation's and not the build's (`CORE/cmd/warden/clean.go:148-158`).
    So every message for a switch that stayed or is not known names the switch and the
    direct command, `warden-hyperv-service.exe request teardown_network --build-id
    <id>`, beside `warden clean`; and a build that clean found by its VMs alone says in
    its not-cleaned line that a later clean will not find it.
65. **[Jeff]** "the driver's wait on the service's teardown is capped below warden's
    teardown wait in run's teardown and in reap". **[mine]** The numbers, until the
    timing record corrects them. One budget of 50 s for run's teardown and one for a
    whole reap, against warden's default 60 s (`CORE/cmd/warden/config.go:105`;
    `v1.md:616-618`), which also bounds the reap after a kill (`drivercall.go:940-941`).
    The worst-case lines, every step at its limit, in seconds from the budget's start:

    | Pass | Kill wait | Removal start | Service's wait, connect included | Settle | Read start | Files, message |
    |---|---|---|---|---|---|---|
    | run's teardown | - | to 20 | to 45 | - | - | to 50 |
    | run's teardown, a creating start cut short | - | to 20 | to 35 | passed at 30 | 35 to 45 | to 50 |
    | reap | to 10 | to 30 | to 35 | to 40 | 40 to 45 | to 50 |

    The reap's line is the weak place and is said plainly: with the kill wait and the
    removal start at their limits the service has 5 s, and the only measured service
    operations that change the host took 21 to 27 s (`EVID:123-125`); a
    `teardown_network` that removes a switch was never measured (U30). Expected, not
    measured: the kill wait is near zero and the removal start a few seconds, which
    leaves the service about 25 s. A build killed during `ensure_network` is the other
    weak case: reap's request waits behind the operation in progress (decision 38), so
    it can pass its wait; reap then exits 1 with "not known" and the fix. The suite's
    kill case, which needs the first reap to exit 0 (`lifecycle.go:1104-1106`), kills
    at `relay-started`, `environment-started` and mid-build (`:975-993`), all after
    `ensure_network` has answered (read). Native case 1 measures each step, a removing
    `teardown_network` included, before any kill case runs. When a number is over, the
    builder first moves the split inside the 50 s; if no split fits, the item goes to
    Jeff. The cap is a constant of the driver: `Start`
    has no field for warden's wait (`CORE/driver/host.go:22-62`), and a reap cannot tell
    whether warden bounded it (`CORE/cmd/warden/clean.go:175-176` sends it unbounded), so
    reap always uses it. When the wait passes, the driver closes the connection; the
    result is not known and the pass ends failed, with the fix of decision 64.
    This follows choice 14 where the specification's client wait is a SHOULD (HVS-29,
    limit plus 45 s): a teardown whose client left before its turn is dropped untouched
    (HVS-27), which is why the outcome is "not known".
66. **[Jeff]** The driver's `clean` does "today's sweep by VM name and skipping the builds
    warden names as live"; kept builds and pre-upgrade leftovers stay removable by
    `warden clean`; the sweep's scope is today's, unchanged (2026-12-11; the idea
    hyperv-clean-cross-account). **[Jeff]** "Accept and report it" (Q11): for one
    pre-upgrade object, a switch `warden-<id>-nat` left by the linked copy, that sentence
    is changed (decision 69). **[mine]** The sentence is met here for VMs, work
    directories and the switch `warden-<id>`. Clean, strict:
    - One start lists the VMs under the two build prefixes; the work directories under
      the request's tmpdir, else the system's, are read as today (`clean.go:56-92`). A
      listing that fails is exit 1 fixable.
    - A build is skipped when its ID is in `keep_ids` or its `hyperv-build-<id>` host
      lock is held (`clean.go:95-99`; DRV-27, `v1.md:313-315`). A build whose lock cannot
      be checked is reported and counts as not cleaned.
    - One start removes the VMs of every remaining build and reads them back; then one
      `teardown_network` per build, each with the specification's wait (5 s, then 105 s);
      then one settle and one read-back for the sweep; then each build's directories.
      Reason for the full wait: warden puts no limit on the driver's `clean`
      (`CORE/cmd/warden/clean.go:187`), and clean is the fix every capped pass names, so
      it must be able to outwait a busy service.
    - A build with anything left keeps its directories, is reported by name and is not
      counted. **[Jeff]** Clean finishes the other builds, then exits 1 naming each build
      not cleaned (Q9; "The others are all reasonable"). **[mine]** The exit is a fixable
      error, and it is warden's own rule for failed reaps
      (`CORE/cmd/warden/clean.go:146-147`, `:194-196`); the consequence is that warden
      returns the error before it prints the removed count.
    - Its lines are `Removing ...` on standard error (DRV-27, `v1.md:310-312`).
    - It does not sweep by switch name. A switch with no VM and no work directory is
      removed with `warden-hyperv-service.exe request teardown_network --build-id <id>`
      (`v3.md:371`), which the fixes name. Reason: a switch sweep would widen what he
      chose to leave as it is.
67. **[mine]** `removed` of reap counts the run process killed, each VM removed, the switch
    when the service answers `removed`, and each directory. `removed` of clean counts
    builds fully cleaned, as today (`clean.go:44-47`), plus 1 when `cache: true` removed
    the cache directory (decision 106). Reason: DRV-27 says only that clean returns how
    many it removed, and warden counts its own cache the same way
    (`CORE/cmd/warden/clean.go:98-102`). A cache that was kept adds nothing.
68. **[mine]** Prepare VMs (`warden-prepare-<stamp>`) are not a build's. Reap and clean
    never touch them (`clean.go:23-25`); `image-prepare` removes earlier ones at its
    start under the `hyperv-prepare` lock, as today (`CORE/driver/hyperv/reap.go:13-33`,
    `prepare.go:74-82`). The removal of its own VM at the end is read back; a VM that
    stays is a warning line naming it and the fix (the next prepare removes it, or
    `Remove-VM`), and the prepared layer stands: it is good and recorded.
69. **[Jeff]** "Accept and report it" (Q11): a switch `warden-<id>-nat` left by the linked
    copy is not removed by the new driver; clean names it with the elevated commands and
    counts the build as not cleaned. This changes his 2026-12-11 sentence ("pre-upgrade
    leftovers stay removable by `warden clean`", decision 66) for that one object, and
    for no other. **[mine]** Why it cannot be otherwise under his other choices, and how
    it is done. The service removes only the Private switch `warden-<id>` (HVS-25), and
    the driver removes nothing in-process (decisions 32, 48). The one removal routine
    (decision 60, step 1) reads, in its removal start, whether a switch of that name
    exists for the build ID. One found is reported with the message and the two elevated
    commands of "What a user sees", and counts as an object that stayed, named last in
    the outcome: in clean the build is not counted in `removed`, keeps its work
    directory when it has one, and is named in the exit-1 error (decision 66). A build
    with a work directory is found again by the next `warden clean`, which finishes it
    once the operator has run the two commands. A build that clean found by its VMs
    alone has no work directory, and its VMs are gone after step 1, so no later clean
    finds it (decision 64): for it the fix ends at the two commands, without `then run
    warden clean`, and its not-cleaned line says that nothing else of the build remains
    and that a later clean will not find it. The routine is one for all three
    callers, so run's teardown and reap would report the same; a build of this driver
    never makes a switch of that name, so in practice only clean meets it. Clean still
    does not sweep by switch name (decision 66): a `warden-<id>-nat` whose build has no
    VM and no work directory left is not found. Clean removes no switch whose name is
    not `warden-<8 letters or digits>`, and that one only through the service.
70. **[mine]** What the context rule does not cover is stated, not compensated for. A
    driver killed outright (warden's kill on Windows ends the one process,
    `CORE/cmd/warden/drivercall_windows.go:18-24`; reap's kill likewise) leaves a
    PowerShell child in flight to finish its script: Windows ends no child with its
    parent, and there is no job object (decision 54). Ending `powershell.exe` may also
    not recall an operation the host has accepted. The only objects a late step can make
    outside the work directory are the two VMs, whose names reap knows; the settle gives
    a late step time to land and the second read sees it; the reap then exits 1 and the
    record stays (`v1.md:635`). An object later than the settle after a reap that exited
    0 is found by `warden clean`'s sweep by VM name. Both are inferred (U3, U4).
71. **[mine]** The relay VM is created and started in one PowerShell start, and the host
    is not read again between the probe's checks and the service's answer. Reason: the suite
    gives start to `relay-started` a fixed 60 s
    (`CORE/conformance/driver/lifecycle.go:127-129`, `:644`), and the service's share was
    measured at 21 to 27 s. If the timing record shows more than 60 s for one build, the
    first change to try is sending `ensure_network` before the disk and seed work and
    waiting for both; it is not designed now. Two builds at once do not fit by the measured
    numbers; what follows from that is his answer to Q15, in decision 122. The numbers: the
    suite's qualification tier starts two builds together and gives each 60 s from its own
    start to `relay-started` (`lifecycle.go:1147-1164`, `:858-866`, `:643-644`; no flag of
    the suite sets that wait, `cmd/driver-conformance/main.go:45-63`). The service runs one
    `ensure_network` at a time (`DRV/internal/service/server.go:224-241`), so the second
    build's answer comes 42 to 54 s after it asks, leaving 6 to 18 s for its own host read,
    seed, address and relay VM start, the last two also behind the first build under
    `hyperv-network`. Sending `ensure_network` earlier does not help the second build. Smoke
    does not run the case (`main.go:49-50`). The same queue bounds an operator: the
    service's 120 s for `ensure_network` includes the wait for a turn (HVS-27, HVS-28), so
    about four requests started together fit, and a fifth can end in `timeout`; its fix
    therefore says to build again before it names a restart. Inferred, not run: the
    durations of the driver's own starts.
72. **[mine]** No build of this driver holds a durable slot, so teardown, reap and clean
    have none to release. Removing a build's VMs is still what frees a slot or a relay
    address held by a build of the linked copy (`allocate.go:97-110`, `:52-68`).

### The relay boot disk: where the driver finds it

73. **[Jeff]** "Adopt the relay source as vz did": `relaysource.Bundled` with the disk
    role, no relay key listed; the disk is found beside the driver binary; the driver's
    own environment-variable and cache-path lookup goes
    (`CORE/driver/hyperv/buildassets.go:48-63`); the channel stamp check stays the
    driver's.
74. **[mine]** The source is one file: `relaysource.Bundled("", relaysource.File{Role:
    relaysource.RelayDisk, Release: "hyperv-relay-boot.vhdx"})`, with `Source` empty and
    no `Build`. Reason for the name: the directory may also hold `warden.exe` and other
    drivers, so the file carries its driver's name, the form of the Firecracker assets
    (`CORE/driver/relayvm/assets.go:32-35`; qemu's two files there carry no driver
    name). The shape argument is empty, as vz passes it
    (`CORE/driver/vz/driver.go:343-345`).
75. **[mine]** "Beside the driver binary" is the directory of the path the driver was
    started from, as the kit reads it (`CORE/driver/relaysource/relaysource.go:206-209`).
    No link is resolved and no other directory is tried. Three files live there:

    | File | Written by | Read by |
    |---|---|---|
    | `hyperv-relay-boot.vhdx` | the recipe | the driver, then Hyper-V as the parent of each build's relay overlay |
    | `hyperv-relay-boot.link-channel` | the recipe; one line `WARDEN_LINK_CHANNEL=2` | the driver's stamp check |
    | `hyperv-relay-boot.source` | the recipe; one line naming its inputs (decision 86) | the recipe only; the driver never reads it |

    The stamp's path is the disk's stem plus `.link-channel`, today's rule
    (`buildassets.go:68-70`).
76. **[mine]** The driver accepts the relay only when `Origin` is `"bundled"` and the disk
    is a regular file; anything else is the "not beside the driver" refusal. Reason:
    `Bundled` has a second place, core's source tree found by walking up from the
    executable (`relaysource.go:211-215`; `CORE/driver/hostutil.go:132-146`), and with an
    empty `Source` that place resolves to the tree's root directory, which exists
    (`relaysource.go:226-242` stats the path and nothing more). "Beside the driver
    binary" is the decision, so the second place is refused.
77. **[mine]** The stamp check is the driver's own code over the kit's reader:
    `buildlink.ReadStamp` (`CORE/driver/buildlink/buildlink.go:187`) compared with the
    driver's constant `relayBootChannel = 2`. `driver.LauncherStamp` is not used: its
    texts speak of "this warden" (`CORE/driver/hostlink.go:110-124`), and its `Blocks`
    is false when the asset is not found (`hostlink.go:146-148`), where this driver's
    doctor is blocked whenever a build would be refused. The number stays 2: it states
    the disk's boot interface (`buildassets.go:33-38`), which the moved recipe does not
    change.
78. **[mine]** Order in `run`'s probe and in `run`: resolve, `Verify`, the stamp check, the
    visibility check, then use. `Verify` hashes nothing because no relay key is listed
    (`relaysource.go:96-131`); it is called so that a check a later item configures holds
    before the disk is used, vz's reason (`vz/driver.go:348-360`). The disk is used in
    place: each build's relay overlay is a differencing child of it (`buildhost.go:37-40`,
    `relayvm.go:68`). The three refusals (missing, no stamp, wrong stamp) are each
    fixable and raised before any VM, overlay or network request exists; their fix names
    the driver repository's recipe and no release, digest or download (GLOBAL-12,
    `CORE/docs/development/global.md:264-275`).
79. **[mine]** doctor has one row for the disk and reports blocked for each of the three
    states. A missing disk blocks; the row is the driver's own, since the kit's stamp
    row does not block for an asset that was not found.
80. **[mine]** The visibility check of files Hyper-V must open
    (`CORE/driver/hyperv/visible.go:51-62`, called at `driver_windows.go:179`) stays and
    covers the disk beside the binary. Its fix texts lose the variable
    (`visible.go:31-33`); see What a user sees.

### The relay disk recipe, in the driver repository

81. **[Jeff]** "Option 2, moving the scripts and a copy of the init as it should be the
    one controlling that construction." **[Jeff]** The native round's disk "is built from
    the item's worktree by the driver repository's own recipe" (choice 20).
82. **[mine]** The init is copied whole and unchanged at the pin, although it also
    carries the virtio path qemu uses (`CORE/tools/relay-vm/init:1-4`). Reason: the
    first native round then changes one thing, the place the disk is built. From then on
    the copy is this repository's to change. With the pin at `v0.7.0-dev.7` the copy was
    taken again, whole and unchanged, from that tag: this repository had not changed it,
    and core's init gained its three INPUT rules on the upstream interface in that range
    (GUEST-57), with the pin's relay binding its ports at its build-link address alone.
    `recipe_test.go` holds the three rules as core's test does. `DRV/.gitattributes` already checks text
    out with LF, which the relay VM's PID 1 needs.
83. **[Jeff]** Only the construction path of the relay scripts moves (Q7; "The others are
    all reasonable"). **[mine]** The recipe lives in `tools/relay-disk/`. Reason for
    `tools/`: an unattended native session may run a branch's script only as a tracked file
    under the worktree's `tools/` (`LOOP/native/native-run.sh:10-11`, `:121-138`).

    | New file | From (`CORE/`, at the pin) | Change |
    |---|---|---|
    | `make-disk.sh` | `tools/relay-vm/hyperv/refresh-cache.sh` | the entry; writes to `dist/`; new source stamp; fetch by lock; runs on Linux as well |
    | `build-uki.sh` | `tools/relay-vm/hyperv/build.sh` | reads the init from its own directory (`build.sh:97`); refuses when the relay binary is missing and reads no `RELAY_BIN` (decision 93) |
    | `build-vhdx.sh` | `tools/relay-vm/hyperv/build-boot-vhdx.sh` | as moved |
    | `init` | `tools/relay-vm/init` | byte-identical copy |
    | `inputs.lock`, `lock-inputs.sh` | new; replace the lookup in `fetch-cache.ps1:16-46` | decisions 84, 85 |
    | `README.md` | the Hyper-V parts of `tools/relay-vm/README.md` | the boot keys, the seed, how to build, where each file came from and at which core version |

    Not moved: `build-boot-vhdx-native.ps1`, `create-boot-vm.ps1`, `get-vm-thumbnail.ps1`,
    `read-serial-pipe.ps1`, `serial-capture.ps1`, `read-guest-log.ps1`: none is on the
    construction path and no procedure runs them. They stay in core until the removal
    item decides.
84. **[Jeff]** The Alpine inputs are pinned in a tracked lock file, and the recipe stops on
    a 404 or a digest mismatch (Q6; "The others are all reasonable"). **[mine]** The file.
    `inputs.lock` has one line per downloaded input: file name, SHA-256, URL. The nine
    inputs are the ones `build.sh:30-38` requires: the Alpine minirootfs, `linux-virt`,
    `iptables`, `iptables-legacy`, `libxtables`, `libip4tc`, `libip6tc`, `libmnl`,
    `libnftnl`. The Alpine branch (3.21) and minirootfs (3.21.7) are the pin's
    (`fetch-cache.ps1:16-17`). `make-disk.sh` downloads each into `tools/relay-disk/.cache/`
    (untracked) and compares the digest; a file already there with the right digest is not
    fetched again. Reason: the driver repository controls the construction, so what goes
    into the disk is a tracked line with a digest, changed only by a commit. Unlike `go.sum`
    it is not on the profile's security paths (decision 109, Q8): a move of the lock is
    reviewed as any other change is. It is a recipe's input list, not a run-time check and
    not a trust root; an operator who builds from other inputs edits the file (GLOBAL-12).
    This changes today's recipe, which takes the branch's current packages at build time.
85. **[mine]** Staleness is reported, never worked around (the stop itself is Q6's).
    Alpine's `main/` keeps only a package's newest build (`fetch-cache.ps1:7-9`), so a
    locked URL can stop resolving. Then, and on a digest mismatch, `make-disk.sh` stops
    before building anything, with the fix (What a user sees). `lock-inputs.sh` reads the
    branch's `APKINDEX`, downloads the nine files and rewrites `inputs.lock`;
    `lock-inputs.sh --check` exits 1 when the index names a newer build of a locked package
    and changes nothing. Moving the lock is a change like any other. Nothing runs `--check`
    on a schedule in this item, and no download cache is shared between worktrees: a round
    at a head whose lock went stale fails at this step until a commit moves the lock.
86. **[mine]** (said to Jeff with choice 7, not contested) The relay binary packed into the
    disk is built from the pinned core version by `make relay` (decision 17). The source
    stamp is one line: `core=<the module's version of buildwarden/buildwarden>
    recipe=<SHA-256 over build-uki.sh, build-vhdx.sh, init and inputs.lock>`. Reason for
    contents and not a commit: the stamp means the same in a worktree, in CI and in a
    copy without git history. Consequence: any edit to those four files, a comment
    included, makes every existing disk stale. The entry script is not an input, as
    today (`refresh-cache.sh:39-40`).
87. **[mine]** One entry, four modes, two environments.
    - `make-disk.sh`: build if not current, else print `relay boot disk is current
      (<stamp>)` and exit 0. `--check`: exit 1 with the stale reason and the fix,
      changing nothing. `--force`: build regardless. `--tools`: exit 1 naming each
      missing tool, changing nothing. (Today's modes, `refresh-cache.sh:5-7`, `:48-58`,
      plus `--tools`.)
    - In Git Bash on Windows the fetch (curl, sha256sum) and `make relay` run on the
      host, and `build-uki.sh` and `build-vhdx.sh` run in the WSL distribution named by
      `WARDEN_WSL_DISTRO`, default `Ubuntu`, as today (`refresh-cache.sh:27`, `:69-70`).
      The variable keeps its name because the native launcher passes only `WARDEN_*`
      variables (`native-run.sh:106-110`). It is the script's variable; the driver
      binary reads none.
    - On Linux every step runs in the one shell. This is what CI runs.
    - The fetch is rewritten from PowerShell to POSIX shell so one script serves both.
    - Tools where the two build scripts run: `tar`, `gzip`, `cpio` or the rootfs's
      busybox, `objcopy`, the systemd-boot stub, `mformat`, `mmd`, `mcopy`, `mdir`,
      `sgdisk`, `qemu-img` (`build.sh:119-158`, `build-boot-vhdx.sh:28-30`); on Ubuntu
      the packages `binutils`, `systemd-boot-efi`, `mtools`, `gdisk`, `qemu-utils`. No
      step needs elevation or the Hyper-V role (`build-boot-vhdx.sh:2-3`).
88. **[mine]** The output is always the repository's `dist/`, where `make build` writes the
    driver, so the two sit beside each other. There is no output option: putting the
    files elsewhere is a copy, and how an operator without a checkout gets them is the
    install design's. Install order: set both stamps aside, move the new disk into place
    from a temporary name in `dist/`, drop the set-aside stamps, write `.link-channel`,
    write `.source`. A run that stops midway leaves a disk with no stamp, which the driver
    refuses and the recipe rebuilds. No `.prev` copies are kept (today's
    `refresh-cache.sh:73-75`). If the disk is open, the move fails, the stamps set aside
    are put back (`dist/` is left as it was) and the script reports `a build is using
    <path>; run again when no build is running` and exits 1 (inferred, U20; the
    put-back is hyperv-make-disk-refused-keeps-stamps).
89. **[mine]** `make relay-disk` runs `make-disk.sh`; `make relay-disk-check` runs it with
    `--check`. `make build` does not build the disk: the fast gate and the Linux worker
    need no Alpine download and no WSL.
90. **[mine]** Who runs the recipe. Unattended on windows-desktop: yes; it needs Git Bash,
    a WSL distribution with decision 87's packages, Go and network, and no elevation;
    the native session runs it in the item's worktree. That machine already runs the
    script this one is moved from as core's prepare
    (`CORE/docs/development/loop-profile.yaml:18-21`), so the tools are expected to be
    there (inferred, U18). Installing WSL and the packages is the machine owner's setup,
    not a step of a round. CI runs it on ubuntu-24.04 on every pull request (decision
    108).
91. **[Jeff]** "the channel-number check becomes local" (small choice 14). **[mine]** The
    number has two places in one repository: the driver's constant and the line
    `channel="WARDEN_LINK_CHANNEL=2"` in `make-disk.sh`. A Go test reads the script by a
    path inside the repository and asserts what
    `CORE/driver/hyperv/refreshcache_test.go:17-33` asserts: the script names the stamp
    once, in a variable it both writes beside the disk and requires of an existing disk
    before calling it current, and the value is the driver's constant. The assertion
    that the number differs from the kit's `buildlink.Channel` (`:34-38`) is dropped: a
    move of the kit's number on a later pin must not fail a driver test.
92. **[mine]** The text tests of the init and the build script that core keeps in
    `CORE/driver/relayvm/init_test.go` (`:39`, `:93`, `:125`, `:150`, `:181`) are copied
    to `tools/relay-disk/recipe_test.go` and read this repository's copies. Nothing runs
    the scripts in the fast gate.
93. **[mine]** A disk built by core's script, copied beside the new driver under the new
    name with its stamp, is accepted: the stamp states the boot interface, not who built
    the disk, and an operator's own disk is not second-class (GLOBAL-12). The docs state
    it; nothing prevents it. The moved `build-uki.sh` keeps one of today's tolerances,
    stated so it is not silent: a kernel module absent from the package is skipped with
    a line (`build.sh:89-93`; it may be built in). It does not keep the other. Today a
    missing relay binary prints a line and builds a disk that idles, and the binary's
    path can be set with `RELAY_BIN` (`build.sh:102-113`). Here the script exits 1 when
    the relay binary is missing, naming the path and `make relay`, and the path is
    fixed at `tools/relay-disk/.cache/warden-relay`, where `make relay` writes it;
    `RELAY_BIN` is not read. Reason: the scripts that boot such a disk for a test stay
    in core (decision 83), so an idle disk has no user in this repository, and a disk
    with no relay inside must not be built quietly.

### The cache directory, the image store and the image commands

94. **[Jeff]** The new driver keeps its own cache directory and image store, "for example
    %LOCALAPPDATA%\buildwarden\hyperv", with a migration note for core at the removal
    (choice 7). **[mine]** The path is that example: `<os.UserCacheDir()>\buildwarden\hyperv`,
    a sibling of the kit's lock directory. The linked copy's store,
    `%LOCALAPPDATA%\warden\hyperv` (`buildassets.go:23-31`), is never read, written,
    listed or migrated by the new driver.
95. **[Jeff]** "the cache directory becomes a key of the driver's own". **[Jeff]** The key
    is `[driver.hyperv] cache_dir`, an absolute path, with no flag (Q13; "The others are all
    reasonable"). **[mine]** It has no old name and is listed for `run`, `doctor`,
    `image-prepare`, `image-list`, `image-verify` and `clean`. `reap` takes what it needs
    from the state file and `setup` does not touch the cache. Reason for no flag:
    `image-list` and `image-verify` take no flags (`drivercmd.go:54`; `v1.md:841`), and a
    flag on some commands would let a prepare write one store and a list read another.
    warden sends `config_file` to every command (`CORE/cmd/warden/image.go:356-357`), so the
    key reaches all six (read; U21).
96. **[mine]** The value must be an absolute path (Q13); a relative one is a fixable error
    naming the key and the value. An empty string in the file is read as not set; the
    contract leaves that meaning to the driver (`v1.md:1056-1057`). When the key is not set
    and Windows gives no user cache directory, every command that needs the store refuses:
    `cannot find the user's cache directory (<error>)`, fix `set [driver.hyperv] cache_dir`.
    The fallback to a directory under the working directory (`buildassets.go:30`) is not
    moved: nothing compensates silently.
97. **[mine]** The layout is today's, without the relay disk:

    ```
    <cache>\
      images\
        index.json                         the manifest
        layers.json                        the kit's layer-hash cache
        <base file as the URL names it>    a downloaded base, with <file>.sha256 beside it
        prepared\
          <name>-<UTC stamp>.vhdx|.vhd     prepared layers
          work-*\                          one, for the length of a prepare
      prepare-request.json, prepare-result.json, prepare.log     the background refresh's
    ```

    (`evalimage.go:104-117`, `:393-431`; `prepare.go:164-174`; `environment.go:17-22`.)
    Build work directories are not in the cache (decision 28).
98. **[mine]** The manifest keeps its format and file name (`evalimage.go:120-147`,
    `prepare.go:43-56`), written through a temporary file and a rename
    (`evalimage.go:168-181`). The new store starts empty; a manifest from the old store
    is not imported. Reason: the code is moved, not rewritten, and no reader outside the
    driver exists.
99. **[mine]** The package's functions take the cache directory as a value resolved once
    per command from the settings; no function reads the process environment. This is
    also the tests' seam: the twenty test lines that set `WARDEN_HYPERV_CACHE_DIR` today
    each pass `t.TempDir()`. Reason: no test-only global, and the path a user's key
    takes is the one tested.
100. **[mine]** `image-prepare` carries the source rules `cmd/warden` holds today
     (`CORE/cmd/warden/image.go:278-337`): `--source`, else `[driver.hyperv]
     windows_image`, else the base's recorded URL unless `windows_image_update =
     "reuse"`, else the registry default the first time; a failed re-check of an existing
     base only warns. Messages that name an old key (`[vm] windows_image`,
     `evalimage.go:269-270`, `:75-76`) name `[driver.hyperv] windows_image`. `prepare`
     needs no network (`CORE/driver/hyperv/prepare.go:58-59`), so it never asks the
     service; it needs VM rights only.
101. **[mine]** Nothing about the evaluation base or its rules changes; the code is moved.
     Read: the default base is Microsoft's Windows Server 2025 Evaluation image, accepted
     only when the download resolves to a Microsoft host (`evalimage.go:59-70`,
     `:277-282`); the resolved URL, validators and the digest computed while downloading
     are recorded (`evalimage.go:27-33`, `:252-257`); each prepared layer runs on the
     guest's initial grace period, whose end the manifest records
     (`CORE/driver/winguest/freshness.go:12-16`, `:87-99`); a build refuses with less
     than `image_min_grace` left (default 24 hours) and a refresh is due at
     `image_refresh_after` (default 7 days) (`freshness.go:17-20`, `:33-57`). The grace
     clock belongs to a layer, so to a store: the new store's first layer starts its own
     clock at its own prepare. The prepare's limit stays 45 minutes (`prepare.go:36`).
102. **[mine]** The prepare lock stays `hyperv-prepare` for both copies (decision 28), and
     that is also needed: a prepare starts by removing every leftover `warden-prepare-*`
     VM (`reap.go:12`, `:20-33`). The lock may therefore be held by the other copy's
     prepare, whose result lands in the other store, so the message when it is held does
     not promise a result (What a user sees). The command still returns an empty path
     and exits 0 (DRV-26, `v1.md:300-303`). `image-prepare` takes the lock before it
     reads the store and holds it through the fetch of the base and the prepare, so a
     second prepare started during a download gets the same message and downloads
     nothing; a download that fails leaves no `.part`, and the `.sha256` sidecar is
     written only after the base is in place. A build's refresh check that finds the lock
     held starts nothing, as today (`freshness.go:34`).
103. **[mine]** `image-list` prints today's three kinds of line (`base`, `prepared`, each
     `older`; `image.go:476-487`) for the driver's own store on standard output and
     returns the number of lines printed, because the suite holds `count` equal to the
     lines (`CORE/conformance/driver/probes.go:497-505`). An empty store prints nothing
     and returns 0. It changes nothing on the host.
104. **[mine]** Using the old store's base without a second download is allowed and
     stated, not automated: `warden image prepare --driver hyperv --source <path of the
     base in the old store>` registers that file in place (`evalimage.go:220-222`,
     `:507-525`). The file stays the old store's: the linked copy may delete it when it
     replaces its base (`prepare.go:405-430`), and core's `warden clean --cache` removes
     it. The new driver then refuses a build with the existing error naming the missing
     file and the fix `warden image prepare --driver hyperv` (`buildassets.go:168-173`).
     The documented default for a host is a plain `image prepare`.
105. **[mine]** doctor does not create the cache directory or a probe file (DRV-25).
     Today's visibility probe creates both (`CORE/driver/hyperv/visible_windows.go:33-48`).
     So doctor checks where the files that exist really are (the manifest and each disk
     of the active chain, `visible.go:51-62`) and reports `not created yet` for a missing
     directory; `image-prepare` keeps the writing probe before any download
     (`evalimage.go:216-219`, `prepare.go:61-64`). A redirected store that holds nothing
     yet is found by the first prepare, not by doctor (U23).
106. **[mine]** `clean` with `cache: true` (DRV-27) removes the driver's own cache
     directory only when all of this holds: `keep_ids` is empty; no `hyperv-build-*` lock
     is held; the prepare lock is free; and no VM on the host has a disk,
     or a parent of one, under the cache (`DisksInUse`,
     `CORE/driver/hyperv/provision_local_windows.go:312-326`). Otherwise it finishes the
     sweep, removes nothing of the cache, prints the reason, and the result is a fixable
     error. The relay disk is not in the cache and is not removed by `clean`. Reason: a
     build or a prepare in flight boots from the store. How the locks are found: the
     files `hyperv-build-*.lock` in the kit's lock directory are listed
     (`CORE/driver/hostlock.go:33-46`) and each is tried without waiting
     (`driver.TryHostLock`); one that is held, or cannot be tried, keeps the cache and
     is named in the reason. Both copies lock the same names in the same directory
     (decision 28) and cannot be told apart, so a running build of the linked copy
     keeps this driver's cache as well; that is stated in `docs/driver.md`, not worked
     around. The listing is of the lock directory and not of the sweep's builds,
     because a build that has no VM yet, or whose work directory is under another
     tmpdir, is not in the sweep and still boots from the store.
107. **[mine]** A host with both copies. Stated consequences, none compensated for:
     1. An unmodified `warden` prefers a driver file on PATH or beside it over the linked
        copy (`driverlookup.go:263-279`). Once `warden-driver-hyperv.exe` is there,
        `build`, `doctor`, `setup`, the image commands and `clean` with `--driver hyperv`
        all go to the binary and its store; so `warden setup --driver hyperv` makes no
        slots any more, and a host that wants slots for the linked copy has them from an
        earlier setup or not at all.
     2. Two stores: twice the disk space, two grace clocks, two refreshes that exclude
        each other by the shared lock.
     3. Two relay disks: the linked copy reads `%LOCALAPPDATA%\warden\hyperv\relay-boot.vhdx`,
        built by core's script; the new driver reads only the file beside itself.
     4. `warden clean --cache --driver hyperv` through the binary removes both: the
        driver its own cache, and `warden` then `%LOCALAPPDATA%\warden` whole
        (`CORE/cmd/warden/clean.go:98-128`, `:155-157`).
     5. The five dropped variables still steer the linked copy and are not read by the
        new driver.
     6. Each copy deletes only layers and bases of its own manifest, and both skip a disk
        any VM on the host uses (`prepare.go:353-372`). The one cross-store hazard is a
        base registered in place from the other store (decision 104).

### CI, the profile and the documents

108. **[Jeff]** "CI on a pull request: the suite's static tier on windows-2025, plus a
     one-off job recording whether the runner has Hyper-V; smoke runs in the native
     round, not on the pull request" (small choice 11). "CI builds the driver's archive
     on every pull request"; nothing publishes (small choice 16). **[mine]** The jobs in
     `DRV/.github/workflows/ci.yml`, under its hardening rules (`ci.yml:3-9`):
     - `lint`: the same two commands (`ci.yml:36-39`), now with decision 18.
     - `test`: the unchanged matrix (`ci.yml:47-61`); windows-2025 adds the driver's
       Windows-tagged tests.
     - `build` (windows-2025): `make build`; the service's `version`;
       `dist\warden-driver-hyperv.exe describe`; `go version -m` of the embedded
       executor file and of the service; `go test -tags executor
       ./internal/hyperv/executor`, whose tagged test holds that the embedded bytes are
       not empty and that `Version()` is not empty; a step that compares the
       `github.com/buildwarden/buildwarden` `dep` line of `go version -m` of the
       embedded file with `go list -m -f '{{.Version}}'
       github.com/buildwarden/buildwarden` (the test binary cannot be the source of the
       expected value: that package imports nothing of core, so its own build
       information names no buildwarden module); that describe's `version` is not empty; `make
       warden`; `dist\warden.exe driver list --json`, which must name
       `dist\warden-driver-hyperv.exe` as the file found for hyperv; then
       `dist\warden.exe doctor --driver hyperv`, whose exit code is ignored (a hosted
       runner has no service, so doctor is blocked) and whose output must hold the
       `Guest executor` row reading `embedded, buildwarden <the pin>`: a row only the
       driver prints, so warden accepted the describe with the new key and flags
       (DRV-38).
     - `conformance-static` (windows-2025): `make conformance-static`; exit 0.
     - `relay-disk` (ubuntu-24.04): installs decision 87's packages, runs `make
       relay-disk`, checks the three files exist, that `qemu-img info` reads the disk as
       VHDX, and that `make relay-disk-check` exits 0. It then runs `lock-inputs.sh
       --check` as information only: its result is printed and does not fail the job.
       It uploads nothing and does not prove the disk boots.
     - `release-build` (ubuntu, `ci.yml:80-94`) adds `sh .github/scripts/driver-archive.sh
       0.0.0`, the checksum check and `unzip -l`. The script runs `make driver
       VERSION=<version>` and zips `warden-driver-hyperv.exe`, `LICENSE` and
       `docs/driver.md` into `dist/warden-driver-hyperv_<version>_windows_amd64.zip` with
       its `.sha256`. It is separate from the service's script because the two release
       lines are separate (2026-12-11). The archive holds no relay disk and no service:
       it cannot run a build alone, and how the disk reaches an operator is the install
       design's. `release-service.yml` is not touched.
     - `ci-ok` needs `lint`, `test`, `build`, `conformance-static`, `relay-disk`,
       `release-build`.
     - The runner record is its own workflow, `.github/workflows/runner-facts.yml`, on
       `workflow_dispatch` and on a pull request that changes that file, so it runs once
       with this item and then on demand; not one of `ci-ok`'s needs. It prints the
       Hyper-V feature's state, `sc.exe query vmms`, the virtualization fields of
       `Get-ComputerInfo` and what `Get-VMHost` answers, and exits 0. Read-only token,
       pinned actions, a timeout.
109. **[Jeff]** "profile: the driver's command joins surface paths; the driver's code stays
     off security paths; a prepare builds the driver and the pinned warden.exe" (small
     choice 15). **[mine]** The lines of `DRV/loop-profile.yaml`:
     - `triggers.surface: [cmd/warden-hyperv-service/, cmd/warden-driver-hyperv/,
       internal/hyperv/command.go, internal/hyperv/settings.go, docs/]`. **[Jeff]** The
       surface paths list `cmd/warden-driver-hyperv/` plus the command and settings files
       (Q5; "The others are all reasonable"). The reading behind it: with `Command()` and
       the settings table in `internal/hyperv`, as vz has them
       (`CORE/driver/vz/command.go:27-39`), `cmd/warden-driver-hyperv/` holds a five-line
       main, and a change to a flag or key would not raise the surface review by his path
       alone.
     - **[Jeff]** "Init and build scripts" (Q8): `triggers.security` gains the relay disk
       recipe's init and build scripts, not its inputs lock. **[mine]** The exact
       paths, three files and not the directory: `tools/relay-disk/init`,
       `tools/relay-disk/build-uki.sh` and `tools/relay-disk/build-vhdx.sh`. The line
       becomes `security: [internal/service/, cmd/warden-hyperv-service/, specs/,
       .github/, Makefile, .golangci.yml, go.mod, go.sum, loop-profile.yaml,
       tools/relay-disk/init, tools/relay-disk/build-uki.sh,
       tools/relay-disk/build-vhdx.sh]`. Reason for these three: the init installs the
       rules that hold the build VM behind the relay, and the two build scripts decide
       what is assembled into the relay VM's system and how. Not listed:
       `tools/relay-disk/inputs.lock`, on his word; and `make-disk.sh`,
       `lock-inputs.sh`, `README.md` and `recipe_test.go`, by my reading of "build
       scripts" as the two files this design calls the build scripts (decision 87):
       the entry fetches by the lock he left off, calls the two and installs their
       output, and the Makefile that calls it is already a security path. The profile
       itself is a security path, so a later change to this list is his review.
       `internal/hyperv/` is not added, as he said.
     - `native.prepare: {windows-hyperv: [[make, build], [make, warden]]}`. It runs in
       the machine's clone at the trunk (`LOOP/cmd/wf/native.go:27-31`), not in the
       item's worktree: it fetches the pin's modules, warms the build cache and marks
       the host stale when the trunk does not build. A round's binaries and disk are
       built in the item's worktree by the commands `AGENTS.md` names. During this
       item's own round the prepare does not exist yet at the trunk.
     - `native.check` for windows-hyperv gains `[tools/relay-disk/make-disk.sh, --tools]`
       beside `sc.exe query vmms`, so a machine without the tools is found at install.
       `tools/relay-disk/` is not in `unaffected`.
     - `fast_gate`, `platform_gate` and `toolchain_check` do not change.
110. **[mine]** The documents, in the same change (UX-01): `docs/driver.md`, the driver's
     user reference (commands, flags, keys, every message's fix, the cache and its key,
     the three files beside the binary and how to build them, that first use needs
     `image prepare`, decisions 104 and 107, that `teardown_timeout` below 60 s ends a
     teardown in a kill and a reap, that a `.vhdx` cannot boot generation 1);
     `tools/relay-disk/README.md`; `README.md`; and `AGENTS.md` (commands, layout, the
     round's procedure, the name of the check that holds "the service imports nothing of
     the kit"). `docs/service.md` and `specs/` are not changed.

### Validation

111. **[Jeff]** "suite built from the same core pin, make target writes it to dist/ and
     runs it (verdict lines are the record)" (small choice 1). **[Jeff]** "full
     qualification on the first round and before any driver release tag; smoke plus
     affected cases on fix rounds" (small choice 12). **[mine]** Qualification passes
     only at exit 0. Exit 3 (a selected guest not run,
     `CORE/conformance/driver/cmd/driver-conformance/main.go:23-26`) is not a pass: it
     would mean the driver refused its only guest on its own host. No `--skip`. Smoke
     passes only at exit 0 as well, for the same reason. **[Jeff]** The suite's
     two-builds-at-once case is not skipped either, and no suite option is asked for it
     (Q15: "not a suite option and not a skipped case"). **[mine]** When its number is
     over, qualification waits for the service item of decision 122. Reason: it follows
     from no skipped case and exit 0 only; his answer names the remedy and does not say
     what waits.
112. **[mine]** Three targets run the suite, each fixing its flags so a run's flags are a
     tracked line and not typed: `conformance-static` (`--tier static`),
     `conformance-smoke` (`--smoke --guest windows`), `conformance-qualification` (both
     tiers, `--guest windows`, `--exit-script tools/conformance/exited.ps1`). All pass
     `--driver $(DRIVER)`, default `dist/warden-driver-hyperv.exe`, and `--config-file
     $(CONFORMANCE_CONFIG)` when that variable is set. On a host that is not Windows
     each refuses in one line. None builds the driver; `make build` comes first. make
     reports the suite's exit as its own failure; the verdict lines are the record.
113. **[Jeff]** "the Windows exited script is a tracked file in the driver repository,
     proven in the native round, required for qualification" (small choice 13; suite
     sitting, q8). **[mine]** It is `tools/conformance/exited.ps1`:

     ```powershell
     # Ends the environment without completing the build (the suite's exited case).
     Stop-Process -Name warden-io -Force
     Stop-Computer -Force
     Start-Sleep -Seconds 3600
     ```

     It mirrors the suite's Linux script, which kills what would report a completion and
     powers off (`CORE/conformance/driver/lifecycle.go:1351`). Read: the suite stages it
     as `build.ps1` (`CORE/conformance/driver/guests.go:209-214`); the guest's launcher
     powers the VM off once `warden-io` exits (`CORE/driver/winguest/run.go:44-52`); the
     driver sends `exited` when the build VM is off (`buildhost.go:341-359`); the case
     allows 5 minutes (`lifecycle.go:1366-1378`). Unproven until the round (U27). If the
     case fails, qualification fails; the case is not skipped.
114. **[Jeff]** "live tests dropped where a suite or design case covers the same sequence,
     with a list" (small choice 14). **[mine]** The list:

     | Live test (under `CORE/driver/hyperv`) | What it proved | Covered by |
     |---|---|---|
     | `TestLiveCreateRelayVM` (`relayvm_live_windows_test.go:23-80`) | Hyper-V accepts the relay VM's cmdlet sequence | the suite's `sequence` case, and native case 4, which reads the relay VM's adapters and firmware |
     | `TestLiveRelayHostEndToEnd` (`relayhost_live_windows_test.go:23-69`) | boot disk, claim, tunnel, collector and relay VM together | the suite's `sequence` and `success` cases, and native case 4 |
     | `TestLiveDefaultImageResolves` (`evalimage_live_test.go:15-35`) | the default image link resolves to a Microsoft host and a sized VHDX, by one HEAD request | nothing; kept |
     | `TestVMLifecycleSmoke` (`provision_local_windows_test.go:22-45`, build tag `windows && integration`) | a Hyper-V Administrators member can create and remove a VM on the slot switch `warden-dev-0` | native case 4 and the suite's `sequence` and `stop` cases (U8); dropped, since no slot is made any more (decision 36) |

     The third is kept as the one live test, behind the Go build tag `live`, run by `make
     test-live` in a round's preparation. Reason: `image prepare` reaches the link only
     when a download is owed, so a round with a cached base would not check it. The
     gates `WARDEN_HYPERV_LIVE` and `WARDEN_HYPERV_LIVE_FETCH` and the build tag
     `integration` are not moved.
115. **[Jeff]** "Keep service installed": after the first attended pass the new service
     stays installed on windows-desktop beside the earlier one; unattended fix rounds run
     the non-elevated cases; any change under the service's paths forces an attended
     reinstall. **[Jeff]** The driver's image store under
     `%LOCALAPPDATA%\buildwarden\hyperv` stays on windows-desktop between rounds (Q16;
     "The others are all reasonable"). **[mine]** How the two sit with the service
     sitting's q11 ("every change undone by the round's end"): I read them as amending
     q11 for the service and for the store; the record of neither choice mentions q11.
     Every other change a round makes is still undone by its end. What the store's
     staying saves: a first prepare is a download and up to 45 minutes, which a store
     removed each round would spend every round.
116. **[mine]** "A change under the service's paths" is decided by a diff, not a file hash.
     The evidence of an attended install records the head the installed service was
     built at and the installed file's SHA-256. A later round is forced attended when
     `git diff --name-only <that head> <this head>` names anything under
     `internal/service/`, `cmd/warden-hyperv-service/`, `go.mod`, `go.sum` or the
     `Makefile`, a merge of the trunk included. The record does not define "the
     service's paths"; this list is my reading: the service's code, the module files
     that decide what it links, and the file that holds its build recipe
     (`DRV/Makefile:8-14`). The `Makefile` is listed whole because a path cannot tell a
     change to the `service` recipe from one to a driver target; the cost is an attended
     round for any Makefile change. `.github/scripts/release-archive.sh` is not listed:
     no round installs from the archive. The session also checks that the installed
     file's hash equals the recorded one and that `request ping` answers; either failing
     is "could not run", given back with the reason, not a fail. Reason: the service's
     build sets no `-buildvcs=false` (`DRV/Makefile:10-14`), so its bytes are expected to
     differ at every commit (inferred), and a hash comparison would force every round
     attended. Consequence: this item's own change to `go.mod`, `go.sum` and the
     `Makefile` is under those paths, and so is the in-flight install fix if it lands
     on this branch.
117. **[mine]** Every native command is a make target or a binary under `dist\` whose name
     starts with `warden`, and every tracked script a round runs lives under `tools/`.
     Reason: the unattended session's allow list admits `make`, `.scratch/*/dist/warden*`
     and `powershell` (`LOOP/native/settings.native.json`), and the launcher accepts a
     branch's script only under `<worktree>/tools/`. On windows-desktop every passing
     build names the durable network `warden-dev`, because that host has the NAT
     `warden-dev-nat` on 192.168.250.0/24 (`EVID:16`), and a build with no network
     configured is refused there in the probe. In the smoke and qualification tiers the
     suite counts that as not run (exit 3; the lifecycle verdict,
     `CORE/conformance/driver/guests.go:186-204`), so every smoke and qualification run
     on that machine passes `CONFORMANCE_CONFIG=<the session's file>`, a config file the
     session writes in its scratch directory (`[driver.hyperv] network = "warden-dev"`).
     The static tier is different: it accepts the fixable refusal as a pass
     (`guests.go:259-271`) and does not read the config file, so `make
     conformance-static` exits 0 there without it, which is also what CI's
     `conformance-static` job relies on (decisions 25, 108); passing the variable to it
     is harmless and changes nothing. The file also makes
     the suite run the kill case's two config-file variants
     (`CORE/conformance/driver/lifecycle.go:1089-1093`).
118. **[mine]** The first round is attended, because the service is not installed there.
     Its attended block runs in this order: Jeff installs the service in the preparation;
     the cases; then the stopped case; then `uninstall` for the absent case; then `install`
     again, a ping and a smoke run; and the service is left installed. Reason: the timing
     record stays first at the cost of one extra uninstall and install. **[Jeff]** He
     restarts windows-desktop before the first attended pass (Q14; "The others are all
     reasonable"), so the cold host read is cold. **[mine]** On later rounds "cold" is the
     session's first command against Hyper-V. The cold read is doctor's, taken before the
     service and the image exist: a `run` probe stops at its first failing check (decision
     24) and would not reach the host read then.
119. **[mine]** Native case 10 needs a suspended driver process, and Windows has no command
     for it. A tracked script `tools/native/suspend-process.ps1` suspends a process by
     ID. If the builder cannot provide one that works on windows-desktop, the case is
     reported as not run, and the three-way kill rests on the windows-2025 test with a
     real child process. It is never skipped silently.
120. **[Jeff]** The service's own-NAT branch and `setup`'s create branch are recorded
     unknowns this round (Q12; "The others are all reasonable"). **[mine]** Why they are
     not cases: neither can be shown on windows-desktop while `warden-dev-nat` exists
     and the linked copy's builds there use it (`EVID:56`). Their driver side rests on
     tier 0, and they are U15. No attended step removes and restores `warden-dev-nat`,
     and no second host is used. **[mine]** A third recorded unknown, not asked:
     concurrency beyond the suite's two builds and native case 17's eight requests
     (U16).
121. **[mine]** A fix round runs the preparation, `make conformance-smoke
     CONFORMANCE_CONFIG=<the session's file>` (exit 0), native case 4,
     the end-state case, and each case the fix can reach, chosen from the diff and named
     in the evidence with the reason; in doubt the case runs. The timing record reruns
     for a change to the probe, standup, teardown or reap. A fix that needs an attended
     case, or that decision 116 catches, makes the round attended; unattended, the
     session gives the step back with that reason.
122. **[Jeff]** "the timing record stays the first native case; no suite flag asked for
     unless the numbers fail". **[mine]** A number over its limit is a fail recorded with
     all the numbers. His Q15 answer, below, settles the "unless the numbers fail" clause
     for the two-at-once case only. One build alone over the suite's 60 s to
     `relay-started`, after decision 71's reordering has been tried, sends the item to
     Jeff with the numbers, and the remedy is his to choose; this design assumes none.
     **[Jeff]** "Faster service calls" (Q15): if the timing record confirms that the
     suite's two-at-once case misses its 60 s, the remedy is a change in the service
     that shortens its host calls, as its own item with an attended reinstall; not a
     suite option and not a skipped case. **[mine]** How this design carries it:
     - One number is predicted to fail before any round: the second of two builds
       started together (decision 71). The timing record therefore measures two
       simultaneous starts before qualification runs (native case 1(d)). When both are
       inside 60 s, the round goes on and nothing below applies.
     - When the second is over 60 s, case 1(e)'s one `warden clean` still runs, so the
       two builds' objects are off the host, and the round then stops with the numbers,
       as any failed case stops it: qualification is not started, case 21 runs, and the
       service Jeff installed in the preparation stays installed (decision
       115). The round is recorded as a fail, not as "could not run".
     - The remedy is then one separate item in this repository, on the service, filed
       with Jeff from that evidence and not before: his answer is conditional on the
       record, and the prediction is not a measurement. It is not designed here. What
       this design hands to it is the section "Hand-over to the service item".
     - Until that item has merged to the trunk, this item's branch has taken the
       trunk, and Jeff has reinstalled the service in an attended round (decision 116
       forces it: the change is under `internal/service/`), this item has no passing
       native round. Qualification's exit 0 with no skipped case (decision 111) waits
       for it, and with it this item's pull request and everything that waits on the
       standalone driver's native validation (decision 1). The round after the
       reinstall is a full first round: the timing record again, whole, then
       qualification.
     - Nothing in this driver changes to make the case fit: no second path around the
       service, no wait of the suite's read from a flag, no case left out.
     Consequence of "strict" and the cap together, stated: the service runs one
     operation at a time, so a teardown queued behind another build's `ensure_network`
     fits the budget only if the VM step is short, and behind two it does not; the
     build then ends `failed` at teardown with the fix `warden clean --driver hyperv`.
     Native case 16 measures it. Shorter host calls in the service ease this as well;
     the numbers of case 16 go to the service item when there is one, and no other
     remedy for it is designed here.

## How it works

One repository, one pull request to `program/componentization`. Nothing merges in core.

```
make build
  executor: go build (windows/amd64, from the pin) cmd/warden-io
            -> internal/hyperv/executor/warden-io-windows-amd64.exe
  driver:   go build -tags executor -X ...hyperv.Version=<git describe>
            -> dist/warden-driver-hyperv.exe        (one file; executor inside)
  service:  go build -> dist/warden-hyperv-service.exe   (as today)
make warden      -> dist/warden.exe                 (core's cmd/warden at the pin)
make relay-disk  -> dist/hyperv-relay-boot.vhdx, .link-channel, .source
make lint        gofmt, go vet, golangci-lint, module-check.sh

make relay-disk                      (Git Bash on Windows, or Linux)
  stamp = "core=<go.mod's core version> recipe=<sha256 of build-uki.sh, build-vhdx.sh, init, inputs.lock>"
  if the disk exists and .source == stamp and .link-channel == WARDEN_LINK_CHANNEL=2:
      print "current", exit 0          (--check exits 1 when not current, changing nothing)
  for each line of inputs.lock: use .cache/<name> if its digest matches,
      else download and compare; stop on 404 or mismatch
  make relay -> .cache/warden-relay    (linux/amd64, the pinned core's cmd/relay)
  build-uki.sh:  minirootfs + iptables + kernel modules + init + /sbin/relay -> UKI
  build-vhdx.sh: UKI -> FAT32 ESP -> GPT image -> fixed VHDX
      (both in WSL when the shell is Git Bash; directly on Linux)
  remove dist's two stamps; move the VHDX into place; write .link-channel; write .source

probe (run with probe: true; doctor makes the same reads and shows every row)
  network name, if configured, ValidNetwork           else refuse (migration fix)
  --image, if given: .vhd or .vhdx and readable        else refuse
  relay = Bundled("", {disk, "hyperv-relay-boot.vhdx"}).Relay()
      refuse unless found, Origin == "bundled", regular file
      relay.Verify()                                   (hashes nothing: no relay key)
      refuse unless ReadStamp(<stem>.link-channel) == 2
  executor.Bytes()                                     else refuse (built without it)
  cache = [driver.hyperv] cache_dir, else <UserCacheDir>\buildwarden\hyperv, else refuse
  chain = --image, else the store's active prepared layer and its base
      refuse a file Hyper-V cannot see; refuse under image_min_grace
  token elevated or Hyper-V Administrators             else refuse
  ask(ping, 5 s + 2 s)                                 else refuse by the service's state
  one PowerShell start (20 s): hypervisor, module, NATs, candidate NAT, resolvers
      unreadable                                        -> refuse "could not read this host"
      network configured and <network>-nat absent       -> refuse (setup fix)
      none configured and a NAT other than the service's -> refuse (names it)
      none configured, no NAT, a switch buildwarden-hyperv-service-nat -> refuse (remove it)
      the NAT the build would use against the build link -> refuse on overlap
  creates nothing; sends nothing but ping

run
  the probe's checks
  save state {run, build_id, tmp_root}                 (once, before anything is created)
  host lock hyperv-build-<id>                          (held to the end)
  work directory, disks, seeds (executor bytes -> seed\warden-io.exe),
      environment record; start the background refresh when due
  ask(ensure_network{build_id, network only if configured}, 5 s + 165 s)
      refused or unanswered -> one teardown_network unless nothing was touched -> failed
  check the answer: build_switch, nat; nat_prefix against the build link; resolvers
      refused -> one teardown_network -> failed
  host lock hyperv-network
      allocate the relay's address in nat_prefix (host_ip and every relay VM's Notes excluded)
      one start: create the relay VM, adapters by build_switch_id and nat_switch_id,
          read back, Notes, start
  unlock; relay-started; claimed
  build VM: read the build switch by Id (one, Private); attach;
      the segment holds exactly the two VMs; start; environment-started; wait
  teardown (fresh context, 50 s)
      keep: nothing removed, nothing sent; kept = VMs, overlays, work directory,
          switch warden-<id>
      the removal routine:
          one start: both VMs off, removed, read back; read whether a
              switch warden-<id>-nat exists                    (limit 20 s)
              a VM stayed -> recorded by name; go on
              warden-<id>-nat present -> recorded as stayed, never removed; go on
          ask(teardown_network{build_id}, until second 45)      exactly once, always
              removed | absent -> gone
              anything else    -> stayed or not known (names switch warden-<id>, fix)
          settle and second read when a creating start was cut short
          work directories removed only when nothing stayed
      stopped (or the original failed); failed, naming each object, when anything stayed

reap <id>            (50 s)
  no state file -> removed 0; build_id differs -> refuse
  three-way match on one handle -> TerminateProcess -> wait 10 s
  the removal routine, whole: both VM names, one teardown_network (until second 35)
  settle 10 s from the removal start's end; one read of the two VM names
  work directories when nothing stayed
  exit 0 only when all is read gone; removed counts what this reap removed
  no service answering -> VMs removed, then exit 1 fixable (could not look)

clean
  probe: contract, flags and keys only
  one start: list VMs under the two prefixes; read the work directories
  for each build ID not in keep_ids whose host lock is free:
      VMs (one start for all) -> one teardown_network each (5 s + 105 s)
  one settle, one read-back; each clean build's directories; "Removing ..." lines
  anything stayed -> printed, build not counted, work directory kept; exit 1 at the end
  cache: true -> the cache directory, under decision 106's conditions

setup (elevated)
  name required and valid (before the elevation check); --host-ip inside --nat-prefix;
  --nat-prefix against the request's build link (decision 51); then the elevation check
  read: <network>-nat present -> check as the service would, its prefix and host address -> adopt
        absent, another NAT on the host -> refuse
        absent, no NAT -> Internal switch, host address, NAT; read back
  print the NAT, the key to set, slot switches found (not used), whether the service answers
```

Facts the sequence rests on, each read in `DRV/specs/hyperv-service/v3.md`: the service
answers from the host after its changes, never from a constant (HVS-20, `:225-228`);
`ensure_network` is idempotent for an existing Private switch of the name (`:213-216`);
`teardown_network` removes only an unattached Private build switch and never a NAT (HVS-25,
`:285-303`); a second teardown answers `absent` with `ok` (`:295-296`); operations run one
at a time and a wait counts against the operation's limit (HVS-27); a client that leaves
while waiting its turn is dropped without the host being touched (HVS-7, HVS-27).

Limits, and what the driver does inside each:

| Limit | Who holds it | Inside it |
|---|---|---|
| Probe, 30 s | warden (`CORE/cmd/warden/drivercall.go:33-37`) | one read start with its own 20 s limit, so the driver answers with its own fixable error and is not killed |
| Teardown, 60 s unless set | warden (`v1.md:616-618`); the suite (`CORE/conformance/driver/lifecycle.go:687-697`) | the 50 s budget |
| Reap after a kill, 60 s | warden (`drivercall.go:940-941`); the suite gives 120 s (`lifecycle.go:763-764`) | the same 50 s budget, the kill wait inside it |
| Start to `relay-started`, 60 s | the suite (`lifecycle.go:644`) | decision 71; one build: about 30 s is left beside the service's measured 21 to 27 s; the second of two started together: 6 to 18 s beside 42 to 54 s, predicted over; measured first, and when over, qualification waits for the service item (decision 122) |

## What a user sees

### The binary and its commands

- A source build is `make build`: two files in `dist/`. The driver is one file with the
  executor inside. `make pin-core` with no value, or one that is not a tag, prints the
  usage and exits 2. The conformance targets on Linux or macOS refuse in one line.
- `warden-driver-hyperv.exe describe`: name `hyperv`, contract `[1]`, the version (the
  commit until a tag line exists, `dev` when built without `make` or without git),
  vendor `buildwarden`,
  the bug address, the commands of decision 19, the capabilities of decision 20 and the
  settings of decision 21. `--guest-os linux` with this driver is refused by the kit,
  naming the value.
- A driver built with plain `go build` refuses `run` and its probe: `this
  warden-driver-hyperv.exe was built without the guest executor`, fix `build it with 'make
  build' in this driver's source, which embeds warden-io`.
- The five variables of decision 22 do nothing. `warden hyperv service ...` is still
  warden's own command and still manages the earlier service.
- `--slots` is not a flag of this driver's `setup`: `warden setup --driver hyperv --slots
  4` is refused by warden, `unknown flag --slots for driver "hyperv"`. No command of
  this driver makes, reads or uses a slot switch; `setup` names the ones it finds as
  not used.
- Every refusal below is a fixable error: the driver exits 1 with the message and the
  fix. User text in a message is escaped with the kit's `driver.EscapeOutside`
  (`CORE/driver/session.go:770`).

### The service's state (probe, run, doctor; what reap and clean append to the fix is the teardown table's "no service" row)

| State | Message | Fix |
|---|---|---|
| Not registered | `the Hyper-V network service BuildWardenHyperVService is not installed; every Hyper-V build asks it for its network` | `install it from an elevated shell: warden-hyperv-service.exe install` |
| Registered, not running | `BuildWardenHyperVService is installed but not running` | `from an elevated shell: Start-Service BuildWardenHyperVService` |
| Running, the pipe did not open or `ping` was not answered in its wait | `BuildWardenHyperVService is running but did not answer on \\.\pipe\buildwarden-hyperv-service: <the client's message, which carries the host's error>` | `try again: the service may be serving other builds. If your account is not in Hyper-V Administrators, join the group and sign in again. If it repeats with no build running, from an elevated shell: Restart-Service BuildWardenHyperVService; see the Application event log, source BuildWardenHyperVService` |
| State unreadable | `the service does not answer on <pipe>: <error>; its state could not be read: <error>` | the client's fix, which names both install and start (`dial_windows.go:21-22`) |
| The pipe's server is not the service | the client's message; nothing was sent | the client's fix (`dial_windows.go:24-25`) |
| Another protocol | `BuildWardenHyperVService speaks protocol <N>; this driver speaks protocol 3` (`<N>` is the response's integer `version`, HVS-16) | `install the warden-hyperv-service.exe that matches this driver: from an elevated shell, warden-hyperv-service.exe uninstall, then install with that file` |

### ensure_network refused (run)

Message: `the Hyper-V network service refused the network of build <id> (<code>): <the
service's message>`.

| Code | Fix the driver gives | Then |
|---|---|---|
| `nat_unusable`, a network was sent | the service's fix as it is; for every message about `<network>-nat` it is `run warden setup --driver hyperv --network <network> from an elevated shell` (`v3.md:379-380`, `:387-391`) | one teardown_network |
| `nat_unusable`, none was sent | the service's fix as it is (one of three: remove the other NAT or send a name; remove the stray switch; remove the service's own NAT and ask again, `v3.md:381-394`), then the driver's sentence, the same for all three: `; in warden's terms: to send a durable network's name, set [driver.hyperv] network = "<name>" (or pass --network <name>); to ask again, build again` | one teardown_network |
| `ambiguous_name`, `switch_wrong_type` | the service's fix | one teardown_network |
| `too_many_networks` | `remove what dead builds left: warden clean --driver hyperv; a switch that stays is removed with warden-hyperv-service.exe request teardown_network --build-id <the 8 characters after warden- in that switch's name>`; the placeholder is printed as those words, since the switches are other builds' and the driver does not know their IDs | one teardown_network |
| `host_failed` | the service's fix when it has one, else `see the Application event log, source BuildWardenHyperVService, event 10 for build <id>, then build again` | one teardown_network |
| `timeout` | the driver's, replacing the service's: `build again: the service may have been serving other builds; if it repeats with no other build running, restart the service from an elevated shell (Restart-Service BuildWardenHyperVService)` | one teardown_network |
| `internal` | `see the Application event log, source BuildWardenHyperVService; report it at the driver repository's issues` | one teardown_network |
| `version_mismatch` | the reinstall fix of the table above | none |
| `request_too_large`, `bad_request`, `unknown_op`, `invalid_build_id`, `invalid_network` | none: the driver validated what it sent, so this is a driver defect, reported as one with the bug address | none |
| `in_use` | none: it is `teardown_network`'s code and no answer to `ensure_network` (`v3.md:293-300`); reported as a defect | one teardown_network |
| no answer, or an answer that is not protocol 3 | `check the service (Get-Service BuildWardenHyperVService; Application event log), then build again`; for an answer that does not decode, the reinstall fix | one teardown_network |

When the teardown after a failed ensure does not read the switch gone, the message gains
`; the switch warden-<id> may remain` and the fix gains `; then run warden clean --driver
hyperv`. An answer that is not what was asked for: `the service answered with the switch
<build_switch> and the NAT <nat>; this build asked for warden-<id> and <expected NAT>`,
reported as a defect after one teardown_network.

### The driver's own refusals around the network

- Name outside the rule (run, doctor, setup; one text):
  `the durable network name "<name>" is not one the Hyper-V network service takes (1 to 32
  lowercase letters, digits and inner hyphens; not warden-<8 characters> and not
  buildwarden-hyperv-service)`; fix `choose a name that fits. A network made under the old
  name is not renamed: once nothing uses it, from an elevated shell remove it (Remove-NetNat
  -Name "<name>-nat"; Remove-VMSwitch -Name "<name>-nat"), run warden setup --driver hyperv
  --network <new name>, and set [driver.hyperv] network to the new name`.
- Predicted, a network configured: `the durable network <network> has no NAT
  <network>-nat`; fix `run warden setup --driver hyperv --network <network> from an
  elevated shell`.
- Predicted, none configured: `this host already has the NAT <name>, and no durable
  network is configured, so the service's own NAT cannot be made`; fix `if warden setup
  made it, set [driver.hyperv] network = "<its name without -nat>" (or pass --network);
  otherwise remove it from an elevated shell (Remove-NetNat -Name <name>) once nothing
  uses it`.
- Predicted, none configured, no NAT: `the switch buildwarden-hyperv-service-nat exists
  without its NAT, so the service's own NAT cannot be made`; fix `remove it from an
  elevated shell (Remove-VMSwitch -Name buildwarden-hyperv-service-nat)`
  (`v3.md:384-386`).
- The host could not be read: `could not read this host's Hyper-V state: <reason>`; fix
  `run "warden doctor --driver hyperv"`.

### Teardown, reap and clean

- A VM stayed: `the VM warden-build-<id> is still on the host after its removal: <the
  host's text>`; fix `run warden clean --driver hyperv; if it stays, from an elevated
  shell: Remove-VM -Name warden-build-<id> -Force`.
- The switch, by the service's answer:

| Answer | Outcome | Message and fix |
|---|---|---|
| `ok`, `removed` | gone; counted in reap's `removed` | none |
| `ok`, `absent` | gone; not counted | none |
| `in_use`, `not_removed` | stayed | `the switch warden-<id> still has <attached> VM network adapter(s) attached and was not removed`; fix `find them (Get-VMNetworkAdapter -All \| Where-Object SwitchName -eq 'warden-<id>'), remove or disconnect those VMs, then run warden clean --driver hyperv, or warden-hyperv-service.exe request teardown_network --build-id <id>` |
| `ambiguous_name` or `switch_wrong_type`, `not_removed` | stayed | the service's message; the service's fix, then `; then run warden clean --driver hyperv, or warden-hyperv-service.exe request teardown_network --build-id <id>` |
| `host_failed` | stayed, or not known | the service's message, then `; the switch warden-<id> may remain`; fix `see the Application event log, source BuildWardenHyperVService, then run warden clean --driver hyperv, or warden-hyperv-service.exe request teardown_network --build-id <id>` |
| `timeout` | not known | the service's message, then `; the switch warden-<id> may remain`; fix `run warden clean --driver hyperv, or warden-hyperv-service.exe request teardown_network --build-id <id>: the service may have been serving other builds; if it repeats with no build running, restart the service from an elevated shell (Restart-Service BuildWardenHyperVService)` |
| the driver's wait passed (run and reap) | not known | `the service did not say within <n> s whether the switch warden-<id> was removed; it may be serving other builds, and the switch may remain`; fix `run warden clean --driver hyperv, or warden-hyperv-service.exe request teardown_network --build-id <id>` |
| no service, another protocol | could not look | `could not look for the switch warden-<id>: ` and the state's message; the state's fix, then `, then run warden clean --driver hyperv, or warden-hyperv-service.exe request teardown_network --build-id <id>` |

- A late object: `the VM <name> appeared after the build's removal`; fix `run warden clean
  --driver hyperv again`.
- The run process: `cannot end the build's driver, process <n>` or `could not look at
  process <n>`; fix `run warden clean from an elevated shell, or as the user who ran the
  build`.
- A linked-copy leftover (decision 69): `the switch warden-<id>-nat was left by an earlier
  build and is not this driver's to remove`; fix `from an elevated shell: Remove-NetNat
  -Name warden-<id>-nat; Remove-VMSwitch -Name warden-<id>-nat -Force; then run warden
  clean --driver hyperv`. In `warden clean` the build is not counted as removed, keeps
  its work directory and is named in clean's exit-1 error; the clean run after the two
  commands finishes it and counts it. `docs/driver.md` says that this one object of an
  earlier build is not removed by `warden clean`. For a build clean found by its VMs
  alone, the fix ends after the two elevated commands, and the not-cleaned line ends `;
  nothing else of this build remains, and a later warden clean will not find it`.
- A build clean found by its VMs alone, with the switch stayed or not known: its
  not-cleaned line ends `; a later warden clean will not find this build: remove the
  switch with warden-hyperv-service.exe request teardown_network --build-id <id>`.
- How each ends: run's teardown sends `failed` naming each object that stayed, the VMs
  first; reap exits 1 with the same; clean prints it, does not count the build, keeps its
  work directory, goes on to the next build and exits 1 at the end naming each build not
  cleaned, so warden prints that error and not its removed count. clean prints `Removing
  ...` per object on standard error.
- `clean` with the cache: `Removing the cache <dir> (<n> MB)`, or `Keeping the cache
  <dir>: build <id> is running from it` / `an image prepare is running` / `VM <name> uses
  <disk>` and a fixable error.
- A kept build stays until the next `warden clean --driver hyperv`.

### The relay disk

`<dir>` is the driver's directory, `<v>` the version the driver reports. One fix text for
all three: `build it from this driver's source at <v> (buildwarden/buildwarden-driver-hyperv:
tools/relay-disk/make-disk.sh, in Git Bash, needs WSL), then put hyperv-relay-boot.vhdx
and hyperv-relay-boot.link-channel in <dir>`.

- Missing: `the relay boot disk hyperv-relay-boot.vhdx is not beside the driver (looked in
  <dir>)`.
- No stamp: `the relay boot disk <path> has no link-channel stamp (<stamp path>)`.
- Wrong or unreadable stamp: `the relay boot disk <path> holds link channel <n>; this
  driver needs 2` (or the reader's own error for a malformed file).
- Not visible to Hyper-V: today's message, with the fix `move the driver and its relay
  boot disk to a folder outside AppData, or run from a terminal that is not started by a
  packaged app`; for the cache, `set [driver.hyperv] cache_dir to a folder outside AppData
  and prepare again, or run from a terminal that is not started by a packaged app`.

The recipe:

```
relay boot disk is current (<stamp>)
installed dist/hyperv-relay-boot.vhdx (<stamp>)
tools/relay-disk: linux-virt.apk: <url> answers 404 (Alpine keeps only a package's newest build)
  fix: tools/relay-disk/lock-inputs.sh, review the change to inputs.lock, commit it
tools/relay-disk: iptables.apk has SHA-256 <got>, inputs.lock says <want>
  fix: check the mirror; if the input is meant to change, tools/relay-disk/lock-inputs.sh
tools/relay-disk: <url> could not be fetched: <curl's error>
  fix: check the network, then run again
tools/relay-disk: no relay binary at tools/relay-disk/.cache/warden-relay
  fix: make relay
a build is using <path>; run again when no build is running
```

The fetch line is for any failed download that is not a 404 (no network, a 5xx): the
recipe stops the same way and builds nothing.

### doctor

Rows in decision 26's order, in the package's row form (`CORE/driver/hyperv/doctor.go:16-22`):

```
Network service ...................... BuildWardenHyperVService answering, protocol 3, version <service_version>
Earlier service WardenHyperV ......... registered (<state>); not used by this driver. Both can stay installed; ...
Relay boot disk ...................... C:\tools\warden\hyperv-relay-boot.vhdx (link channel 2)
Relay boot disk ...................... BLOCKED: not beside the driver (C:\tools\warden)
    -> build it from this driver's source at <v> (...)
Guest executor ....................... embedded, buildwarden v0.7.0-dev.7
Image cache .......................... C:\Users\ana\AppData\Local\buildwarden\hyperv (default)
Build network ........................ durable network <network>: NAT <network>-nat (<prefix>, host <address>)
Build network ........................ no durable network configured: the service's NAT buildwarden-hyperv-service-nat (<prefix>, host <address>)
Build network ........................ no durable network configured: none yet; the first build's request makes it on 192.168.240.0/20
Build network ........................ BLOCKED: <a predicted refusal>
```

The `Network service` row is BLOCKED with the state's message and fix otherwise. The
wording of the two service rows is settled after the Windows machine shows the states.

### setup

```
Durable network ready.
  NAT (Internal switch, host address, NAT) .... <network>-nat  (<prefix>, host <address>)  [made | already there]
  Not used by this driver, left as they are ... <network>-0, <network>-1, ...          (only when found)
Builds use it once it is configured:
  [driver.hyperv] network = "<network>"   (or --network <network>)
Network service .... BuildWardenHyperVService answering, protocol 3
```

The last line is the state's message and fix when the service does not answer. Refusals,
each with nothing changed: no name (`pass --network <name>`); the name rule;
not elevated (`run it again from a terminal opened with Run as administrator`); `--host-ip
<address> is not inside --nat-prefix <prefix>` (fix `pass --host-ip <an address in that
prefix>`); `--nat-prefix <prefix> overlaps the build link <link>` (fix `pass another --nat-prefix
with a --host-ip inside it, or set [vm] build_link in warden.toml to a /30 outside it`);
`the NAT <network>-nat has the host address <read>, not --host-ip <address>`;
`the NAT
<network>-nat already exists on <prefix>, not --nat-prefix <prefix>` (as today,
`setup.go:170-176`); `<network>-nat` failing a check, in the service's four messages for
it (`v3.md:387-389`); `this host already has the NAT <name>; a host has one NAT in
practice`, fix `use it (--network <its name without -nat>, when warden setup made it), or
once nothing uses it remove it from an elevated shell (Remove-NetNat -Name <name>;
Remove-VMSwitch -Name <name>) and run setup again` (for the service's own NAT, the two
commands the service's uninstall prints, `DRV/docs/service.md:90`, prefixed `once no
build is running`).

### Images

- `image prepare` into `%LOCALAPPDATA%\buildwarden\hyperv`, as today otherwise. When the
  lock is held:

  ```
  An image prepare holds this host's hyperv-prepare lock; nothing was prepared by this command.
  If it is this driver's, its layer becomes the active base when it ends: warden image list --driver hyperv
  ```

- `image list`:

  ```
  hyperv  windows  base     C:\Users\ana\AppData\Local\buildwarden\hyperv\images\<file>.vhdx (UNPINNED)
  hyperv  windows  prepared windows-server-2025-20261216T101500Z.vhdx, 2h5m old, evaluation grace ends 2026-12-26 10:15Z (9.9d left)
  hyperv  windows  older    C:\...\prepared\<older layer>.vhdx (deleted by the next prepare)
  ```

- `--os linux` to `image prepare` is refused, fixable. A relative `cache_dir` is refused
  naming the key and the value. An unreadable manifest is an error naming the file.
- A due refresh prints today's line, naming `<cache>\prepare.log`.
- Images prepared by the linked copy are not seen; one `warden image prepare --driver
  hyperv` is needed on first use.

## Defaults and fallbacks

| Thing | Default | When it cannot be used |
|---|---|---|
| Version | `git describe` through `make`; `dev` without `make` or when git gives nothing | an empty version is never linked |
| Core pin | `v0.7.0-dev.7`; moved only by `make pin-core`, no default value | a `replace`, `exclude` or pseudo-version in the tracked `go.mod` is refused by `make lint`; a workspace is off unless `GOWORK` is passed on make's command line (decision 11) |
| Executor | embedded | refused; no lookup, nothing built at run time |
| Relay disk | beside the driver binary | refused with the recipe's fix; no key, flag, variable or second directory; core's source tree is refused |
| Link channel | 2 | a missing, unreadable or different stamp refuses |
| Network | none: the service's own NAT | a configured network is never replaced by another; its NAT missing is a refusal; a name outside the rule is refused |
| Service | asked by every build | refused with the state's fix; no in-process network, no slot path, no direct read of the switch |
| Cache directory | `<UserCacheDir>\buildwarden\hyperv` | refused naming the key; no other directory is tried |
| `image_refresh_after`, `image_min_grace` | 7 days, 24 hours (the kit's) | - |
| Refresh start | detached, when due | reported on progress; the build goes on with the current base |
| `setup` | prefix `192.168.240.0/20`, host `192.168.240.1`; no default name; no host address derived from a prefix | refused |
| `WARDEN_WSL_DISTRO` (the recipe only) | `Ubuntu` | a missing tool, distribution or input, or a digest that differs, stops the recipe with the fix |
| `DRIVER`, `CONFORMANCE_CONFIG` (make) | `dist/warden-driver-hyperv.exe`; unset | - |

Waits and limits, all constants of the driver, all to be confirmed or changed by the
timing record: `ping` 5 s + 2 s; the host read 20 s; `ensure_network` 5 s + 165 s (the
specification's); the teardown and reap budget 50 s, with the removal start at 20 s and the
service's wait ending at second 45 in run's teardown (35 when a second read is owed) and
at second 35 in reap, which always owes one (decision 65's table); `teardown_network` in
clean 5 s + 105 s; the kill wait 10 s; the settle 10 s; `WaitDelay` 5 s; a prepare 45
minutes. A wait that passes is an outcome that is reported, never a quiet success.

The limit of each PowerShell start (decision 58), first values: the probe's and doctor's
host read 20 s; the removal start 20 s in run's teardown and reap; the second read 10 s
in run's teardown (seconds 35 to 45) and 5 s in reap (40 to 45). Every other start has
one default limit of 60 s: the relay VM's create-and-start, the build VM's attach, read
and start, `setup`'s read and its create, `DisksInUse`, and each of `image-prepare`'s
starts that does not wait on the guest. Clean's three starts (the listing, the removal
and the read-back) span every build of the sweep and have 120 s each. A start of
`image-prepare` that waits on the guest has what is left of the prepare's 45 minutes.
Inside `run` the command's context bounds a start as well; whichever ends first is
reported, naming the step and the limit.

No retry: one `ensure_network` per build; one `teardown_network` per teardown, per reap and
per build in a clean; no second removal after a late object.

`[build] teardown_timeout` below 60 s can end a Hyper-V teardown in a kill and a reap,
since the driver's 50 s is fixed. `docs/driver.md` says so.

Kept from today: the names, locks and Notes of decision 28; what `--keep-vms` leaves; the
base's source rules; the one tolerance of the moved `build-uki.sh`, a kernel module
absent from the package (decision 93).

## Security

What this code must do:

- Send nothing to a pipe whose server is not the registered service's process, and open
  the pipe only with the mask and impersonation level the specification gives. Both are
  the unchanged client's (HVS-4, HVS-5; `dial_windows.go:49-82`). Nothing under
  `internal/service/`, `cmd/warden-hyperv-service/` or `specs/` changes.
- Send two values only: the build ID warden gave, checked with `protocol.ValidBuildID`
  before use, and the configured network name, checked with `protocol.ValidNetwork`. No
  path, address or script text is sent.
- Use from an answer only strings that matched their patterns, and act on codes, booleans
  and integers only, never on `message` (HVS-17). Text from the service is cleaned before
  it is printed.
- Attach by the Ids the service read back, and read back what was attached. Before the
  build VM starts, read that its segment is one Private switch holding exactly the relay
  VM and the build VM: the relay being the build VM's only peer is the build-link
  guarantee, and HVS-26 puts later attachment outside the service's lock. A switch Id
  that is gone fails the build.
- Hold no code that makes or removes a switch or NAT, other than `setup`'s, which runs
  only on an elevated token the operator opened and only for decision 49's three objects.
- Put no string from a request, a state file, the service or the host into a script.
  Scripts take only names derived from a validated build ID, a network name that matched
  its pattern, switch Ids that matched the GUID pattern, and `setup`'s prefix and address
  after they were parsed and written again in canonical form.
- End a process only through the three-way match on one handle (decisions 54 to 56), so
  a reused ID is never ended; the match is made whatever token runs the command.
- reap and clean ask for removal of `warden-<id>` only for a build ID that is theirs: the
  one reap was given, or one found by VM name or work directory whose host lock is free
  and which is not in `keep_ids`. The service removes nothing with a VM attached. The
  sweep's scope is as decided on 2026-12-11 and unchanged.
- Start `powershell.exe` and the refresh's child by full path: the system directory's
  PowerShell, and the file `os.Executable` names, with no search. The refresh's request
  is written by the driver into its own cache.
- Read no environment variable for the choice of disk, store, image or pipe.

The driver's token needs no more than Hyper-V Administrators for everything but `setup`
(inferred, U8).

The relay disk is the relay VM's whole system: its init installs the rules that hold the
build VM behind the relay (`CORE/tools/relay-vm/init:1-4`, `:17-19`). The driver
reads the disk only from its own directory, and that directory's permissions are the
operator's, as for the driver binary itself. The driver adds no check of the disk beyond
the channel stamp, which is an interface version, not an integrity check: nothing is
verified unless the operator configures it (GLOBAL-12), and `Verify` is called and hashes
nothing. Hyper-V opens the disk as a read-only parent; nothing per build is in it.
`inputs.lock` makes the recipe's downloads a tracked list with digests; it is a statement
about the recipe's inputs, not a trust anchor.

Which of the recipe's files raise the security review, by the profile (decision 109, his
answer to Q8, "Init and build scripts"): `tools/relay-disk/init`,
`tools/relay-disk/build-uki.sh` and `tools/relay-disk/build-vhdx.sh`. A change to any of
the three is a security-path change. `tools/relay-disk/inputs.lock` is not on the
security paths, on his word; nor are `make-disk.sh`, `lock-inputs.sh`, the README and
the recipe's test, by the reading in decision 109. A change to those is reviewed as any
other change. The `Makefile`, `go.mod` and `go.sum`, which fix the relay binary packed
into the disk, were security paths already.

The executor bytes that go into a guest are fixed at the driver's build and hashed into
each build's environment as today (`CORE/driver/hyperv/environment.go:26`). Every pinned
program's module checksums are in the reviewed `go.sum`. The service's independence from
the kit is checked on source and on the built binary (decision 18).

The cache directory holds disks that builds boot. It is the invoking user's directory by
default; a `cache_dir` elsewhere is the operator's choice and its permissions are theirs.
The driver changes no permissions.

New CI steps keep `ci.yml`'s hardening: no secret, read-only token, pinned actions,
nothing published.

## Tests

### Tier 0 (`make test`, Linux and windows-2025)

Fakes: the driver's provisioner interface over an in-memory host; a fake service on an
in-memory connection that speaks protocol 3 through `protocol`'s own encoder and records
every request; the PowerShell runner replaced by one that records each start; a process
table; a clock. The executor is passed in as a value (decision 14): tests of `run` pass
fixed bytes, and the stub is used only where its refusal is the subject.

Module and build:
- `executor.Bytes` without the tag returns the fixable error of decision 14; the seed
  stager writes exactly the bytes it is given; `Preflight` refuses when the executor
  value fails. `Version()` is tested over a small binary the test builds. The tagged
  half (`embedded.go`) is compiled and tested in CI's `build` job (decision 108), not
  in `make test`; the embedded executor's version is compared with the pin there, by
  `go version -m` against `go list -m`, and by doctor's row.
- describe's `version` is not empty, with and without a linked value.
- `module-check.sh` has a shell test beside it, as `release-tag_test.sh` has: a `go.mod`
  with a `replace`, one with an `exclude`, one with a pseudo-version, one that `go mod
  tidy -diff` would change, and a module list with an extra module each give a refusal
  that names it. `service-deps.sh` has the same kind of test: a `go version -m` listing
  with a third module is refused by name. `pin-core` refuses an empty value, `latest` and a
  pseudo-version.

Commands:
- describe: `Command().Description()` equals a tracked JSON file, so a change to
  commands, capabilities, flags or keys is a diff in review.
- settings: every flag is outside `drivercmd.ReservedFlags`; every key is under
  `driver.hyperv.` or a listed common key; the old names are exactly the five.
- no environment: a source test finds no `os.Getenv`, `os.LookupEnv` or `os.Environ` read
  in the driver's packages outside the refresh's child environment; no `exec.Command(`.
- name rule: a table of names through run's probe, doctor and setup: the same fixable
  error from all three, zero host reads, and setup's before its elevation check.
- probe: one case per branch of decisions 24, 25 and 45, each a `*driver.FixableError`:
  PowerShell not started, no marker, unparsable output, limit, no module, no hypervisor,
  each service state, other NAT with no network, the service's switch without its NAT,
  named NAT missing, link overlap, no
  relay disk, stub executor. Exactly one start in `Preflight` and one in `Run` before
  the service is asked; only `ping` is recorded; nothing is created. The NAT function is
  run against HVS-22's cases.
- doctor: tracked output per host state with the `blocked` result: the service in each
  state, `WardenHyperV` registered and not, relay disk in each of its three states, the
  stub, cache not created, unreadable manifest.
- generation: `.vhd` 1, `.vhdx` 2, other fixable; no path takes a Linux guest.
- refresh: the request written decodes as the kit's `Request` with `os` set and the run's
  config file; the start function is replaced (`freshness.go:50-51`) and records the
  path, the argument and the environment; a failed start is on progress and the build
  continues.

Network:
- request shape: no `network` member when none is configured; the configured name when
  one is; never `warden-dev` by default; the build ID as given.
- the mapping: for every code in `protocol.Codes` and each operation, the error, that the
  message carries the service's text cleaned, the fix, and whether a teardown follows;
  the test fails on a code with no row.
- the answer's checks: wrong `build_switch`; wrong `nat`; a prefix overlapping the build
  link; a resolver refusal: each fails the build with exactly one `teardown_network`.
  The six codes of HVS-12 (`version_mismatch` among them) and a failed dial record none.
- order: `ensure_network` is recorded after the state file is saved and before the
  `hyperv-network` lock; the allocation uses the answer's prefix and host address.
- attachment: the scripts carry the two Ids; a read-back Id that differs, a switch that
  is not Private and a third adapter each fail the build before the build VM starts.
- setup: rendered-script tests as `CORE/driver/hyperv/setup_nat_test.go` for adopt,
  refuse and create; no script creates, changes or removes a slot or a build switch, and
  the read lists `<network>-<i>` so the tracked output line names the slots found; name
  required; `--host-ip` outside `--nat-prefix` refused with zero reads; a `--nat-prefix`
  overlapping the request's build link refused with zero reads, before the elevation
  check, for a link sent and for the default link; `--slots=4` in a direct request's
  `args` refused by the kit, fixable, naming the flag; an adopted NAT
  whose host address differs from `--host-ip` refused; refused on a non-elevated fake
  token.
- imports: the driver's packages import `internal/service/client` and `protocol` and not
  `internal/service`.

Lifecycle:
- the three-way table: all match (killed, counted); another creation time; another image;
  not found; access denied matching and not matching; killed and not gone after the wait.
- the state file is saved before the first call that creates anything (the test fails
  if the fake host, the lock or the work directory was touched first); a failed save
  refuses.
- the removal routine: a VM stays (one request still recorded, both objects named,
  directory kept); a switch `warden-<id>-nat` in the fake host (reported with its
  commands, named last, build not counted, directory kept; for a build found by its VMs
  alone, the fix without `then run warden clean` and the "nothing else remains" line);
  clean passing two builds makes one removal start and one read-back start; `removed` and
  `absent` give `stopped`; each other row of the teardown table gives `failed` with its
  text; never two requests; a late VM at the second read; the directory kept unless all
  passed.
- the budget: against a fake service that never answers, run's teardown and reap return
  inside 50 s on the fake clock with the wait-passed message; a context ended during
  `ensure_network` closes the connection and reaches teardown.
- keep: no request recorded; the kept list names the switch.
- reap: with a state file it always makes the removal start, one request, the settle and
  the second read, also for a build that ended cleanly; a second reap removes 0;
  no state file; wrong `build_id`; `removed` for `removed` against `absent`; no service:
  VMs removed, then the fixable error.
- clean: `keep_ids` and a held lock skipped; a lock that cannot be checked is reported
  and the build not counted; a listing failure is exit 1; a build found by VMs alone
  whose switch is not known prints the "will not find" line; one build not
  cleaned does not stop the others and ends exit 1; the wait used is the specification's;
  VMs with no state file are removed; `cache: true` removed and adding 1 to `removed`, and kept, adding
  nothing, for each of decision 106's reasons, a held `hyperv-build-*` lock of a build
  the sweep did not list among them.
- on windows-2025 only: the real process code against a child the test starts (match and
  kill; a changed creation time; an exited process with a handle still open is gone).

Relay disk and stores:
- the lookup, through a function that takes the `RelaySource`: found and bundled; not
  found; origin not `bundled`; not a regular file; the stamp 2, 1, missing, malformed.
- the cache directory: default, key, relative value, empty value, no user cache
  directory.
- the store's moved tests with the directory passed in: manifest load, save and corrupt;
  fetch rules; local registration; prepare bookkeeping; retiring; freshness with a fixed
  clock. The tests of the dropped overrides themselves are removed
  (`setup_link_test.go:45`, `:65`, `:78`; `buildassets_test.go:23-24`, `:62`, `:71-73`,
  `:80-96`; `evalimage_test.go:256-257`); `TestMain`'s source-tree lookup
  (`main_test.go:17-37`) is not moved.
- `image-prepare`'s source rules (the table of `CORE/cmd/warden/image_hyperv_test.go`);
  `image-list`'s lines and `count` for an empty store, a base only, an active layer, an
  older layer; `--os linux` refused; a prepare whose own VM stays after its removal
  prints the warning and records the layer (decision 68).
- decision 91's channel test and decision 92's recipe tests; `inputs.lock` has nine
  lines, exactly the names `build-uki.sh` requires, each digest 64 lowercase hex digits,
  each URL under the pinned Alpine branch.
- the recipe, by a shell test beside it that runs `make-disk.sh` with no network against
  a prepared `.cache`: a file with a wrong digest stops it with the mismatch line and
  nothing built; a stale `.source` makes `--check` exit 1 with nothing changed; a disk
  with no stamp is rebuilt; `build-uki.sh` with no relay binary exits 1 naming the path.
  The same test puts a stub `curl` first on PATH: answering 404 for one locked URL, it
  stops `make-disk.sh` with the 404 line and nothing built (Q6); failing otherwise, with
  the "could not be fetched" line; serving a fixture `APKINDEX` and nine fixture files,
  `lock-inputs.sh` rewrites `inputs.lock` to the expected nine lines, and with an index
  that names a newer build `lock-inputs.sh --check` exits 1 and changes nothing. One
  thing has no test, said plainly: the install order failing midway, which needs a
  failure injected between two moves. Its stated consequence, a disk with no stamp, is
  the "rebuilt" case above. Against the real mirror, only the positive path is run, by
  CI's `relay-disk` job and native case 5.

`make lint`, and `GOOS=windows make lint`.

### CI

Decision 108. The first run is also the proof that the tag resolves through the module
proxy. `conformance-static` passes on a runner read as having no usable Hyper-V only
because the driver's probe errors are fixable (U28): the probe of `run` for `windows`
ends 0 or 1 fixable; `image-list` exits 0 with `count` equal to its lines; doctor creates
nothing under the suite's tmp; `attach` and `ext` exit 3.

### Native, host `windows-hyperv` (windows-desktop)

"Jeff" is his elevated shell; "session" is the native session, non-elevated, a member of
Hyper-V Administrators. **A** marks a case that needs Jeff; **U** one an unattended
session can run once the service is installed. The session records every command, exit
code and line of evidence; no other build runs on the machine during a round.

Preparation, in the item's worktree at the pushed head:

1. `make test`, `make build`, `make warden`. Then `dist\warden.exe driver list`: hyperv
   is found as the file in the worktree's `dist`, with the linked copy shadowed; any
   other path (a driver on PATH) ends the preparation as "could not run".
2. The cold host read, before any other command touches Hyper-V or WSL: the session's
   first `dist\warden.exe doctor --driver hyperv`, timed. doctor makes the one host
   read whatever fails, where a `run` probe would stop at the missing image or service.
   On the first attended pass this follows Jeff's restart of the machine (decision
   118).
3. `make conformance`, `make relay-disk`. The SHA-256 of each file in `dist\` is
   recorded. No binary of another branch, clone or release is used.
4. The host record, changing nothing: `sc.exe qc` and `Get-Service` for `WardenHyperV` and
   `BuildWardenHyperVService`, `Get-NetNat`, `Get-VMSwitch` and `Get-VM` with Ids, the
   `BuildWarden` directory under Program Files, both store directories.
5. The service. First attended pass: Jeff runs `dist\warden-hyperv-service.exe install`,
   and the evidence records the head and the installed file's hash. Later rounds:
   decision 116. The session then runs `request ping`; on an unattended round that
   ping, from the session's own token after whatever restarts came between rounds, is
   what settles U29, and a ping that fails is "could not run" with the service's state.
6. `make test-live`.
7. The image: `dist\warden.exe image list --driver hyperv`. With no usable image in the
   driver's store, or an active layer 6 days old or older (mine: a refresh comes due at
   7 days, and a round must not start one by itself), `dist\warden.exe image prepare
   --driver hyperv` runs first; when it runs, the download's size and the durations are
   recorded (U22). The store is the user's default store, and it stays between rounds
   (decision 115).
8. The session's config file (decision 117), used by every build and suite run below
   unless a case says otherwise.

Cases, in order. A case that fails ends the round there, and case 21 still runs. When
the round ends inside case 19 or 20, the service is first put back: Jeff runs
`Start-Service BuildWardenHyperVService`, or `install` (the head and hash recorded), the
session runs `request ping`, and then case 21.

1. **Timing record (U; the restart before the cold read is A on the first pass).** (a)
   The cold read is preparation step 2's doctor, against the read's 20 s. A warm `run`
   probe is read from (b)'s stamped output, start to the build's first progress line,
   an upper bound, against 30 s. The number of PowerShell starts is not observed here;
   tier 0 holds it at one. (b)
   `dist\warden.exe build --driver hyperv --network warden-dev --verbose` of a
   one-line script, each output line stamped: start to `relay-started` against 60 s; stop
   to `stopped` against 50 and 60 s; each PowerShell start; `ensure_network` and
   `teardown_network` as the driver waits for them, with the service's share from its
   event log; the `teardown_network` here removes a switch, so its duration is U30's
   number. (c) The same build with the driver ended by `Stop-Process -Force`: the kill
   to the end of warden's reap, against 50 and 60 s, with the kill wait, the removal
   start, the service's wait and the read start each timed. (d) Two builds started
   together: each one's start to `relay-started` against 60 s, with each build's
   `ensure_network` as the driver waited for it and the service's two event-10 records
   (decisions 71, 122). (e) One `warden clean`. When the second build of (d) is over,
   the round stops after (e) with the numbers, a fail: qualification is not started,
   case 21 runs, the service stays installed, and the evidence is what the service
   item is filed from (decision 122). (U1, U30, U31)
2. **What was built (U).** `go version -m dist\warden.exe` shows `mod
   github.com/buildwarden/buildwarden v0.7.0-dev.7` with no `=>` line, and `warden
   version` the pinned version; `dist\warden-driver-hyperv.exe describe` reports the
   worktree's `git describe` value; doctor's executor row reads
   `embedded, buildwarden v0.7.0-dev.7`. (U2, U21)
3. **Qualification (U).** Not started when case 1(d) was over its limit; it then waits
   for the service item and the attended reinstall (decision 122). No case of it is
   skipped and no suite option is passed for the two-at-once wait. `make
   conformance-qualification CONFORMANCE_CONFIG=<the session's file>`: every case `ok`, the verdict line for windows is pass, exit 0. Then
   `Get-VM` and `Get-VMSwitch` show nothing of a build beyond the host record. Flags and
   wall time recorded. (U26, U27)
4. **A build through the unmodified pinned warden (U; DRV-6).** `warden build --driver
   hyperv --network warden-dev` of a script that sleeps two minutes, to its end; `warden
   inspect` verifies the ledger, whose vm-disk-chain payload names the prepared layer's
   `prepared_by` as `warden <the driver's version>` (decision 12). During the build: the relay VM has two adapters and Secure Boot off; the
   session runs `dist\warden-hyperv-service.exe request ensure_network --build-id <id>
   --network warden-dev`, which finds the build's network and answers its two Ids
   (`v3.md:213-216`), and each VM adapter's `SwitchId` from `Get-VMNetworkAdapter`
   equals the Id for its switch; the relay overlay's parent is the disk in `dist\`
   (U17); the SHA-256 of `seed\warden-io.exe` in the build's live work directory equals
   that of the embedded file. The Application log shows event 10 for the build's one
   `ensure_network`, the session's one, and one `teardown_network`. After it: no switch
   `warden-<id>`; `warden-dev-nat` unchanged.
5. **The relay disk (U).** In the worktree: `make-disk.sh --tools` exits 0; `--check`
   exits 0; a second `make relay-disk` prints `current`; durations recorded. Rename the
   disk away: doctor shows the BLOCKED row, a build is refused with the text, no VM of
   the build exists. Write `WARDEN_LINK_CHANNEL=1` into the stamp: refused naming 1 and
   2. Delete the stamp: refused naming its path. `make-disk.sh --force` restores it.
   (U18, U19)
6. **Network configured or not (U).** With none configured: the build is refused in the
   probe, naming `warden-dev-nat`, the Application log shows no event 10, `Get-VMSwitch`
   unchanged. With the key in a config file: a passing build. With a network whose NAT
   does not exist: refused, pointing at `setup`, nothing created.
7. **Name rule (U).** `Warden_Dev` given to `build`, `doctor` and `setup` by the session:
   one text from all three; `Get-VMSwitch` and `Get-NetNat` equal before and after.
8. **The store and its key (U).** `index.json` is under `%LOCALAPPDATA%\buildwarden\hyperv\images`;
   a listing of `%LOCALAPPDATA%\warden\hyperv` before and after is identical. `image
   list` prints the base and the prepared line with a grace end about 10 days ahead;
   `image verify` reports the layers checked and no drift. A config file with `cache_dir`
   set to an empty scratch directory: doctor names it, `image list` prints nothing and
   exits 0; with a relative value: refused naming the key; `WARDEN_HYPERV_CACHE_DIR` set
   to another folder changes nothing. `image_min_grace = "11d"`: the build is refused
   with the grace error and nothing is created. The session starts `image prepare
   --force` on purpose and, while it holds the lock, runs a second `image prepare`,
   which prints the two lines and exits 0; the first is left to finish. (U23, U24)
9. **Kill mid-creation, then reap (U).** Each step records the process list (id, parent,
   creation time, command line, for `warden*` and `powershell`) before and after, and
   reads `Get-VM`, `Get-VMSwitch` and the work directory at once and 60 s later. (a) The
   driver ended with `taskkill /F` while its PowerShell child creates the relay VM, and
   again during the build VM's: whether the child lived on and how many seconds after
   the kill the VM appeared; then the reap: exit 0 with nothing left, or exit 1 naming
   the late object and a second reap exit 0. (b) `warden.exe` ended at the same points:
   the driver ends by itself and nothing is left. (c) A stop sent during a creating
   start: whether the object still appears after `powershell.exe` was ended. (d) A
   second reap removes 0. (U3, U4, U5)
10. **A run that cannot tear down (U).** The driver suspended with
    `tools/native/suspend-process.ps1`, then warden ended: `warden clean --driver hyperv`
    kills the run on the three-way match and nothing is left. Then a reap ended as soon
    as its process appears mid-removal, and a second and a third reap: exit 0 only with
    nothing left. (U6, U7)
11. **Strict leftover reporting (U).** A build with a sleeping script; the session attaches
    a diskless VM of another name (`New-VM -NoVHD`, as `EVID:60-64`) to `warden-<id>`,
    then stops the build. Run's teardown ends `failed` naming `warden-<id>` with the
    `in_use` text and count, and warden exits non-zero showing it. `warden clean`: the
    build is not counted, its work directory is still there, the exit is non-zero. The
    session removes its VM; `warden clean` removes the build, exit 0; again, 0. A VM
    that cannot be removed has no native case; it rests on tier 0.
12. **Clean (U).** `warden build --keep-vms`: the VMs and the switch stay and are listed;
    during it `make-disk.sh --force` either fails at the install step with its line or
    succeeds, recorded (U20). `warden clean --driver hyperv` removes VMs, switch and work
    directory with `Removing ...` lines; again, 0. Two diskless VMs the session names
    `warden-build-<id>` and `warden-relay-<id>` with a fresh ID and no state file: clean
    removes both. Then the driver's `clean` called directly with `cache: true` and a
    config whose `cache_dir` is a scratch store holding a copied manifest: the
    directory is removed and the result's `removed` is 1 (decision 67; no build is left
    to sweep by then). Not through `warden clean --cache`, which on this machine would also remove
    the linked copy's store.
13. **The detached refresh (U).** With `image_refresh_after` set short in the session's
    config: the progress line, the request file's content, the child alive with no living
    parent after the driver and warden have ended, the build on the old base; when it
    ends, the result file holds the new layer's path and `image list` shows it active.
    (U25)
14. **Commands (U).** `doctor`, `image list`, `image verify` through `dist\warden.exe`:
    each exits 0; doctor shows the service row, the build network row for `warden-dev`
    and the `WardenHyperV` row, whose wording is settled from this output; `image list`
    and `image verify` are read beside the linked copy's output for its own store.
15. **Reap across tokens (A).** A build Jeff runs elevated, killed, reaped by the session:
    the reap succeeds or gives the access-denied message. (U7)
16. **Builds at once (U).** Two builds at once on `warden-dev`: two switches, two relay
    addresses, both ledgers verified. Then two builds stopped while a third starts: each
    teardown's time against the budget, and what a teardown that ran out reports.
17. **Requests at once (U; recorded, judged only on the end state).** Eight
    `warden-hyperv-service.exe request` calls started together on `warden-dev`, four
    `ensure_network` for fresh IDs and four `teardown_network` for IDs ensured just
    before; each call's start, end and answer. Then every ID is torn down and
    `Get-VMSwitch` equals the host record.
18. **Elevated, and both services side by side (A).** Jeff, elevated: `sc.exe qc` shows
    both registered; one build through the new driver passes and the event log shows it
    asked the service (U13). `setup --network warden-dev --nat-prefix 192.168.250.0/24
    --host-ip 192.168.250.1` adopts and changes nothing (reads before and after equal);
    the same without `--host-ip`: refused, the address not inside the prefix; without
    `--nat-prefix` and `--host-ip`: refused on the prefix; `--network other`: refused naming `warden-dev-nat`; without
    `--network`, run with no config file in effect (from an empty scratch directory, so
    neither `[driver.hyperv] network` nor its old name `vm.network` supplies a name):
    refused with the fix `pass --network <name>`; `dist\warden.exe setup --driver hyperv
    --network warden-dev --slots 4`: refused by warden, `unknown flag --slots for driver
    "hyperv"`, the text recorded (U9). The session, non-elevated: `setup` refused. Then, recorded and
    not judged: one build through the linked copy (a copy of `dist\warden.exe` alone in
    a scratch directory, no driver beside it or on PATH), and what `warden clean`
    through the new driver then reports. (U14)
19. **Service stopped (A).** First the pending reap is made: the session starts a build
    with a sleeping script and, at `environment-started`, ends `warden.exe` and the
    driver together (`Stop-Process -Force` on both IDs in one command), so that no reap
    runs. Jeff: `Stop-Service BuildWardenHyperVService`. Session: a probe answers inside
    30 s; a build is refused naming the stopped service and how to start it; doctor's
    row says so; nothing created. Then `warden clean --driver hyperv`: the dead build's
    reap removes the VMs and exits 1, could not look, naming the switch and both
    commands. Jeff: `Start-Service`; `warden clean` removes the rest.
20. **No service installed (A).** Jeff: `uninstall`. Session: a build and doctor are
    refused with the "not installed" row; `Get-VMSwitch` and the lock directory
    unchanged. Jeff: `install`; the session runs `request ping` and `make
    conformance-smoke CONFORMANCE_CONFIG=<the session's file>` (exit 0); the evidence
    records the head and the hash. The service stays installed. A protocol mismatch has
    no native case; it rests on tier 0.
21. **End state (U).** The host record's reads again, with `Get-VM` for
    `warden-prepare-*` and a listing of the driver's store: equal, except
    `BuildWardenHyperVService` installed and the driver's store, whose active layer may
    be newer (case 8's and case 13's prepares). No prepare VM is left and no prepare is
    running. Anything else left is removed by Id by whoever made it, and recorded.

### Unknowns until the native round or CI

- U1. Every duration of the driver: the cold host read, which is doctor's, against 20
  and 30 s; start to
  `relay-started` against 60 s; teardown and the reap after a kill against 50 s. The only
  measured numbers are the service's own (`EVID:123-125`).
- U2. Whether core builds as a module at the tag on windows-desktop and through the
  module proxy (`cmd/warden`, `cmd/warden-io`, `cmd/relay`, the suite); whether `make` on
  that machine runs these recipes as written; whether `git describe` gives the same value
  under the session's shell; whether the executor built on Windows is byte-identical to
  CI's.
- U3. Whether a PowerShell child outlives its killed parent and finishes, and how late
  its VM appears; whether 10 s of settle is enough.
- U4. Whether ending `powershell.exe` stops a VM creation the host has accepted; what
  `Remove-VM` does to a VM a still-running creating script is changing.
- U5. That `Get-VM` no longer lists a VM once `Remove-VM` returns; how soon its disks and
  the work directory can be deleted; whether `teardown_network` sent straight after the
  read-back can still see an adapter (which under no-retry fails the teardown).
- U6. That the host lock of a killed driver is free by the time its exit is seen (the
  kit's lock is `LockFileEx`, `CORE/driver/hostlock_windows.go:12-19`; inferred).
- U7. Whether a process can be suspended on windows-desktop for case 10; whether reap can
  read and end a run that is elevated when the reap is not.
- U8. Which VM steps a non-elevated member of Hyper-V Administrators can do: connect an
  adapter by switch Id and read it back when two switches hold one name; read every
  adapter on a switch; `New-VHD -Differencing`, `Set-VMComPort`, `Add-VMDvdDrive`,
  `Set-VMFirmware`, `Start-VM`; remove VMs made by an elevated build.
- U9. The exact text warden prints on Windows for `--slots` (the refusal itself is read,
  decision 49).
- U10. What a closed connection leaves when the cap passes mid-operation. Read: a
  request still waiting is dropped (HVS-27), and one in progress runs to its end
  (`DRV/internal/service/server.go:225-241`); the message says "may remain" either way.
- U11. Whether a status query of `WardenHyperV` and of `BuildWardenHyperVService` succeeds
  for a non-elevated member, and what a stopped or disabled registration reads as.
- U12. Whether Windows takes a second NAT on another prefix. Decision 51 refuses before
  finding out.
- U13. Whether an elevated token is admitted by the pipe as HVS-2 reads.
- U14. What a host looks like where the linked copy and the new driver both run builds.
- U15. The service's own-NAT branch (`nat_created` true) and `setup`'s create branch on a
  real host. Recorded unknowns of this round on his word (decision 120); no native case
  settles them, and their driver side rests on tier 0.
- U16. The service's queue under more than eight calls at once, and under whole builds
  beyond three.
- U17. Whether Hyper-V opens a differencing overlay whose parent is beside the binary, in
  a directory outside `%LOCALAPPDATA%`; whether `relaysource.Bundled`'s "beside the
  binary" (`relaysource.go:206-209`) fits the disk as named.
- U18. Whether Git Bash on windows-desktop has `curl` and `sha256sum` and the WSL
  distribution has every tool of decision 87; how long the recipe takes.
- U19. Whether the nine locked Alpine URLs keep resolving. Checked today from Linux: the
  minirootfs URL answers 200; the eight packages were not checked.
- U20. What replacing the disk does while a VM has it open.
- U21. That an unmodified `warden` accepts the describe and passes `[driver.hyperv]
  cache_dir` to the driver (read in its check, not run).
- U22. The size of the default base, the durations of its download and of a prepare, and
  whether the disk has room for two stores.
- U23. Whether the session's terminal redirects new files under `%LOCALAPPDATA%`, and
  whether a doctor that only looks at existing files reports a redirected store clearly.
- U24. Whether `image prepare` needs anything of the service or a configured network
  (read as no).
- U25. Whether the detached prepare outlives the driver, warden and the session's process
  tree.
- U26. Whether the suite's PowerShell build body runs in a real Windows guest; whether the
  suite's temporary directory passes the driver's check of the work directory; whether
  host locks hold across the session's terminal and Jeff's; how long smoke and
  qualification take against the session's limit and lease.
- U27. Whether the `exited` script ends a real Windows guest as drafted, and how long
  until the driver reports it.
- U28. What the hosted windows-2025 runner answers to the host read, and whether it has
  usable Hyper-V (the runner-facts workflow records it).
- U30. How long a `teardown_network` that removes a switch takes, and with it whether
  reap's and run's teardown lines of decision 65 hold. Only creating and finding
  `ensure_network` (27 s, 21 s) and reads and refusals were measured.
- U31. How long the second of two builds started together takes to `relay-started`
  (predicted over 60 s, decision 71). Case 1(d) settles it; over 60 s it starts the
  service item, and qualification waits (decision 122).
- U29. Whether an unattended session on windows-desktop holds a non-elevated token in
  Hyper-V Administrators that can open the service's pipe, and whether the installed
  service starts by itself after a restart between rounds.

## What goes to Jeff

A builder stops and asks, and builds nothing on an assumed answer, when:

- a flag, key, command, capability, exit code, message, fix text or output line would
  differ from what this design gives, or one is needed that it does not give;
- anything in buildwarden/buildwarden would change, or the driver would need something
  the kit at the pin does not offer;
- anything under `internal/service/`, `cmd/warden-hyperv-service/`, `specs/` or
  `docs/service.md` would change, or the driver would need a protocol operation, field
  or wait the specification does not have;
- the pin would move, or the tag does not resolve through the module proxy;
- a name of decision 28 would change, or a new lock name is wanted;
- a fallback, retry, environment variable or default not listed in "Defaults and
  fallbacks" seems needed;
- one build's start to `relay-started` is over 60 s after decision 71's reordering, or
  any other native number is over its limit and no split inside the driver's 50 s fits
  (decision 65); the item goes to him with the numbers, and the remedy is his to choose;
- the second of two builds started together is over 60 s (native case 1(d)): the round
  stops before qualification, and the service item of decision 122 is filed with him
  from the evidence; the builder changes nothing in the driver or the service to make
  the case fit;
- a case can only pass by weakening the `exited` script, by skipping a case or by a
  suite option;
- the service item, once designed, would change an operation, field or wait this driver
  uses (decisions 37 to 43, 65);
- the wording of doctor's two service rows, once the Windows machine has shown the
  states.

No question is open. The sixteen this design asked were answered by Jeff on 2026-12-16;
each is written into the decision named.

| Question | His answer | Where |
|---|---|---|
| Q1, slots | "No slots": `setup` makes and verifies only the NAT; `--slots` is not declared; existing slot switches are left and named as not used | decisions 36, 49, 72 |
| Q2, `setup` with no network name | refused, `pass --network <name>` | decision 50 |
| Q3, describe's `containerfile` | `ignore` | decision 20 |
| Q4, tool lines | "Add four tool lines" | decision 8 |
| Q5, surface paths | `cmd/warden-driver-hyperv/` plus the command and settings files | decision 109 |
| Q6, Alpine inputs | pinned in a tracked lock file; the recipe stops on a 404 or a digest mismatch | decisions 84, 85 |
| Q7, which relay scripts move | only the construction path | decision 83 |
| Q8, security paths | "Init and build scripts": the recipe's init and build scripts, not its inputs lock | decision 109, Security |
| Q9, clean's exit | 1, after finishing the other builds, naming each build not cleaned | decision 66 |
| Q10, a VM at reap's second read | reported, exit 1, not removed in the same command | decision 61 |
| Q11, the linked copy's `warden-<id>-nat` | "Accept and report it": not removed by this driver; clean names it with the elevated commands and counts the build as not cleaned; his 2026-12-11 sentence changes for that one object | decisions 66, 69 |
| Q12, the own-NAT and create branches | recorded unknowns this round | decision 120, U15 |
| Q13, the cache key | `[driver.hyperv] cache_dir`, absolute path, no flag | decisions 95, 96 |
| Q14, the cold read | he restarts windows-desktop before the first attended pass | decision 118 |
| Q15, two builds at once | "Faster service calls": if the timing record confirms the miss, a change in the service that shortens its host calls, its own item with an attended reinstall; not a suite option and not a skipped case | decisions 71, 111, 122; "Hand-over to the service item" |
| Q16, the image store | stays on windows-desktop between rounds | decision 115 |

Q2, Q3, Q5, Q6, Q7, Q9, Q10, Q12, Q13, Q14 and Q16 are the eleven he accepted together
as shown to him: "The others are all reasonable". Two answers, Q8 and Q15, are not the
option this design had put first; the text everywhere follows the answers.

Decided without him while applying the answers, each marked [mine] where it stands:

- which files "build scripts" names in Q8: `build-uki.sh` and `build-vhdx.sh`; the entry
  `make-disk.sh` is not listed (decision 109);
- that the service item of Q15 is filed only once the timing record confirms the miss,
  and that this item's qualification and native validation wait for it (decisions 111,
  122);
- that a miss on case 1(d) is recorded as a fail, not as "could not run", that the
  round stops after case 1(e)'s clean, and that the round after the reinstall is a full
  first round (decision 122);
- that the removal item waits for the service item as well (removal hand-over, note 18);
- that Q15 settles choice 14's "unless the numbers fail" for the two-at-once case only,
  and that one build alone over 60 s goes to him with the remedy left open (decision
  122);
- a third recorded unknown beside Q12's two: concurrency beyond the suite's two builds
  and case 17's eight requests (decision 120, U16);
- that the removal routine's read for `warden-<id>-nat` is the same in run's teardown
  and reap as in clean, and that a build found by its VMs alone gets the fix without
  `then run warden clean` (decisions 60, 69).

Decided without him in the last review pass, each marked [mine] where it stands: `setup`
keeps today's check of `--nat-prefix` against the build link, with its place and text
(decision 51); clean's `removed` adds 1 for a removed cache (decision 67); the cache is
kept while any `hyperv-build-*` lock in the lock directory is held, the linked copy's
included (decision 106); one default limit of 60 s for a PowerShell start not otherwise
listed, 120 s for clean's ("Defaults and fallbacks"); the moved `build-uki.sh` refuses
when the relay binary is missing and reads no `RELAY_BIN` (decision 93); a failed fetch
that is not a 404 stops the recipe with its own line ("What a user sees"); the executor
fix text names no repository or version (decision 14); the static tier needs no config
file on windows-desktop (decision 117).

For his final review, one thing this item carries and does not decide: a layer this
driver prepares is signed as `warden <the driver's version>` in `prepared_by`, because
the pinned kit and specification require that string (decision 12). Whether a driver's
version belongs there is core's specification to say.

Ideas to save on his word, not part of this item: a scheduled `lock-inputs.sh --check`
that opens an item when Alpine has newer builds than the lock; a sweep by switch name in
`clean`; a reap that skips the look, the settle or the second read where the state file
records that nothing was begun (decision 61).

## Hand-over to the service item

Only if native case 1(d) shows the second of two builds started together over 60 s to
`relay-started`. The item is then filed in this repository with Jeff, from that round's
evidence: "a change in the service that shortens its host calls (its own item, attended
reinstall)" (Q15). It is not designed here, and this design does not say how the calls
get shorter. What it is given:

1. The numbers of the timing record, case 1(b) and 1(d): for each build, start to
   `relay-started`; `ensure_network` as the driver waited for it; the service's own
   share of each from its event log, with the wait for its turn apart from the
   operation; each of the driver's PowerShell starts. Beside them the service item's
   earlier measurements, 21 to 27 s for an `ensure_network` and 2.5 to 8.5 s for a
   read (`EVID:123-125`).
2. The limit it has to meet, as a fact of the suite and not a design: the suite's
   qualification tier starts two builds together and gives each 60 s from its own
   start to `relay-started` (`CORE/conformance/driver/lifecycle.go:1147-1164`,
   `:858-866`, `:643-644`), with no option for that wait. The driver's own share of
   those 60 s is what case 1(b) measured outside the service. The second build's
   `ensure_network`, its wait for a turn included, has what is left.
3. How this driver uses the service, which that item can rely on staying as it is: one
   `ensure_network` per build, sent before the `hyperv-network` lock is taken (decision
   37); the specification's waits (decision 38); the answer's checks
   (decision 39); one `teardown_network` per teardown, reap and cleaned build, inside
   the budgets of decision 65. One thing may move and is not promised: today the request
   is sent after the disk and seed work, and decision 71 names sending it before that
   work as the first change to try when one build is over 60 s. This design asks for no
   change to the protocol. If that
   item's design changes an operation, field or wait the driver uses, the driver's
   side is a question for Jeff under "What goes to Jeff".
4. The teardown numbers that the same change would ease, handed over as numbers only:
   U30 (a `teardown_network` that removes a switch), and native case 16 when it has
   been run (teardowns queued behind other builds' requests, decision 122).
5. What happens here when it merges: this item's branch takes the trunk; the diff is
   under `internal/service/`, so decision 116 makes the next round attended, and Jeff
   runs `uninstall` then `install`; the round is a full first round, the timing record
   whole and then qualification. Until then this item has no passing native round, and
   qualification's exit 0 with no skipped case waits for that item.

## Hand-over to the removal item

Notes for the item that removes the linked driver from buildwarden/buildwarden. Nothing
here changes core now.

1. The image store moved: old `%LOCALAPPDATA%\warden\hyperv`, new
   `%LOCALAPPDATA%\buildwarden\hyperv`, the driver's own. Nothing is migrated. First use
   of the standalone driver needs `warden image prepare --driver hyperv`; a host that
   wants to avoid the download registers the old base with `--source <path>` and must
   then not delete the old store while that base is active.
2. The five variables are no longer read. `WARDEN_HYPERV_CACHE_DIR` becomes
   `[driver.hyperv] cache_dir`; `WARDEN_RELAY_BOOT_VHDX`, `WARDEN_HYPERV_BUILD_IMAGE`,
   `WARDEN_HYPERV_BUILD_GEN` and `WARDEN_HYPERV_BUILD_COM_PIPE` have no replacement
   (`--image` is the one way to name an image). Guide lines to change:
   `CORE/docs/book/src/guide/drivers.md:587-590`, `:620-632`, `:820`, `:830`, and the
   mentions in `concepts/overview.md` and `getting-started/installation.md`.
3. The relay boot disk is no longer in the cache: it is `hyperv-relay-boot.vhdx` with
   `hyperv-relay-boot.link-channel` beside the driver binary, built by
   `tools/relay-disk/make-disk.sh` in the driver repository. A disk at
   `%LOCALAPPDATA%\warden\hyperv\relay-boot.vhdx` is not used and can be deleted.
4. Core's Hyper-V relay disk files have no user left: `tools/relay-vm/hyperv/`
   (`refresh-cache.sh`, `build.sh`, `build-boot-vhdx.sh`, `fetch-cache.ps1` and the six
   scripts not moved, for which the removal item decides between deleting them and
   offering them to the driver repository). `tools/relay-vm/init` stays for qemu and
   Firecracker; its Hyper-V branches, `driver/relayvm/init_test.go`'s Hyper-V tests and
   the `.gitattributes` line (`CORE/.gitattributes:7`) go or change.
5. Core's loop profile runs `tools/relay-vm/hyperv/refresh-cache.sh` as the windows-hyperv
   prepare and check (`CORE/docs/development/loop-profile.yaml:18-21`); both go with the
   script, and what core still validates on windows-hyperv is the removal item's
   question.
6. The relay disk's link channel number leaves core (`driver/hyperv/buildassets.go:38`,
   the script's line, `driver/hyperv/refreshcache_test.go`). Its one home is the driver
   repository.
7. `warden-dev` is no longer an implicit network. A host that relied on it sets
   `[driver.hyperv] network = "warden-dev"`. A network name the service's pattern refuses
   must be replaced: the fix text states the steps.
8. Every build asks `BuildWardenHyperVService`. A host installs it once, from an elevated
   shell, with `warden-hyperv-service.exe install`; that is the operator's setup. The
   earlier service `WardenHyperV` is not used by the standalone driver, and the removal
   item tells users to uninstall it. `warden hyperv service` goes with the linked driver;
   the driver has no `ext` command.
9. `warden setup --driver hyperv` makes only the durable network's NAT and requires a
   network name (`--network` or `[driver.hyperv] network`); `--slots` is gone; slot switches `<network>-<i>` and an old shared switch
   are no longer used and can be removed once no build of the linked copy runs. A host
   that built on slots with no service installs the service first (note 8).
10. `guest_os` is `[windows]`; `--guest-os linux` with hyperv is refused.
    `capabilities.containerfile` is `ignore`, where the linked row said `translate`. A
    `.vhdx` can no longer be booted as generation 1.
11. `warden image list` no longer prints Hyper-V lines by itself
    (`CORE/cmd/warden/image.go:476-487`); they come from the driver's `image-list`.
12. `warden clean --cache`: `warden` removes `%LOCALAPPDATA%\warden`, where an old Hyper-V
    store is; the standalone driver removes its own cache when asked and refuses while a
    build or a prepare uses it. A kept build of the linked driver has overlays whose
    parents are in the old store: clean those builds before removing it.
13. Leftovers of the linked copy's builds: VMs are removed by the standalone driver's
    `clean`, and a switch `warden-<id>` through the service. One object is not: a switch
    `warden-<id>-nat` is reported by name with the two elevated commands, and its build
    counts as not cleaned until the operator has run them (Jeff, 2026-12-16; it changes
    his 2026-12-11 sentence for that one object). The migration instructions say so,
    and say to clean the linked copy's builds with the linked copy before it is removed.
14. The lock names, VM names, work-directory names and Notes format were kept equal in
    both copies on purpose; after removal only the driver uses them and they are free to
    change in the driver repository.
15. A hyperv teardown is bounded by the driver at 50 s; `[build] teardown_timeout` below
    60 s ends it in a kill and a reap. The guide's hyperv section says so.
16. The core tests and files that move or lose their subject: `cmd/warden`'s hyperv row
    and closures (`linked.go:117-129`), `host.go`'s hyperv paths, `image.go:278-337`,
    `image_hyperv_test.go`, `clean.go:63-78`, and `driver/hyperv` whole.
17. Wave 4's gate "Pilot driver released" is still open after this item; it is met with
    the install design, which also settles how the relay disk and the driver's archive
    reach an operator without a checkout.
18. The linked driver stays frozen until the standalone binary passes native validation
    (decision 1). When the timing record shows the suite's two-at-once case over its
    60 s, that validation waits for the service item ("Hand-over to the service item"),
    and so does the removal item.
19. A prepared layer's `prepared_by` in the signed vm-disk-chain payload reads `warden
    <version>`, where the version is now the driver's own (decision 12), as it already
    is for the vz binary. The string is the kit's and the specification's
    (`driver/envdesc.go:18-21`, `specs/environment-vm-disk-chain/v1.md:55`). Whether a
    driver's version belongs in signed content is for core to settle under GLOBAL-12,
    for every driver binary together.
