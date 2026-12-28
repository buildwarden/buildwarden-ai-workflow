# old-drivers-removal: design

Three repositories, one PR each to `program/componentization`: `buildwarden/buildwarden` (the code),
`buildwarden/buildwarden-specs` and `buildwarden/buildwarden-relay` (text only). Two kinds of driver share
a name, and this text keeps them apart:

- an **old copy**: a driver whose frozen source is still in `buildwarden/buildwarden`. `qemu`, `hyperv` and
  `firecracker` are compiled into `warden`; `container` and, on a Mac, `vz` are built to `dist/old/`. No
  `warden` runs any of them since driver-auto-install. All five go, with the **Go relay** only they ran.
- a **separate driver**: the program `warden-driver-<name>` from the driver's own repository, which `warden`
  downloads. All are published at 1.0.0-dev.1 and run the Rust relay 1.0.0-dev.1. None changes here.

## Decisions

1. **The brief's approach.** One item, whose code is one pull request in commits read one at a time: the
   integration tests move to the released separate Docker driver at a pinned version; the ledger and
   collector tests that run the Go relay move to the released Rust relay at a pinned version; `warden-io`
   fetches `http://artifacts/ca.jks` from the relay in place of writing `certs.jks` itself, and stops with a
   clear error when the relay does not serve it; the old drivers, the Go relay and everything only they used
   are deleted; files move to the new layout with no other change; `warden` is split into
   `internal/config`, `internal/drivers`, `internal/build` and `internal/inspect` and simplified; the guides,
   the structure page and the profile are updated. `driver/` stays the kit, at the same import paths.
   INIT-27 changes in buildwarden-specs, and the RELAY rules but RELAY-05 move to buildwarden-relay, reworded
   for the Rust relay.
