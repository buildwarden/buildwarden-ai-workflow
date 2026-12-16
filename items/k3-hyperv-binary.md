# k3-hyperv-binary

## What and why

The Hyper-V driver becomes `warden-driver-hyperv.exe`, a standalone binary
built from buildwarden/buildwarden-driver-hyperv on the kit at one pinned
core tag, and is proven through an unmodified `warden` on the Windows host.
It is the program's pilot for a driver living outside core. Core does not
change here; removing the linked driver is the later item.

## Decided by Jeff

The choices of the scoping sitting, 2026-12-14 and 2026-12-16, with his words
quoted. Earlier decisions that bind this item are in the notes of
`hyperv-service` and `driver-suite-tiers` (done).

- 2026-12-14, choice 1 (kit): "Require core at one pinned version" — the driver
  repository requires github.com/buildwarden/buildwarden at one pinned version
  and imports the kit packages; no new code in core.
- 2026-12-14, choice 2 (pin): "A new core pre-release tag, pin only tags"; Jeff pushed v0.7.0-dev.6 at 848a2027.
- 2026-12-14, choice 3 (module): "One module makes sense" — the driver and the service binaries share one Go module; the driver imports internal/service/client and protocol.
- 2026-12-14, choice 5 (executor): "I like option 2" — the Windows guest executor is built from the pinned core version and embedded in the driver binary (go:embed), with a build-tag stub for builds that lack it.
- 2026-12-14, choice 28 (relay source): "Adopt the relay source as vz did" — relaysource.Bundled with the disk role, no relay key listed; the disk is found beside the driver binary; the driver's own environment-variable and cache-path lookup goes; the channel stamp check stays the driver's.
- 2026-12-14, choice 6 (relay disk recipe): "Option 2, moving the scripts and a copy of the init as it should be the one controlling that construction" — the Hyper-V relay disk scripts and a copy of the relay init move into the driver repository; the driver repository controls the disk's construction.
- 2026-12-14, choice 7 (store): "1" — the new driver keeps its own cache directory and image store (for example %LOCALAPPDATA%\buildwarden\hyperv), with a migration note for core at K3b. [mine, said to him, not contested: the relay binary packed into the disk is built from the pinned core version.]
- 2026-12-14, choice 9 (elevated network): "Service first, every build asks the service." — no in-process per-build network; with no service installed the driver refuses with the install fix. Installing the service at the outset is the operator's own setup script, not something the driver does (his words: "the script should be up to the user to actually put into their server setup, not something we'd be doing for them necessarily").
- 2026-12-16, choice 10 (network sent): "1" — the driver names a network to the service only when the user configured one (--network or [driver.hyperv] network); warden-dev stops being an implicit default.
- 2026-12-16, choice 12 (kill): "Port the vz rule" — the state file holds PID, creation time and image path; reap kills the run only on a three-way match; each PowerShell run is tied to the command's context; reap removes by name, waits, and reads back a second time. No job object.
- 2026-12-16, choice 13 (leftover): "Strict, no retry" — remove VMs, ask the service for the switch, read each removal back; if anything stayed, run's teardown ends failed with a fixable error naming the object and the fix, reap exits 1 fixable, clean counts the build as not cleaned and keeps its work directory.
- 2026-12-16, choice 14 (timing): "Design for limits now" — the probe reads the host in one PowerShell start, teardown removes both VMs in one start, the driver's wait on the service's teardown is capped below warden's teardown wait in run's teardown and in reap; the timing record stays the first native case; no suite flag asked for unless the numbers fail.
- 2026-12-16, choice 20 (native inputs): "Build from the pin" — the round's warden.exe is built in the driver repository by a make target from core's cmd/warden at the pinned version; the relay disk is built from the item's worktree by the driver repository's own recipe (follows from choices 6 and 28).
- 2026-12-16, choice 21 (attended): "Keep service installed" — after the first attended pass the new service stays installed on windows-desktop beside the earlier one; unattended fix rounds run the non-elevated cases; any change under the service's paths forces an attended reinstall.
- 2026-12-16: "Accept all as written" — the 18 small choices as I listed them to him:
  1 suite built from the same core pin, make target writes it to dist/ and runs it (verdict lines are the record);
  2 version as vz: set at link time from git describe; vendor buildwarden; bug address the driver repository's issues;
  3 code keeps non-Windows stubs so lint and tests run on Linux; only a Windows binary is built and released;
  4 Linux-guest code removed (guest list [windows]); VM generation handling stays for an explicit --image;
  5 host locks, VM and work-directory names, VM Notes format unchanged until removal from core;
  6 network names HVS-14 refuses are refused everywhere (setup, doctor, run) with a fix stating the migration;
  7 the driver reads no environment variable; the cache directory becomes a key of the driver's own; the three developer overrides are dropped;
  8 no ext command; the service is managed only by warden-hyperv-service.exe;
  9 doctor: one informative row when WardenHyperV is registered (not used by this driver; both can stay installed);
  10 background image refresh: driver-private code writes its own image-prepare request and starts the driver's own executable detached;
  11 CI on a pull request: the suite's static tier on windows-2025, plus a one-off job recording whether the runner has Hyper-V; smoke runs in the native round, not on the pull request;
  12 full qualification on the first round and before any driver release tag; smoke plus affected cases on fix rounds;
  13 the Windows exited script is a tracked file in the driver repository, proven in the native round, required for qualification;
  14 live tests dropped where a suite or design case covers the same sequence, with a list; the channel-number check becomes local;
  15 profile: the driver's command joins surface paths; the driver's code stays off security paths; a prepare builds the driver and the pinned warden.exe;
  16 no publishing workflow in this item; CI builds the driver's archive on every pull request; tag line and workflow come with the install design;
  17 wave 4's gate "Pilot driver released" stays open after this item, met later with the install design; the item says so;
  18 setup stays an elevated in-process command that makes the durable network, for hosts that configure one.

