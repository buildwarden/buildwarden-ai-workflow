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

His answers to the design's sixteen questions, 2026-12-16:

- 2026-12-16, Q1 (slots): "No slots" — setup makes and verifies only the NAT; --slots is not declared; existing slot switches are left and named as not used.
- 2026-12-16, Q15 (two builds at once): "Faster service calls" — if the timing record confirms the suite's two-at-once case misses its 60 s, the remedy is a change in the service that shortens its host calls (its own item, attended reinstall), not a suite option and not a skipped case.
- 2026-12-16, Q11 (linked-copy leftover): "Accept and report it" — a switch warden-<id>-nat left by the linked copy is not removed by the new driver; clean names it with the elevated commands and counts the build as not cleaned. This changes his 2026-12-11 sentence for that one object.
- 2026-12-16, Q4 (tool lines): "Add four tool lines" — go.mod carries four tool lines so warden.exe, the relay program, the executor and the suite build from the one pin with checksums in go.sum.
- 2026-12-16: "The others are all reasonable" — eleven small answers accepted as shown to him:
  Q2 setup with no network name is refused ("pass --network <name>"); Q13 the key is [driver.hyperv] cache_dir, absolute path, no flag;
  Q9 clean exits 1 after finishing the other builds, naming each build not cleaned; Q10 a VM appearing at reap's second read is reported, exit 1, not removed in the same command;
  Q3 describe's containerfile capability is ignore; Q7 only the construction path of the relay scripts moves; Q6 Alpine inputs pinned in a tracked lock file, the recipe stops on a 404 or digest mismatch;
  Q5 surface paths list cmd/warden-driver-hyperv/ plus the command and settings files; Q16 the image store stays on windows-desktop between rounds;
  Q12 the service's own-NAT branch and setup's create branch are recorded unknowns this round; Q14 he restarts windows-desktop before the first attended pass.