2. **The trust store is saved as served.** The agent writes the body of `GET http://artifacts/ca.jks`
   unchanged to the same `certs.jks`. Any answer but 200 stops the build before the script runs. It makes no
   store of its own and does not ask what the relay serves: the 404 is the answer. The bytes are the ones it
   writes today (GUEST-59 is INIT-27's layout), so the agent also meets the pinned `executor-initialize`
   v0.1.0, and **no tag is needed between the three PRs**.
3. **A move commit has no edits, so it does not compile; the next commit makes it compile and does nothing
   else.** A Go file cannot change package without an edit. Mixed, a reader could trust neither; apart, git
   proves the first and the tests the second. These are the only commits that do not build, and their
   messages say so.
4. **The kit's exported names that a separate driver uses, in a program or a test, stay as they are.** Of the
   rest, what no program reaches on Linux, Windows and macOS goes.
5. **`warden` names drivers in one file of data and in the messages about old settings, nowhere else.** The
   brief leaves only "the default preference list" and those messages. Three small tables must stay beside
   that list: which driver to suggest when no registry can be read (`installHints`, approved with
   driver-auto-install); the address ranges a build link may not overlap (dropping it drops a check no
   separate driver makes); and the old names of config keys the driver contract lists (DRV-C11). No code
   branches on a driver's name: whether a driver runs VMs, and which images it takes, comes from what it
   says of itself.
6. **`image list` and `image verify` ask every driver found**, in `driver list`'s order. One that cannot be
   asked is reported, the rest are still asked, and the command then exits 1: now that a stranger's driver
   can be among them, it must not hide BuildWarden's images.
7. **Tests that need any driver use the reference fake** (`conformance/driver/fake`), those that need any
   ledger write one with a test helper, and those that need a real relay download the released one, in the
   live tests. `make test` still uses no network (TEST-01).
8. **The live tests pin relay 1.0.0-dev.1 on Linux and Windows. The one that runs the relay on a Mac stays
   on 0.1.0-dev.2**, the last with a Mac program: moving it would lose the only claim with a Mac's own CA
   certificates.
9. **The pins of all eight specifications stay**, `relay-guest-api` included: `warden-io` is that seam's
   client, and the seams page shows the version. Only the four conformance targets of the Go relay go.
10. **The Firecracker workflow goes, as the brief says.** It has changed since: it now runs `warden` with the
    separate driver, and is the only CI that boots a VM. The idea `vm-build-in-ci` keeps the thought; until
    then `linux-kvm` holds it.
11. **buildwarden-relay's parity run stays**, unchanged: it builds the Go relay from a commit that stays in
    this repository's history.

## How it works

**buildwarden-specs**, one commit. `executor-initialize`: INIT-27 becomes "The executor MUST `GET
http://artifacts/ca.jks` (`relay-guest-api` GUEST-59) and save the body unchanged as `<data
directory>/certs.jks`. An answer other than 200, or a body it cannot read whole, is a failure of the
step. It MUST NOT make a truststore of its own."; INIT-39's step 6 starts with that request; the table of
requests, `not-machine-checked.txt` and the changelog follow. `relay-guest-api`: the notes that say the
executor writes the store, and that how it learns what a relay serves is still to be decided, now say Decision 2. No
requirement of the relay changes.

**buildwarden-relay**, one commit. `docs/rules.md` takes RELAY-01, -02, -03, -04, -06, -07 and -08 under the
same numbers, so every citation in `clippy.toml`, `deny.toml` and the sources stays right. RELAY-04 is about
the Rust relay's published shapes in place of the three modes; RELAY-08 names the claim's specification in
place of `relaycfg.Config`, and has no mode flags; each rule names the check that holds it here.
`AGENTS.md` and `docs/invariants.md` point to it. No code changes.

**buildwarden**, one PR. Every commit but 6a builds and passes `make test` and `make lint`.

| Commit | What | What proves it alone |
|---|---|---|
| 1 | `test-integration.sh` and `integration.yml` use a separate driver: `make integration-test` installs `$INTEGRATION_DRIVER` (default `docker@1.0.0-dev.1`) into a folder of its own | The `integration` workflow passes with the old copies still there |
| 2 | Ledger and collector tests: the helper, the live tests against the Rust relay | Coverage of `ledger`, `collector` and `relaycfg` without `relay/`'s tests is no lower than now (89.4, 76.0 and 89.8 %); the live tests pass in CI |
| 3 | `warden-io` fetches the store; `jks.go`, its tests and the `keytool` job go | Unit tests on all three systems; the Java cases below |
| 4 | `warden`'s and the kit's tests that use an old copy or the Go relay use the fake or a stub | No `_test.go` outside the deleted folders imports one: `go list -test -deps` |
| 5 | The deletion, with the calls into it | It only deletes, but for cut lines; build, tests, and the kit check below |
| 6a | Whole files move: `driver/registry` and `cmd/warden`'s files to `internal/` | `git show --find-renames=100% --name-status` lists `R100` lines only |
| 6b | Package clauses, imports, exported names | Builds; `go test ./... -list .` gives the same test names as before 6a; no expected output is edited |
| 7 | The split where one file serves two packages, then the simplifications, a commit each | `git show --color-moved=dimmed-zebra`; the same test names, less the ones the message lists |
| 8 | Guides, structure page, rules, tier 1 rules, `AGENTS.md`, `CONTRIBUTING.md`, profile | `make tier1`; nothing outside `docs/history` and the changelogs names a deleted path |

A file that serves two packages moves whole in 6a to the one that holds most of it; if that cannot compile,
its split comes before 6a, as a commit that only moves functions between files of `cmd/warden`.
`internal/config` imports none of the other three, `internal/drivers` may import `config`, and
`internal/build` both. `internal/inspect` imports none of them.

**What goes in commit 5**, about 300 files and 49,500 lines in a trial at 1216a6c3:

- `driver/{container,qemu,vz,hyperv,firecracker}`, `cmd/warden-driver-{container,vz}`, `cmd/warden-pause`,
  `cmd/warden-vmnet`, `cmd/warden/linked.go` and every path through it, `relay/`, `cmd/relay`,
  `tools/{relay-vm,firecracker-vm,build-vm,vz-image-prep,win-image-prep}`, `entitlements.plist`,
  `Dockerfile.relay`, and `Dockerfile.ledger.zst`, which nothing reads.
- In the Makefile: `dist/old/`, the relay builds, `sign`, `relay-vm`, and the default `DRIVER`, so that `make
  driver-conformance` without one stops and says so. In `.goreleaser.yaml`: everything but `warden`.
- The workflows `firecracker.yml` and `relay-image.yml`, which pushes the Go relay's image and could
  overwrite a Rust release's tag; `conformance.yml`'s relay job with the targets `relay-host`, `relay-vm`,
  `relay-container` and `relay-oci`; and deleted paths in every `paths` list.
- In the kit: `relaysource`'s `Bundled`, `Path` and `Image`; `relayvm`'s asset lookup (`assets.go`);
  `linuxguest.RequestImage`; and what a rerun of `deadcode` over a `go.work` of this repository and the five
  drivers finds beside them. `GuestBinary`, `SetModuleRootForTests`, `linuxguest.Seed`, `StartDetached` and
  `drivercmd.Resolve` look dead to it but are used by the drivers' tests or on one system: they stay.
- `docs/design/{hyperv-clean,hyperv-driver-plan,hyperv-ps-done,vm-driver-release-plan}.md`. Their open
  points are the ideas `hyperv-linux-guests`, `multi-target-builds`, `cross-architecture-linux-guests` and
  `firecracker-jailer-snapshots`; `qemu-windows-guests` was there already.

`Dockerfile`, the self-build that integration test 1 runs, builds `warden` alone.

**The rules here.** RELAY-05 stays, in a `relay.md` that otherwise links to the relay's rules. BOOT-05 says
that `initialize` applies the baseline, that the Java trust store is fetched from the relay, which makes it
from its CA, and that it is data: the orchestrator still generates no setup material, and the guest runs no
setup code it did not ship with. The checks `ledger-single-writer` and `relay-diskless` go with `relay/`;
the relay's own gate has its equivalents. The driver contract drops its mentions of the old copies and of
`hyperv` as one of `warden`'s commands (DRV-1's text); no requirement on a driver changes.

**The profile.** The `prepare` and `check` entries of `windows-hyperv` and `macos-vz`, which use old tools,
go. `unaffected` and the triggers lose deleted paths; `surface` gains `internal/`.

**Merge order**: specs, relay, buildwarden. The specification is first because the agent implements it; the
relay's rules are there before they leave here. All three must be out of draft before any merges. Push the first two
finished: they have no `unaffected` list, so a later push to either sends every host again.

## What a user sees

- **Installing.** A release archive holds one program, `warden`. `install.sh` moves `warden`, and
  `warden-io` too when the archive has it, as releases before this one do.
- **`warden hyperv` is gone**, with `service install`, `uninstall` and `run`. `hyperv` is then a driver's name like
  any other: with the separate driver installed, `the driver "hyperv" has no commands of its own`; without
  it, `unknown command "hyperv" for "warden"`. Exit 1 for both. **Whoever still has the old service
  `WardenHyperV` must remove it**: best before upgrading, with `warden hyperv service uninstall`;
  afterwards from an elevated shell, with `sc.exe stop WardenHyperV` and `sc.exe delete WardenHyperV`.
  Left in place it no longer starts, because the command it runs is the one removed. The installation
  page's upgrade note says all this. The separate driver's service, `BuildWardenHyperVService`, is another
  one and is not touched; that driver's `doctor` already shows the old one.
- **`warden image list` and `warden image verify`** cover drivers that are not BuildWarden's (Decision 6). For
  a driver that cannot be asked: `driver "<name>": <its error>` on stderr, the others' output as before,
  exit 1. With no such driver the output is as today.
- **Help** of `doctor`, `setup`, `image prepare` and `clean` describes no driver by name and ends with `See
  "warden <command> --driver <name> --help" for what a driver does and takes.`
- **Errors that listed drivers** say what is needed instead: `<flag> requires a driver that runs virtual
  machines`; `driver "<name>" prepares no <os> image (it prepares: <list>)`; `driver "<name>" keeps no base
  images on this host`. Exit codes stay.
- **A build whose relay does not serve the trust store** fails before its script runs, exit 1, with this in
  the build's console: `warden-io: setup: baseline: Java truststore: GET http://artifacts/ca.jks: the relay
  answered 404, and it must serve its CA in this form (relay-guest-api GUEST-59)`. Only someone who names
  another relay can meet it, and only with a separate driver that carries the new agent.
- **Unchanged**: `--driver container` and the old container settings are refused as now; the default
  preference list; `driver list`; `warden` on a Mac; a build's outputs. The record a dead build left is still
  cleaned up after, also when an old copy made it (`"linked": true`); new records leave that field out, which
  an older `warden` reads as false.

## Defaults and fallbacks

- The Java trust store: from the relay only. No fallback (Decision 2).
- `install.sh`: `warden-io` is installed when the archive has it, and not missed when it does not.
- `INTEGRATION_DRIVER`, for contributors: `docker@1.0.0-dev.1`. `DRIVER` of `make driver-conformance`: none.
- `clean --driver finch|podman|docker` still cleans up after builds of the old container copy, as now.
- Relied on, unchanged: the preference list, automatic installation, each separate driver's default relay.

## Security

- **The guest's trust.** The store comes over the same guest link, from the same relay, as `ca.pem`, which
  the agent already trusts, and before any code of the build runs. It holds one public certificate and no
  key. A relay that lied here could as well lie in `ca.pem`.
- **What goes.** A Windows service that ran as LocalSystem, a signing entitlement, and a workflow with write
  access to a package that a Rust release uses. Nothing gains a right.
- **The relay's rules** keep their force: numbers and meaning stay, and the checks are already in the relay's gate.
- `warden driver install`'s digest check and lock move unedited in 6a.

## Tests

**What is lost, and what holds it afterwards**

| Goes | Held by |
|---|---|
| The five old copies' tests; the guest scripts' (`relayvm/init_test.go`, `buildlink/scripts_test.go`) | Each separate driver's repository; for the relay VM's `init`, buildwarden-relay |
| `relay/`'s tests of the proxy, DNS, capture and control plane, and the four conformance targets | buildwarden-relay: its tests, the same five suites (`relay-claim`, `relay-guest-api`, both `collector-*`, `bootstrap-config`) against the Rust relay, and `parity/` |
| `relay/ledger_read_test.go`, `ledger_test.go`: header, record chain, tampering, several channels | `ledger/`'s tests on ledgers from the helper; the cases it lacks are added, not dropped |
| `relay/ledger_conformance_test.go`, `environment_test.go`, `relay_collector_test.go`: what a real relay writes | New live tests in `driver/relaysource`: a session with the released Rust relay does an HTTP and an HTTPS request, an upload and a capture; then `ledger.Verify` passes, a changed byte fails it, metadata and header meet `specs/`, and the disk collector has the capture |
| `driver/session_test.go` on the real Go relay | The same cases on a stub made of `relaycfg.Serve` and the collector's requests; the live tests |
| `TestRepoSpecs` on the Go relay's header | The live test, for the Rust relay's |
| `jks_test.go` and the `keytool` job | buildwarden-relay's `keytool` test of the store; here, tests that the body is saved byte for byte, and that 404, a cut body and no answer each stop with the message above |
| `cmd/warden`: `linked_test.go`, `vz_binary_test.go`, `image_hyperv_test.go`, the goldens `staged-*` and `help-hyperv*` | Nothing: what they test is gone. The goldens `request-*`, one set per old copy, become one per kind of guest, from the fake; `e2e_test.go` runs the fake |
| The driver suite's static tier against the old container copy | The fake here; every separate driver in its own CI; `integration`, which runs both tiers against the released Docker driver |
| Integration cases on naming a runtime (`cli`, `--runtime`, `WARDEN_CTR_CLI`) | `oldcontainer_test.go`; one integration case of each spelling checks the refusal. The case that `warden` outside a source tree runs no `go` stays, with the released driver |
| `firecracker.yml` | `linux-kvm`, below; `vm-build-in-ci` |

**The kit check**, by the builder on the PR's final head, with the drivers' trunks unchanged and a
`go.work` outside every checkout: `go vet ./...` of each for its systems (container on three, firecracker on
Linux, hyperv on Windows, qemu on Linux and macOS, vz on macOS), and `go test ./...` of all on Linux. The PR
gives the commits and the output. The trial passed all of it but qemu's
`TestGenerateWindowsSeedFAT`, which fails without the change too (`qemu-windows-seed-mtools-no-partition`).
Then `make build` in the container driver's repository with that `go.work`, which also builds the agent
through the kit.

**Hosts.** `$W` is the head's `dist/warden` copied alone to an empty folder, with an empty
`WARDEN_DRIVER_DIR`. "Builds" means exit 0, all signatures valid, and nothing left running.

- `macos-any`: the four commands of `testing.md` "macOS", with targets `collector-disk` and `warden-client`.
- `macos-vz`: (1) `$W build --script build.sh` downloads the separate vz 1.0.0-dev.1 and builds in the
  prepared image; (2) `$W image list` and `image verify` show that image.
- `macos-finch`: (1) `make integration-test INTEGRATION_DRIVER=finch@1.0.0-dev.1`; (2) **Java**: the
  separate finch driver, built from its trunk with a `go.work` that takes the kit from this head, builds
  `examples/Dockerfile.maven` and `Dockerfile.gradle`; the ledger shows the HTTPS downloads, and
  `certs.jks` is byte for byte `/ca.jks`.
- `linux-kvm`: (1) `$W build --script` with the downloaded Firecracker driver, one direct boot and one
  `ubuntu:24.04` that fetches a context file and an HTTPS page; (2) the same with `--driver qemu`; (3) Ctrl-C,
  SIGTERM and killed VMs exit 130, 1 and 1 and leave nothing; (4) **Java in a VM**: case (2) of
  `macos-finch` with the separate Firecracker driver, as a script that installs Maven in `ubuntu:24.04`.
- `windows-hyperv`: (1) `make build`, `make test`; (2) `$W build --script build.ps1` with the downloaded
  Hyper-V driver; (3) `$W hyperv service` is refused as above; (4) if `sc.exe query WardenHyperV` finds the
  old service, the two `sc.exe` lines remove it and the driver's `doctor` no longer shows it.

Windows and macOS guests do not run the new agent here: the fetch is the same code on every system,
unit-tested on each, and each driver validates it natively when it moves its kit pin. **Only (4) on Windows
needs Jeff**, for an elevated shell, and only if the service is there. The rest run unattended on machines
as set up for driver-auto-install; if a Mac image or a Firecracker slot is missing, its one `sudo` is his too.