## Decided without Jeff

- The kind is `scoped`: read from his "we just did the scoping here with all
  of the choices and design didn't we?"; he named the item.
- The 18 small choices are recorded in the wording they were shown to him;
  where the study's wording differed because of his earlier choices (the
  relay disk's recipe, the channel check, the round's warden.exe), the
  wording shown is the one that follows those choices.
- The relay program packed into the relay disk is built from the pinned
  core version (said to him with choice 6, not contested).
- Design file: items/k3-hyperv-binary.design.md (122 numbered decisions; 16
  questions are open, each written with the recommended option and not built
  until answered).
- Reap is written as choice 12 records it, with no shortcut: with a state
  file every reap runs the kill check, the removal start for both VM names,
  one teardown_network, a 10 s settle and a second read, also after a clean
  end or a kept build. The state file is vz's three members (run, build_id,
  tmp_root), saved once before anything is created; the drafted `stage` and
  `kept` fields are gone. Cost stated: two PowerShell starts, one service
  read and 10 s per reap; the suite reaps after every clean stop and twice
  after a kill.
- The removal routine always sends exactly one teardown_network, also when a
  VM stayed; the service's answer (in_use with its count) is then the
  switch's reported outcome, and the result names every object that stayed,
  VMs first.
- The settle and second read in run's teardown (only when a creating start
  was cut short) and in clean (once per sweep when it removed anything) are
  mine; his sentence covers reap only.
- Teardown and reap budget: 50 s, with the worst-case lines written as a
  table (reap: kill wait to 10, removal start to 30, service's wait to 35,
  settle to 40, read start to 45, files to 50). All are placeholders the
  timing record corrects; when a number is over, the builder first moves the
  split inside the 50 s, and goes to Jeff if no split fits.
- With no service answering, reap and clean still remove the VMs, then
  report 'could not look' for the switch (reap exit 1, clean counts the
  build not cleaned); clean's probe checks no host state.
- Every message for a switch that stayed or is not known names the switch
  and the direct command (warden-hyperv-service.exe request teardown_network
  --build-id <id>) beside warden clean; a build clean found by its VMs alone
  says a later clean will not find it. Stated once: clean finds a build
  again only while a VM of it exists or its work directory is under the
  tmpdir clean is given.