- 2026-12-16, Q8 (security paths): "Init and build scripts" — triggers.security gains the relay disk recipe's init and build scripts, not its inputs lock.
- 2026-12-16, f27 (what comments and test text say): "Reword going forward" — the comments, test names and test text f27 names state only what the code now does; what is already pushed is left as it is, with no history rewritten.
- 2026-12-16, f12 (an answer that does not decode): "Have ask make the four calls itself" — the driver's ask encodes, writes, reads the line and decodes with the protocol package's exported functions instead of calling the client's RoundTrip, so an answer that does not decode gets the reinstall fix of the ensure table; nothing under internal/service/ changes. This changes decision 33's "made of Dial and RoundTrip" and keeps its reason. The other options shown to him were changing the client and leaving one fix for both cases.
- 2026-12-17, the windows-hyperv round's case 3 (the driver refuses the suite's 16-character claim token; the contract gives the token no form): "Suite sends 64 hex" — the suite in buildwarden/buildwarden sends a token of 64 lowercase hex digits, as warden does; then a new core tag and this driver's pin moves to it. The driver's and its relay init's check stays as it is. The other option shown to him here and not chosen: the driver and its init accept any non-empty token without whitespace (recommended to him). The core change is item suite-claim-token-relay-vm, scoped by him in another sitting the same day, where driver-contract v1 also states the token's form; that item's note holds those decisions.
- 2026-12-17: "Keep whole, wait on it" — suite-claim-token-relay-vm stays one item (contract text and the suite's token together; a split into a suite-only item first was offered and dropped once its design had passed), and this item waits on it (`after`). After it merges: his tag, the pin moves, the round reruns attended.
- 2026-12-18 (finding f33, the init at the pin move): "Carry core's rules" —
  `tools/relay-disk/init` is core's `tools/relay-vm/init` at v0.7.0-dev.7,
  with its three rules on the relay VM's upstream interface, as built at
  c3e2293. The first copy at the new pin was made before he was asked.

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
- Fold, Q8: 'build scripts' is read as tools/relay-disk/build-uki.sh and
  tools/relay-disk/build-vhdx.sh; make-disk.sh, lock-inputs.sh, README.md
  and recipe_test.go are not security paths. Reason: the entry only fetches
  by the lock he left off, calls the two and installs their output, and the
  Makefile that calls it is already a security path (decision 109).
- Fold, Q15: the service item is filed only once the timing record confirms
  the miss, with Jeff, from that evidence. Reason: his answer is conditional
  on the record (decision 122).
- Fold, Q15: a miss on case 1(d) is recorded as a fail, not 'could not run';
  the service stays installed; this item has no passing native round until
  the service item merges and Jeff reinstalls; the round after is a full
  first round (decision 122).
- Fold and this pass, Q15: 'when the two-at-once number is over,
  qualification waits for the service item' is now marked [mine] in decision
  111, not [Jeff]. Reason: it follows from no skipped case and exit 0 only;
  his answer names the remedy, not what waits.
- Fold, Q15: the removal item waits for the service item as well (removal
  hand-over, note 18).
- This pass (replaces the fold's 'nothing asked of core'): Q15 settles
  choice 14's 'unless the numbers fail' for the two-at-once case only; one
  build alone over 60 s after the reordering goes to Jeff with the numbers
  and the remedy is his to choose (decision 122, What goes to Jeff).
- Fold, corrected this pass: on a miss in case 1(d), case 1(e)'s one warden
  clean still runs, then the round stops and case 21 runs; decision 122 and
  case 1 now say the same.
- Fold, Q11: the fix for warden-<id>-nat ends '; then run warden clean
  --driver hyperv', and the read for that switch is the same in run's
  teardown and reap as in clean (decision 69).
- This pass, Q11: the read for warden-<id>-nat is written into decision 60
  step 1 (one more line of the removal start, read only, named last in the
  outcome); for a build clean found by its VMs alone the fix stops at the
  two elevated commands and the line says nothing else of the build remains
  and a later clean will not find it. Reason: such a build has no work
  directory, so no later clean can find it.
- This pass: the removal routine takes a set of builds; clean passes all it
  did not skip, so the VM start and the read-back are one start each per
  sweep (decision 60).
- Fold, Q12: concurrency beyond the suite's two builds and case 17's eight
  requests is a third recorded unknown, marked [mine] (decision 120, U16).
- This pass: setup keeps today's check of --nat-prefix against the build
  link, taken from the setup request's vm.build_link, after the --host-ip
  check and before the elevation check, with its message and fix (decision
  51). Reason: the pseudocode had the check and no decision stated it.
- This pass: clean's 'removed' adds 1 when cache: true removed the cache
  directory. Reason: DRV-27 only says clean returns how many it removed, and
  warden counts its own cache the same way (decision 67).
- This pass: the cache is kept while any hyperv-build-*.lock in the kit's
  lock directory is held or cannot be tried, the linked copy's included,
  found by listing that directory. Reason: both copies use the same lock
  names and cannot be told apart, and a build not in the sweep still boots
  from the store (decision 106).
- This pass: limits for PowerShell starts not listed before: one default of
  60 s; 120 s for each of clean's three starts; the second read 10 s in
  run's teardown and 5 s in reap; image-prepare's guest-waiting starts get
  what is left of the 45 minutes. First values, to be set by the timing
  record (Defaults and fallbacks).
- This pass: the moved build-uki.sh exits 1 when the relay binary is missing
  and reads no RELAY_BIN; the path is fixed where make relay writes it.
  Reason: no silent building of a disk with no relay inside; the boot-test
  scripts stay in core (decisions 83, 93).
- This pass: a failed download that is not a 404 stops the recipe with its
  own line and fix (What a user sees, the recipe).
- This pass: the executor fix text reads "build it with 'make build' in this
  driver's source, which embeds warden-io", naming no repository or version
  (decision 14). A paragraph in decision 11 states how the pin stands under
  GLOBAL-12: a source requirement, checked only by lint on this repository's
  own go.mod, never at build or run time.
- This pass: the static tier needs no config file on windows-desktop, since
  it accepts the fixable refusal; only smoke and qualification must pass
  CONFORMANCE_CONFIG (decision 117).
- This pass: CI compares the embedded executor's buildwarden version with go
  list -m; the tagged Go test only holds that the bytes and Version() are
  not empty (decision 108).
- This pass: the shell test of the recipe uses a stub curl on PATH for the
  404 stop, a failed fetch and lock-inputs.sh in rewrite and --check mode;
  the install order failing midway is stated as untested (Tests).
- This pass: native case 18 runs the no-name setup with no config file in
  effect and adds 'setup --slots 4' through warden with the expected refusal
  (U9); preparation step 5's ping on an unattended round settles U29; case
  12 expects removed = 1.
- This pass: the too_many_networks fix prints the build-ID placeholder as
  words for the operator, since the switches are other builds'.
- This pass: the reap shortcut by recorded stage is no longer worded as an
  option held for him; it is listed under 'Ideas to save on his word'.
- This pass: the hand-over to the service item promises one ensure_network
  per build before the hyperv-network lock, and says its place relative to
  the disk and seed work may move under decision 71.

Build, first run:

- The profile's triggers: the design gives a narrow `triggers.security`; the
  trunk has since taken a wider list (PR #3, "Wide on purpose"), which
  covers every security path the design names, and is unchanged. For
  `surface` the trunk's `[cmd/, docs/]` did not cover the command and
  settings files of his answer Q5: the fix round adds
  `internal/hyperv/command.go` and `internal/hyperv/settings.go` (decision
  109). `native.prepare` and the `make-disk.sh --tools` check added.
- The pin comparison in CI: the design reads the executor's core version from
  a `dep` line of `go version -m`; the executor is built from core's own
  module, so the line is `mod`. The step accepts either.
- The recipe's source stamp takes the core version from go.mod's require
  line, not from `go list -m`: the same value, with no module lookup.
- The recipe's shell test is `tools/relay-disk/recipe_test.sh`, run by CI's
  `relay-disk` job and not by `make test` (decision 92: nothing runs the
  scripts in the fast gate). For its cases that reach a build, the two
  build scripts are stubs; the real build is the same job's next step.
- `lock-inputs.sh --check` compares each locked URL with the one the index
  gives: any difference is reported as a newer build.
- Texts the design does not give word for word, written in its style and
  listed in `docs/driver.md`: the PowerShell output-limit error; the
  no-hypervisor and no-module refusals; the NAT addressing refusals;
  setup's check lines; `could not look for the VM ...`; clean's
  `Not cleaned:` lines and its cache-kept error; reap's state-file
  mismatch; the recipe's `--check` and `--tools` lines.

Build, second run (the tier-0 list, case by case):

- Texts the design gives word for word and the first run had otherwise:
  doctor's row for a relay disk not beside the driver is `BLOCKED: not
  beside the driver (<dir>)`; setup's three rows carry the design's dots;
  a cache kept for a disk in use reads `VM <name> uses <disk>`, read by a
  start of clean's own that prints the VM beside each disk.
- Limits the first run had as one value: reap's second read has 5 s, run's
  teardown's 10 s; clean's listing, removal and read-back have 120 s each.
- The budget test needs a clock: the driver's waits on the service and the
  settle go through one timer of the Driver, which a test's clock passes.
  The PowerShell limits and the context's deadline stay the system's.
- The three-way process rule is one function over an interface of the
  system's handles, so its table (access denied, not gone after the wait)
  runs on every system; the Windows file only opens, reads, ends and waits.
- teardown_network answered with a code that is no answer to it (the six
  codes of the service's first checks, nat_unusable, too_many_networks,
  internal): the switch is not known, in host_failed's message and fix. The
  design's table has no row for them; the test holds a row for every code.
- A cache whose disks in use cannot be read is kept, with that reason.
- StopVM's script did not end on the done marker, so it always reported a
  failure, which image prepare ignores; it does now, and escapes the name.
- Doctor's output is tracked per host state in
  internal/hyperv/testdata/doctor/, paths written <relay> and <cache>.

Build, fix round after the first review (f1 to f18):

- No value in a script's text (f3). The design: no string from a request, a
  state file, the service or the host goes into a script. Built: every
  path, VM name, label and Notes reaches PowerShell on the start's standard
  input, one base64 line each, and the script reads them as `$wardenValues`;
  nothing is quoted or escaped any more. Standard input and not the start's
  environment, because the driver's own test holds one read of the
  environment (the refresh's child). What still enters a script's text is
  what the design lists: names from a build ID, a network name, switch Ids,
  setup's prefix and address. The real runner is tested with values with
  quotes, punctuation, newlines and non-ASCII text on windows-2025 in CI; the Hyper-V scripts that use it run
  first in the native round.
- A failed host read is a failure (f2), wider than the four reads the
  finding names: also a VM's state, the removal and the turning off of one
  VM, and the removal start's own reads of each VM. A VM is looked for by
  listing and filtering, not `Get-VM -Name`, which fails the same way for
  "not there" and "could not read". The removal start prints `unknown` for
  a VM or a `warden-<id>-nat` it could not read; both count as stayed. New
  text: `could not look for the switch warden-<id>-nat, which an earlier
  build may have left: <reason>`, fix `see whether it is there (Get-VMSwitch
  -Name ...); if it is, <the two elevated commands>; then run warden clean
  --driver hyperv`. The build VM's watcher now reads a state it cannot read
  as "still there", not as exited (f17's third point).
- Left as it is, for Jeff to see: the probe's and doctor's one host read
  still runs with errors silenced (a NAT listing that fails reads as no
  NAT). It is a prediction, the service decides; the finding does not name
  it. The parent chain of a disk in use still ends silently at a parent
  `Get-VHD` cannot read (f16): failing there would let one unrelated VM
  with a missing disk file block every prune and cache clean.
- clean and the cache (f1, f16): the sweep's locks are released before the
  cache check. The lock directory is listed with ReadDir, not a pattern; a
  directory that cannot be listed keeps the cache, reason `the builds' locks
  could not be listed: <error>`.
- clean's final fix (f7) ends `then run warden clean --driver hyperv again`
  only when a later clean finds one of the named builds; a build whose lock
  could not be checked counts as found again.
- setup (f10, f11), brought to the design's text: `--nat-prefix` given
  without `--host-ip` is refused also when the default address lies in it,
  the default prefix written out included. The message for that case is
  mine: `--nat-prefix <prefix> was given without --host-ip`; a prefix that
  does not hold the default address keeps the message it had. Setup's read
  of the host has 60 s, the default limit, as the design's list of limits
  says.
- Not built, for Jeff (f12): the ensure table's "for an answer that does
  not decode, the reinstall fix". Decision 33 makes `ask` of the client's
  `RoundTrip`, which returns a decode failure and a failed read as errors
  the driver can tell apart only by their text, and the driver never acts
  on a message. Telling them apart needs either a change under
  `internal/service/client` (an attended reinstall, decision 116) or the
  driver composing the round trip from the protocol package itself, against
  decision 33. Today a decode failure gets `check the service (...), then
  build again`.
- The reference (f5) has a section "Messages and fixes", and a test that
  reads the driver's source and fails for a `driver.Fixable` message whose
  leading text is not in `docs/driver.md`. It does not see a message that
  begins with a value or is passed whole.
- README (f8): the sentence naming a tag line for the driver is removed;
  nothing replaces it (decision 3).
- Not acted on: f13 (CI accepts any path ending in the driver's file name),
  f15 (prepareBase reads the system's clock), f18 (the tracked doctor
  output's pipe path). f17's other two points stand as built: the fallback
  text `the service did not answer about the switch ...`, now in the
  reference, and the order of outcomes (a late VM is named after the -nat
  line).
- The trunk moved during the round (the service's install item): merged in,
  no conflict; nothing under the service's paths is changed by this branch.

Build, fix round after the second review (f19, and notes f21 to f25):

- The setup commands in two fixes (f19). The design gives no text for the
  fix of a NAT that overlaps the build link or of a NAT prefix with no free
  address. Built: both name `warden setup --driver hyperv --network <name>
  --nat-prefix <prefix> --host-ip <an address in that prefix>` and the key
  to set, and, when the host has a NAT, its removal first (setup refuses a
  host that has another NAT, or the same one on another prefix). A test
  runs setup's checks of its arguments on every setup command the driver's
  source and `docs/driver.md` name.
- clean's final fix (f24) leaves out each build's step that is `warden
  clean` and nothing else, and ends by naming clean once. The design's fix
  for a `warden-<id>-nat` left behind, which ends `then run warden clean
  --driver hyperv`, stays whole on the build's own line. Not changed: the
  fix of a build found by its VMs alone whose switch stayed still begins
  `run warden clean --driver hyperv, or ...`; that text is decision 64's.
- setup (f25): a `--nat-prefix` given without `--host-ip` now gets `was
  given without --host-ip` whatever the prefix; before, a prefix that did
  not hold the default address got `--host-ip 192.168.240.1 is not inside`.
- The reference (f23) has the fix of a `teardown_network` the service
  answered with `timeout`; a test holds it and the two fixes of f19 against
  the driver's text. The test of a lock directory that cannot be listed
  (f22) requires that reason outside Windows.
- Left as it is, for Jeff (f21): the design does not say what the readers
  of a VM's state do when the state cannot be read. Today the build VM's
  watcher reads on, with no count and no line; the prepare's watcher ends
  the prepare on the first failed read; the prepare VM's removal prints
  `is still on the host` for a read-back that failed. f20 and f26 are not
  acted on.

Build, fix round after the third review (f28; f12 by Jeff's decision):

- clean's final fix (f28) leaves out only the `warden clean` steps a
  build's fix ends with; a clean step that other steps follow stays where
  it is, so a VM that stayed reads `run warden clean --driver hyperv; if it
  stays, from an elevated shell: Remove-VM -Name warden-build-<id> -Force;
  then run warden clean --driver hyperv again`. The design gives no text
  for the ending. Built beyond the finding's words: a final fix that is the
  ending alone reads `run warden clean --driver hyperv again`, with no
  `then`, also when the only build not cleaned is one whose lock could not
  be checked (its test expected the text with `then`). A fix where a clean
  step stands before another object's commands (a VM read late and a
  `warden-<id>-nat` left behind, in one build) keeps that step too: the
  code does not tell which later step refers to it.
- `ask` makes the four calls (f12). Not said by Jeff or the design: the
  message of an answer that does not decode, `the Hyper-V network service's
  answer for the network of build <id> is not one this driver reads:
  <error>`; a line longer than a response may be counts as such an answer,
  not as no answer; a request that could not be encoded is reported as
  before, with the fix that names the service to check. The teardown table
  and the service's states have no row for an answer that does not decode:
  `teardown_network` and the ping report one as before.

Build, the pin moves to v0.7.0-dev.7 (q2):

- `make pin-core CORE_TAG=v0.7.0-dev.7` moved `go.mod` and `go.sum` (the
  one require line and core's two checksum lines); the four tool lines and
  every other requirement are as they were. No driver code changes: the
  kit packages the driver imports did not change between the two tags.
- What the pin now brings: the suite sends a claim token of 64 lowercase hex
  digits (read in the pinned `conformance/driver/lifecycle.go`), so
  `RelaySeed.Validate` and the init's check stay as they are; the relay
  program binds DNS, HTTP, HTTPS and its control plane at its build-link
  address alone; `warden.exe`'s contract schema gives the token that form.
- The init. q2 offered leaving this repository's init as it was or carrying
  core's new rules; his answer names neither. Built: `tools/relay-disk/init`
  is again core's `tools/relay-vm/init` at the pin, byte for byte (decision
  82's table: a byte-identical copy at the pin; this repository had not
  changed it). It gains three INPUT rules on the upstream interface:
  established traffic and new TCP 8301 accepted, every other inbound flow
  dropped. `recipe_test.go` gains core's test of them. `xt_state`, which
  the rules use, was already copied by `build-uki.sh` and loaded by the
  init. The recipe's source stamp changes with the init and the core
  version, so a disk built before is reported stale.
- The design file carries the new pin in decision 6, decision 82, the
  defaults table and native case 2.
- The design named the prepare lock and its message but not where the
  command takes it; the code took it after the fetch. It is now taken
  before the store is read and held to the end (decision 102 says so now).
  After a download, by what fails (ed42353; decision 102 names only the
  sidecar's order, which holds):
  - the rename into place: the `.part` is removed; the base, its sidecar,
    the manifest and the layer cache are as before.
  - recording it (the manifest cannot be read or saved): the downloaded
    file, the sidecar under its name and its layer-cache entry are removed.
    Under an unchanged file name the manifest then names a base file that
    is absent, not one holding other bytes; the earlier bytes were already
    replaced by the rename. The next fetch downloads again. The design did
    not say what this leaves; removal is what a `--sha256` mismatch already
    does.
  - the sidecar, now written last: the new base is in place and the
    manifest and layer cache record its hash, size and ETag; the sidecar is
    removed if it can be (one that cannot be removed keeps what it held);
    the fetch returns the error. With `--source`, `--force`, `--sha256` or
    no base the command fails; on a refresh it prints the warning and
    prepares from the base, which is the recorded one. Nothing reads the
    sidecar.

## The native round after the prepare-lock fix

Round 2 at c3e2293 failed at case 8: a forced prepare's download ran outside
the `hyperv-prepare` lock. The fix is dfe382c. For the next round:

- Changed since c3e2293 (`git diff --name-only c3e2293 dfe382c`):
  `docs/driver.md`, `internal/hyperv/evalimage.go`, `imageprepare.go`,
  `prepare.go`, `reap.go` (two comments), `prepare_test.go` and the new
  `preparelock_test.go`.
- The round is attended: cases 15, 18, 19 and 20 need Jeff, and an
  unattended round cannot run them, so cannot record the pass.
- No service reinstall in the preparation (case 20 has Jeff uninstall and
  install the service inside the round). Decision 116 forces one when the diff from the head
  installed (c3e2293, sha256 9e83d11e) names anything under
  `internal/service/`, `cmd/warden-hyperv-service/`, `go.mod`, `go.sum` or
  the `Makefile`; it names none. Preparation step 5 is the hash check and
  `request ping`.
- Not a full first round: decision 122's "full first round" is the round
  after a reinstall, and there is none. By decision 121 this is a fix
  round: the preparation, `make conformance-smoke`, case 4, case 21 and
  each case the fix can reach. The fix reaches case 8 (two prepares at
  once), case 13 (the detached refresh: a build's check now finds the lock
  held during a fetch too) and case 12 where it cleans the cache (kept
  while a prepare fetches). The timing record does not rerun under 121: no
  code of the probe, standup, teardown or reap changed.
- Cases 9 to 20 have run at no head, so each still owes its first run; the
  design has no rule that counts them from an earlier round. Cases 15, 18,
  19 and 20 are attended (A).
- Case 8, as fixed: `image prepare --force` takes the lock before its
  download; a second `image prepare` started during the download prints
  the two lines, exits 0, downloads nothing and creates no VM; the first
  finishes and its layer becomes active.
- The store holds a leftover of round 2's failed prepare:
  `images\26100.1742...en-us.vhdx.part` (11686379520 bytes). While the
  media keeps that file name, the next download creates the `.part` anew
  over it (`os.Create` in `downloadVerified`), then renames it into place,
  or removes it if the download fails: case 8's forced prepare consumes
  it. Under another file name no driver command touches it. Removing it
  before the round is harmless and not needed.
- Since ed42353 the diff from c3e2293 also names `evalimage.go`,
  `preparelock_test.go` and `docs/driver.md` again and none of decision
  116's paths. Cases 1 to 3 and 5 to 7 stand on the round at c3e2293
  (decision 121: only reachable cases rerun).

## Not built yet

Nothing of the design's tier-0 list. Three of its cases run on windows-2025
only, in CI: the real process code against a child, the real PowerShell
runner (output, a failed script, its limit, its context), and the tagged
executor test.