- The work directory is kept whenever run's teardown, reap or clean leaves
  anything.
- The service's states are the ones the unchanged client lets the driver
  tell apart without matching text: not the service (errors.Is), not
  registered, registered not running, running and did not open or answer,
  state unreadable, another protocol. Access denied is not a state of its
  own. The 'running, did not answer' fix says to try again before any
  restart, because the service may be busy.
- The driver composes the client's exported Dial and RoundTrip in its own
  ask(ctx, request, wait); nothing under internal/service changes.
- The fix for a service refusal is chosen by code and by whether a network
  was sent, never by the message: per row the service's fix is shown,
  replaced, or followed by the driver's sentence that puts 'send the durable
  network's name' and 'ask again' in warden's terms. The timeout fixes say
  to build again (the service may have been serving other builds) before
  naming a restart.
- After a failed ensure_network the driver sends one teardown_network unless
  the service guarantees nothing was touched (the six codes of HVS-12's
  eight checks, version_mismatch among them, and a dial that sent nothing).
- The probe predicts the service's NAT rule from its one host read with one
  pure function shared with doctor, in the specification's three branches
  for 'none configured', including a switch buildwarden-hyperv-service-nat
  without its NAT (refused with the command that removes it); the host read
  includes that switch.
- Attachment by the switch Ids the service returned, read back; before the
  build VM starts its segment is read as one Private switch holding exactly
  the two VMs. The attachment code is written new.
- The kept list's entry reads `switch warden-<id>` (today `ephemeral network
  warden-<id>`); an output line changes.
- setup: --host-ip must lie inside --nat-prefix, refused before any read; an
  adopted NAT's host address must equal --host-ip, else refused naming both;
  no address is derived from a prefix, so --nat-prefix alone is refused.
- setup makes the name check before its elevation check; doctor on a network
  name outside the rule is the command's fixable error with no rows after
  it.
- `--slots` through warden is refused by warden itself (unknown flag --slots
  for driver "hyperv"), read in CORE/cmd/warden/driverflags.go; a direct
  call is refused by the kit.
- An empty `network` or `cache_dir` in the config file is read as not set;
  the contract leaves that meaning to the driver.
- Driver version comes from `git describe --always --dirty --match
  'v[0-9]*'`; the recipe passes -X only when the value is not empty, so a
  build without make or without git reports `dev` and an empty version is
  never linked; a test holds describe's version is not empty.
- The executor is taken by the driver as a value (a function returning the
  bytes) so tests of run pass fixed bytes; three-file go:embed mechanism
  with tag `executor`; a stub build refuses run and its probe; -trimpath on
  the executor build is this design's addition to core's flags; a stale
  hand-built embed is not refused at run time.
- Suite targets: one build target `conformance` plus three run targets that
  fix their flags. Smoke, like qualification, passes only at exit 0 (no
  --skip). On windows-desktop every suite run (static, smoke, qualification)
  passes CONFORMANCE_CONFIG=<the session's file> naming warden-dev.
- CI: `conformance-static` and `relay-disk` (ubuntu) are their own jobs and
  `ci-ok` needs six jobs; the runner record is its own workflow outside `ci-
  ok`. The relay-disk job also runs `lock-inputs.sh --check` as information
  only.
- CI build job: runs the tagged executor test (embedded bytes not empty,
  Version() equals the pinned buildwarden version), asserts with `warden.exe
  driver list --json` that the driver found is the one in dist, then runs
  the pinned warden's doctor with its exit code ignored and requires the
  `Guest executor` row in its output.
- warden looks on PATH before beside itself; a round's preparation and CI
  check with `driver list` that the driver found is the worktree's dist file
  before anything is timed.
- Import boundary held by two scripts under .github/scripts/ (module-
  check.sh in make lint, service-deps.sh on the built service), each with a
  failing-input shell test; GOWORK=off; lint refuses replace, exclude and a
  non-tag pin; `make pin-core` is the only way the pin moves.
- The go.mod cost is stated against the trunk's files: indirect requirements
  0 to 19 and go.sum 4 to about 57 lines (probe counts taken with a local
  replace, the two lines of buildwarden/buildwarden added).
- Relay disk file names beside the binary: hyperv-relay-boot.vhdx, .link-
  channel, .source; no .prev copies; the driver accepts only Origin
  'bundled' and a regular file, refusing relaysource's second (source-tree)
  place.
- The stamp check is the driver's own code over buildlink.ReadStamp; the
  link channel stays 2; a disk built by core's script and copied under the
  new name with its stamp is accepted (GLOBAL-12).
- The recipe's output is always dist/, its source stamp is computed from
  file contents and the module's core version, and `make build` does not
  build the disk. A shell test runs make-disk.sh offline for a wrong digest
  and a stale stamp; a 404, lock-inputs.sh and a midway install failure have
  no test and rest on CI and native case 5.
- Driver archive built in CI holds the driver exe, LICENSE and
  docs/driver.md; no relay disk and no service.
- Native prepare stays `[[make, build], [make, warden]]` as he worded it; it
  runs in the trunk clone and only warms caches; native.check gains
  `tools/relay-disk/make-disk.sh --tools`.
- Live tests: TestLiveDefaultImageResolves kept behind build tag `live`
  (make test-live); TestLiveCreateRelayVM, TestLiveRelayHostEndToEnd and
  TestVMLifecycleSmoke (build tag integration, uses a slot switch) dropped
  with their covering cases listed; no `integration` tag is moved.
- 'A change under the service's paths' is my reading: a git diff of
  internal/service/, cmd/warden-hyperv-service/, go.mod, go.sum and the
  Makefile (whole, because a path cannot tell the service recipe from a
  driver target) against the head recorded at install, plus a hash check and
  a ping. release-archive.sh is not listed.
- That 'Keep service installed' amends the service sitting's q11 is my
  reading; the record of his choice does not mention q11.
- First attended pass order: cold doctor after Jeff's restart, install in
  preparation, the cases, then stopped, uninstall for the absent case,
  reinstall, smoke, service left installed. When the round ends inside the
  stopped or uninstalled case, Jeff first starts or installs the service
  again, then the end-state case runs.
- The cold host read is doctor's, the session's first command after make
  build and before make relay-disk (which starts WSL); a run probe would
  stop at the missing image or service. The warm probe is read from the
  timed build's output as an upper bound.
- The timing record gains two builds started together and the per-step times
  of the reap after a kill; qualification is not started when the second
  build is over 60 s.
- Native case 4 reads the two switch Ids by an idempotent `request
  ensure_network` during a sleeping build and the seed hash from the live
  work directory. The stopped-service case makes its pending reap by ending
  warden and the driver together.
- Round preparation prepares the image when the store has none or the active
  layer is 6 days old or older, so no background refresh starts inside a
  round; the download record is taken there.
- The exited script is tools/conformance/exited.ps1 (three drafted lines); a
  suspend script at tools/native/suspend-process.ps1, with the case reported
  as not run if it cannot be provided.
- Background refresh files are fixed names in the cache (prepare-
  request.json, prepare-result.json, prepare.log); the double-start window
  is stated, not closed.
- The shared hyperv-prepare lock message no longer promises a result; the
  command still exits 0 with an empty path. A prepare whose own VM stays
  after removal prints a warning and the layer stands.
- doctor writes nothing: it does not create the cache directory or a probe
  file; image-prepare keeps the writing visibility probe.
- clean with cache:true removes the driver's cache only when keep_ids is
  empty, no build lock of this driver and no prepare lock is held, and no VM
  uses a disk under it; otherwise a fixable error naming what holds it.
- image-list's count is the number of lines printed; an unreadable image
  manifest is a fixable error naming the file in every command and a
  blocking doctor row.
- No help map in describe; fix texts keep naming `warden ...` command lines;
  windows_image keys stay listed for run so a bad value is refused at a
  build's probe.
- The operator-side capacity is stated: the service's 120 s for
  ensure_network includes the wait for a turn, so about four requests
  started together fit and a fifth can end in timeout.
