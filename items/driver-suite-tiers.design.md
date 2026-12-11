# driver-suite-tiers: the driver suite gains a smoke tier and a qualification tier, design

The driver conformance suite sends only `capabilities.guest_os[0]`
(`conformance/driver/probes.go:31`, `lifecycle.go:337`), carries one POSIX script staged as
`build.sh` (`lifecycle.go:221-234`, `:320`), never reads `relay-started.guest_os`, and has one
size. This item gives it a guest option and a smoke option, a script per guest family, and two
contract requirements it then checks; vz's guest list becomes `darwin` in the same change.

Each decision is marked: **[Jeff]** is the brief, the note's "Decided by Jeff" or his answer
to a question; **[mine]** is decided without Jeff.

## Decisions

1. **[Jeff]** The brief's approach. "The suite gains a guest option and a smoke option; the
   full run stays the default. It carries a built-in script per guest family: shell for linux
   and darwin, PowerShell for windows. The driver contract gains two requirements the suite
   then checks: a driver asked to check a build for a listed guest either accepts it or refuses
   with a fixable error before creating anything, and an unlisted guest is refused; and the
   guest a driver reports running equals the guest it was asked for (today it MAY differ). In
   the same change vz's guest list becomes darwin, the guest it runs and already reports, so
   the new check and the list land together. The tiers are named smoke and qualification, as
   the relay's are. All of it is tested against the fake driver, the container driver and vz,
   the only driver binaries that exist; it binds hyperv once it is a binary."
2. **[mine]** Contract v1 is edited in place; there is no version 2. Decided from the
   standard: GLOBAL-08 says the contract "may change in any release with no deprecation
   window, and a change to it updates its specification and its suite in the same change"
   (`docs/development/global.md:159-161`); v1's status is "Unstable"
   (`specs/driver-contract/v1.md:15`); and DRV-79 to DRV-83 were added to v1 in place (commit
   c91e2661). The Versions text says that changing a meaning changes the version and, in the
   same paragraph, that version 1 "may change in any release" (`v1.md:1263-1267`): the second
   sentence governs until 1.0. The schema does not change: `guest_os` values are free strings
   (`v1.schema.json:323-329`, `:585-588`). Tier 1's `seam-contract` check is met, since
   `driver/drivercmd/` and `v1.md` change together (`tools/tier1/rules.yaml:123-127`).
3. **[Jeff]** The two requirements are one new number and one rewritten in place:
   - New, placed before DRV-44: "**DRV-84.** A driver MUST check `start`'s `guest_os` against
     its `capabilities.guest_os` before it creates anything, in a probe of `run` and in a
     build alike. A value it does not list MUST be refused, before any check of the host,
     with a `fixable` error that names the value. A value it lists MUST be accepted, or, when
     this host or this configuration cannot run that guest, refused with a `fixable` error."
   - DRV-44 (`v1.md:512-515`), its first sentence only: "**DRV-44.** `relay-started`'s
     `guest_os` is the guest the environment really runs, and selects the bootstrap config
     the collector serves; it MUST equal `start`'s `guest_os`."

   DRV-84 says three things the brief's sentence does not: it binds a build as well as a
   probe, it puts the refusal of an unlisted guest before any check of the host, and it has
   the error name the value. Why: without the last two the suite cannot tell the refusal of
   an unlisted guest from a host's refusal where the driver cannot run at all, which is where
   the static tier runs (decision 8). The three go past the brief's sentence; Jeff has seen
   them and accepted them, as a departure from it.

   The row of `capabilities.guest_os` (`v1.md:396`) becomes "The guest OS values the driver
   runs, and so the ones the orchestrator accepts for it; the first is sent when none is
   asked for". In "Requirements that are not machine-checked" the DRV-44 row (`:1289`) reads
   "DRV-44 (`guest_os` is the real guest) | The suite checks that the guest reported is the
   one asked for; it cannot see which guest runs". No row is added for DRV-84: the suite
   checks both halves (decisions 8 and 9). DRV-30 (`:330-333`) already obliges a probe to
   "make the checks it would make before doing any work, create nothing", so the new text is
   only what DRV-30 does not say. **[mine]** DRV-44's wording and the two rows: that the
   reported guest MUST equal the one asked for is the brief's; the sentence and the rows
   are what follows from it in the specification's text.
4. **[mine]** The kit makes DRV-84's list check, once, for every driver that runs through
   it: in `driver/drivercmd`, after the flags and keys are read and checked, so a bad flag or
   key is still reported first (`drivercmd.go:302-306`), and before `Preflight` or `Run` is
   called (`drivercmd.go:376-392`). An empty `guest_os` is not a listed value and is refused
   like any other; the schema already requires it (`v1.schema.json:585-588`). The check also
   runs for the three linked drivers, because `warden` calls them through `drivercmd.Call`
   with the row's list (`cmd/warden/linked.go:168-176`, `:210-215`; the probe at
   `main.go:523`, the build at `buildseq.go:560`). Their rows list every value `warden` can
   send them (`main.go:220-238`, `buildseq.go:514-515`), so no message of theirs changes.
   firecracker's own check (`driver/firecracker/driver_linux.go:97`) stays; the linked copies
   are not edited. Two fixtures that send no guest through `Call` gain one, with what they
   expect unchanged: `driver/drivercmd/settings_test.go:572-573`, and the linked driver of
   `cmd/warden/buildseq_test.go:184-191`, which gains a list as well.
5. **[Jeff]** `warden` gains no check that the guest a driver reports is the one it
   asked for. It goes on choosing the bootstrap config by the reported value
   (`cmd/warden/buildseq.go:629-633`), as today; a driver that breaks DRV-44 is the suite's
   to catch. Why: only the suite checks it (Jeff); the brief names no change to `warden`
   here.
6. **[Jeff]** The options are `--guest <os>`, repeated, and `--smoke`. `--guest` selects
   the guests whose lifecycle runs. With none given, a `--smoke` run takes the first listed
   guest ("the most common guest") and a full run takes every listed guest, in the listed
   order. A full run of every listed guest is the qualification tier; `--smoke` with the
   default `--tier all` is the smoke tier. A full run of fewer guests than the driver lists
   is labelled `full`, not `qualification`, and a listed guest left out is reported `not
   selected`, never `not run`. Why the default differs: the two use cases say so, and a
   qualification that needed its guests typed could miss one, which is what the item exists
   to stop. A `--guest` the driver does not list is refused with exit 2 and a message
   naming the flag. **[mine]** Three things his answer does not hold:
   - Refused the same way: `--smoke` or `--guest` with `--tier static`, which runs no
     lifecycle for them to narrow; and `--image`, `--base-image` or `--exit-script` with
     more than one guest selected, since those three values belong to one guest. Why:
     ignoring the flag, or giving one guest's image to another, would be silent.
   - `--config-file` and `--driver-arg` are the host's and apply to every guest.
   - Both tier names need the default `--tier all`, since each includes the static tier
     and its `guests` check. A `--tier lifecycle` run is labelled `lifecycle only`, with
     `, smoke set` under `--smoke`; its guests, verdicts and exit code are as with `all`.
7. **[Jeff]** The smoke set is five lifecycle cases. A case is in the set by its name,
   as in the relay's (`m2-relay-appliance.design.md:151-152`); a case has no tier field, and
   the suite gains no `--case` option: not in the brief.
   - `probe`: this host can run the guest; it is also what decides "not run" (decision 10);
   - `sequence`: one build end to end with the messages in the contract's order, and the
     reported guest;
   - `success`: the script's output and exit code arrive and the ledger verifies;
   - `stop`: the ordinary end at each of the three points leaves nothing;
   - `kill`: the crash path, `reap` after a killed driver, the leak that costs most.

   That is eight builds for a guest: `sequence` 1, `success` 1, `stop` 3 and `kill` 3, one
   at each point (`lifecycle.go:847`, `:870-876`); with `--config-file`, `kill` runs its
   three variants at each point (`:964-968`) and the set is fourteen. Left to qualification:
   `inputs`, `failure` (the exit code is carried by the relay and the executor, not the
   driver), `end of input`, `orphaned`, `reap`, `diagnostics`, `two at once`, `clean`,
   `keep`, `shell`, `exited`, `doctor`. `--skip` removes a case from either set, for every
   guest, as today (`lifecycle.go:120`). The static tier has no smoke subset: it runs whole
   in both, it needs nothing of the host.
8. **[Jeff]** The boot-free shape check is one new static check, `guests` (DRV-84,
   DRV-30, DRV-31), after `probes`. For each listed guest it probes `run` with that
   `guest_os` and wants exit 0 with `stopped`, or exit 1 with a `fixable` error, within
   30 s, and nothing created. Then it probes with the value `conformance-unlisted` and wants
   exit 1, a `fixable` error whose text holds that value, and nothing created. It runs for
   every listed guest in both tiers and on any host. On a host that cannot run the driver at
   all (vz's stand-in off an Apple Silicon Mac, or an unsigned build on one) each listed
   guest's probe is the driver's `fixable` platform refusal, which passes, as the `probes`
   check passes there today (`static_test.go:133-151`); the unlisted guest is still refused
   by name, because DRV-84 puts that check first. So off its host the check shows the list
   is honoured and no guest ends in an `internal` error, and nothing about whether a guest
   runs.
9. **[mine]** Where the lifecycle checks the two requirements. Reported equals asked is
   checked where every build passes: when the suite reads `relay-started`
   (`lifecycle.go:572-576`), a `guest_os` other than the one it sent fails the case with
   both values; `sequence` names DRV-44. The `probe` case names DRV-84 and gains a second
   step, run when the guest's probe passed: a real `start` (with `build_id`, `claim_token`
   and `state_file`) that carries `conformance-unlisted` must exit 1 with a `fixable` error
   holding that value, send no `relay-started`, and leave nothing in the temporary
   directory (`leftIn`, `lifecycle.go:700-716`). A conforming driver boots nothing for it.
10. **[Jeff]** "Not run" is decided by the guest's
    `probe` case and by nothing else. A probe the driver refuses with exit 1 and a `fixable`
    error makes the guest `not run`: its other cases are not started and its verdict line
    carries the driver's message and fix. The contract gives the suite no way to tell why:
    the same refusal is a host that cannot run the guest, a bad `--driver-arg` or config
    file value (DRV-68, `v1.md:1247-1250`; the lifecycle probe carries both,
    `lifecycle.go:335-349`) or a missing image (`driver/vz/driver.go:303-309`). So `not run`
    means "the driver refused this guest's probe with something the caller can fix", and
    the message says what. Any other non-zero probe is a failure, as today
    (`lifecycle.go:718-729`). With `--skip probe` the cases run. The exit code is 0 when no
    check failed and every selected guest passed, 1 when a check failed, 2 for a refused
    command line, and 3 when no check failed and a selected guest was not run. Why 3: a
    not-run guest is neither a pass nor a fail, and exit 0 would turn a CI job green on a
    host where nothing ran.
11. The scripts.
    - **[Jeff]** `linux` and `darwin` get the sh body; `windows` gets the PowerShell body.
    - **[Jeff]** A selected guest of any other value is refused, exit 2: the suite has
      no script for it. Why: the brief names three, and running sh in a guest the suite
      knows nothing of would be a silent fallback. **[mine]** The refusal is of the whole
      run, before anything runs, and only when the lifecycle tier runs: `--tier static`
      selects no guest and never refuses for it. So a driver that lists such a guest has
      its default full run refused, and is run with `--guest` naming the others; that
      guest is then `not selected`, and its `guests` check still runs.
    - **[Jeff]** The `exited` case has no built-in script for `windows`: without
      `--exit-script` it fails for that guest and says to give one or `--skip exited`. For
      the others its script is today's (`lifecycle.go:1220`). Why: no driver binary boots a
      Windows guest, so a built-in one could not be proven in this item;
      hyperv's conversion brings the script it proves.
    - **[mine]** The sh body is staged as `build.sh` and the PowerShell body as `build.ps1`,
      the names `warden` uses for a guest asked for by flag (`driver/session.go:857-861`).
      No driver reads the staged name, and a Windows guest names and runs what it fetches as
      PowerShell whatever the host called it (`cmd/warden-io/platform_windows.go:196-209`).
      The PowerShell body does what the sh body does, line for line: the `# stub: output`
      line, the marker, `warden-io fetch` of the input with its failure ignored, with sleep
      the `# stub: sleep 1h` line and a 3600 s sleep, then the `# stub: exit <n>` line and
      `exit <n>`. `stubrelay` does not change: it reads only lines that start `# stub:`
      (`stubrelay/main.go:169`), and `#` starts a comment in both languages. The suite gains
      no `--script-dir`: not in the brief.
12. **[mine]** The fake's `describe` is unchanged: it lists `linux`. A variable makes it
    list a second guest, `windows`, for the tests of the guest loop, the PowerShell staging
    and "not run", which otherwise have no tier-0 test (TEST-05); so no existing test of
    the fake or of `warden` (`cmd/warden/e2e_test.go:150`) sees another list. The fake
    checks `start.guest_os` by hand as DRV-84 says and reports the guest it was asked for
    (it reports `"linux"` always today, `fake/run.go:155`). It gains four faults (it accepts
    an unlisted guest in a probe and a build; it accepts one in a build only; it refuses a
    listed guest with an `internal` error; it reports `linux` whatever was asked) and a
    variable that makes it refuse one listed guest, at the probe and at the start, with a
    `fixable` error, as a host that cannot run it.
13. **[Jeff]** vz's `capabilities.guest_os` becomes `["darwin"]` (`driver/vz/command.go:37`).
    `image_os` stays `macos`: it follows from his line that standardizing `macos`/`darwin`
    is not filed.
14. **[Jeff]** `warden` checks every `--guest-os` against the selected driver's list:
    the describe's, or the linked row's (`cmd/warden/linked.go:104-131`). That is the rule
    it has today for a driver it does not ship (`cmd/warden/main.go:221-226`); the fixed
    rule for the bundled drivers (`:228-238`) goes. Why: the fixed rule says "want linux or
    windows" and vz now takes neither, and a rule for vz alone would be one more special
    case. The values each driver accepts do not change, except vz's; the messages do. The
    brief does not name this change. The rule is for now: once every driver is split out,
    the check is delegated to the drivers (Jeff).
15. **[mine]** The usage of `--guest-os` (`cmd/warden/main.go:116-117`) becomes `guest
    OS for VM drivers: linux, windows (qemu, hyperv) or darwin (vz); default per driver`.
    It was shown to Jeff with decision 14's answer, and not asked alone.
16. **[Jeff]** `integration.yml`'s container step (`:56-59`) runs the suite twice with
    the flags it has: first with `--smoke`, then as today, which is the container driver's
    qualification. The builder reports both steps' times from the PR's run: the job's limit
    is 45 minutes (`integration.yml:37`), and a longer one, if needed, is one more line of
    that workflow. **[mine]** No Make target is added or changed: `DRIVER_CONFORMANCE_FLAGS`
    carries `--smoke` and `--guest` (`Makefile:60-68`). The exit codes are the built
    command's. `make driver-conformance` runs it with `go run`, which exits 1 for any
    non-zero code, and make then exits 2, so through make a not-run guest and a failed check
    are the same failure, told apart by the verdict lines only. A caller that needs the code
    builds the command and runs it.
17. **[Jeff]** `--tier static|lifecycle|all` keeps its name and meaning. The text calls
    static and lifecycle the suite's two tiers, as TEST-05 and the specification do, and
    smoke and qualification the two tiers of a run.
18. **[Jeff]** Not in this item: hyperv's list, the suite's move, the driver repositories'
    workflows and release gates, image preparation per image OS, the relay's tiers.
19. **[mine]** The linked rows of qemu, hyperv and firecracker
    (`cmd/warden/linked.go:102-135`) do not change. They are not driver binaries, so the
    suite does not run against them, and DRV-84 and DRV-44 bind each at its conversion, as
    the brief says for hyperv; until then hyperv's row still lists `linux, windows`.

## How it works

One repository, buildwarden/buildwarden, `feat/driver-suite-tiers` to
`program/componentization`, one PR.

The run. `driver-conformance` reads `describe`, then refuses a bad command line (decisions 6
and 11). It prints the run's line, runs the static tier, whose `guests` check covers every
listed guest, and then the lifecycle once per selected guest:

    for guest in selected:
        probe run with guest_os = guest
        exit 1 and fixable      -> verdict "not run", next guest
        a start with guest_os = conformance-unlisted must be refused (DRV-84)
        for case in (smoke set | all cases) minus --skip, minus probe:
            every start carries guest_os = guest and the guest's script, staged under its name
            at relay-started: reported guest != guest -> the case fails (DRV-44)
        verdict "pass" when no case failed, else "fail"
    print one verdict line for every listed guest

A case that hangs ends the tier for every guest after it, as it ends it today
(`lifecycle.go:122-123`). Guest selection, the verdicts and the exit code are computed in the
`driverconformance` package, where they are tested beside `lifecycle_test.go`; the command
parses flags, prints and exits.

The kit. `drivercmd` refuses a `start` whose `guest_os` the driver's `Describe` does not list,
probe or build, before the driver's own function runs (decision 4). The container driver, vz
and the linked drivers get the check by running through the kit; none has new code for it.

vz. Its list is `["darwin"]`. `warden` sends the first listed guest when `--guest-os` is not
given (`cmd/warden/buildseq.go:514-515`), so a vz build now carries `guest_os: "darwin"` with
no change there; the driver does not read the field (`driver/vz/command.go:73-82`) and reports
`darwin` as before (`driver/vz/driver.go:283`). A `darwin` request is staged as `build.sh`,
as an empty one was (`driver/session.go:857`).

Places that change for vz: `driver/vz/command.go:37`; `driver/vz/command_test.go:31`; the
goldens `staged-vz` (line 19), `request-vz` (line 308) and `refusals` (line 23) for the
windows refusal; `docs/book/src/guide/cli.md:43`, `configuration.md:404`, and the vz section
of `drivers.md`. `request-vz.golden`'s `GuestOS` lines show the flag, which stays empty, and
do not change.

Places that change for `warden`'s rule and usage (decisions 14 and 15): `validateGuestOS`
and the flag's usage in `cmd/warden/main.go`; the goldens'
refusal lines for the other drivers, `staged-container:43`, `request-container:244`,
`staged-firecracker:44`, `request-firecracker:308` and `refusals:25` and `:27`; `help-build:24`
and `help-shell:18`; `docs/book/src/guide/cli.md:24`.

Documents changed with the code: `specs/driver-contract/v1.md` (decision 3);
`docs/book/src/concepts/overview.md:59-61` (the driver checks its flags and keys, then the
guest against its list, then makes its preflight); `docs/development/testing.md` (TEST-05's
paragraph on the driver suite gains the two tiers of a run and where each runs);
`CONTRIBUTING.md:60`; `docs/book/src/contributing/structure.md:207`;
`docs/book/src/guide/drivers.md:64-70`; the command's own usage comment; and the Makefile's
comment.

## What a user sees

`driver-conformance` (a contributor's or a driver author's tool):

- `--guest <os>`: "a guest OS whose lifecycle runs (repeated; default: with --smoke the
  first the driver lists, otherwise every one it lists)".
- `--smoke`: "run the smoke set of the lifecycle tier: probe, sequence, success, stop, kill".
- Refusals, exit 2, each prefixed `driver-conformance:`:
  `--guest "plan9": the driver lists linux, windows`;
  `--smoke narrows the lifecycle tier, which --tier static does not run` (and the same line
  for `--guest`);
  `--image is one guest's; with more than one guest, run once for each with --guest` (and
  for `--base-image` and `--exit-script`);
  `guest "freebsd": the suite has no build script for it (it has one for linux, darwin and
  windows)`. This last one refuses the whole run, for a guest named by `--guest` or
  taken by default, and never with `--tier static`; `--guest` naming the driver's other
  guests runs them.
- First line of output when the lifecycle tier runs. With `--tier all`: `run: smoke; guest
  linux`, or `run: qualification; guests linux, windows` when every listed guest is
  selected, or `run: full; guests linux` when not. With `--tier lifecycle`: `run: lifecycle
  only; guests linux, windows`, or `run: lifecycle only, smoke set; guest linux`. With
  `--tier static` the line is not printed.
- A lifecycle line names its guest: `ok   lifecycle[linux]: stop (DRV-24, DRV-49)`. Under
  `--smoke` a case outside the set prints no line. Static lines are unchanged, with one
  more: `ok   static: guests (DRV-84, DRV-30, DRV-31)`.
- The `exited` case for `windows` without `--exit-script`: `FAIL lifecycle[windows]: exited
  (DRV-48): the suite has no script that ends a windows guest; give --exit-script, or --skip
  exited`.
- Last lines when the lifecycle tier runs, one for every listed guest, in the listed order:
  `guest linux: pass`, with ` (skipped with --skip: shell, exited)` when cases were
  skipped by `--skip`; a case that skips itself, as today for a capability the driver
  does not list, adds nothing to the line;
  `guest linux: fail`;
  `guest windows: not run: <the driver's message and fix>`;
  `guest windows: not selected`.
  With `--tier static` none is printed, and the exit code is 0 or 1.
- After a case hangs, each later case of that guest and of the guests after it prints today's
  `FAIL ...: not run: the <case> case hung`; those guests' verdicts are `fail`, and the
  command exits 1.
- Exit codes of the built command: 0, 1, 2 as today, and 3 (decision 10). A guest left `not
  selected` does not change the code. Through `make driver-conformance` any non-zero code is
  make's failure (decision 16).
- A changed result for an existing run: a driver with one guest on a host that cannot run it
  (vz off a Mac, or with a bad `--driver-arg` or no image) prints `FAIL lifecycle: probe`
  and exits 1 today; it prints `guest darwin: not run: ...` and exits 3.

`warden`:

- `warden build --driver vz` is unchanged in what it prints and writes; its `start` now
  carries `darwin`.
- `warden build --driver vz --guest-os darwin` is accepted; before, it was `invalid
  --guest-os "darwin" (want "linux" or "windows")`.
- `warden build --driver vz --guest-os linux` was accepted and ran a macOS guest. It is now
  refused before anything is made, exit 1: `invalid --guest-os "linux" (driver "vz" takes
  darwin)`.
- A `--guest-os` the selected driver does not list reads `invalid --guest-os "<value>"
  (driver "<name>" takes <its list>)` for every driver, exit 1 as before. It replaces
  `--guest-os windows is currently only supported by --driver qemu or --driver hyperv` (now,
  for example, `invalid --guest-os "windows" (driver "container" takes linux)`) and `invalid
  --guest-os "plan9" (want "linux" or "windows")`.
- `--help` of `build` and `shell` shows decision 15's usage; the guide's two flag tables say
  the same, and `cli.md:43` adds that `--driver vz` runs `darwin` guests only.
- `warden-driver-vz describe` prints `"guest_os":["darwin"]`. `warden driver list` does not
  show guests (`cmd/warden/driverlist.go`) and does not change, nor does `driver.json`.
- Another orchestrator that sends vz, or any kit driver, a guest it does not list gets exit
  1 and a `fixable` error: `guest_os "linux" is not one this driver runs (darwin)`.

Unchanged: every config key, the ledger, the environment metadata (vz's stays `macos`,
`driver/vz/environment.go:36`), and which `--guest-os` values container, qemu, hyperv and
firecracker accept.

## Defaults and fallbacks

Added:

- `--guest` unset: the first listed guest under `--smoke`, every listed guest otherwise.
- `--smoke` unset: every lifecycle case (the full run, as today).
- A `fixable` refusal of a guest's probe makes the guest `not run`, not failed, whatever
  the driver refused: the host, a flag, the config file or the image.

Not added: a script for a guest value other than `linux`, `darwin` and `windows` (refused),
and an `exited` script for `windows` (the case fails without `--exit-script`).

Kept, and relied on:

- `warden` sends `capabilities.guest_os[0]` when no guest is asked for; for vz that is now
  `darwin`.
- The suite's collector serves no bootstrap config, for every guest
  (`lifecycle.go:324-325`); the guest then appends to its trust store.
- The `exited` case's built-in script for `linux` and `darwin` (`lifecycle.go:1220`).
- `--tier all`, `--case-deadline`, the 60 s teardown wait, and `--skip` of a name that is
  not a case doing nothing.

## Security

No relay, collector, ledger or bootstrap code changes, and the build link is not touched.
What changes is the contract's rule for one value. `relay-started.guest_os` selects the
bootstrap config the collector serves, the guest's trust mode
(`cmd/warden/buildseq.go:629-633`). Today a driver MAY report a guest other than the one
asked for; after, it MUST report the one asked for, and MUST refuse one it does not list
before anything is created. `warden` does not enforce the new MUST: it goes on trusting the
driver's report, as today, and the suite is what catches a driver that breaks it (decision
5). So the posture toward a conforming driver is narrower, and toward a
non-conforming one it is what it is today. Because the value picks a trust mode, the
`security` trigger is raised at the design mark, on that doubt.
`.github/workflows/integration.yml` gains one `run` step with no secret, permission or
trigger changed, a path that raises the same review.

## Tests

In `make test`, on every platform:

- Use case 1 (smoke): the lifecycle against the fake, listing two guests, with `stubrelay`
  under `--smoke` runs exactly the five cases for `linux`, prints no line for the others,
  and reports `windows` `not selected`; the static tier's `guests` check passes against the
  fake, the container driver (with and without a runtime) and vz built for the host
  (`static_test.go:94-151`); under the fake's accept-an-unlisted-guest fault and under its
  `internal` fault `guests` fails.
- Use case 2 (qualification): the full lifecycle against the fake listing two guests runs
  every case for `linux` and for `windows`, the run's line says `qualification`, and each
  verdict is `pass` (`exited` is skipped under `stubrelay`, as today); with `--guest linux`
  the line says `full`, `windows` is `not selected`, exit 0. With the fake's variable set
  for `windows`, that guest is `not run` with the fake's message, `linux` passes, and the
  exit code is 3; with `--skip probe` as well, `windows`'s cases run and fail, exit 1. Under
  the `internal` fault a lifecycle run of that guest has `probe` FAIL, verdict `fail`, exit
  1, not `not run`. A bad `--driver-arg` against the fake gives `not run` with a message
  naming the flag, exit 3. Under the reports-`linux` fault a `windows` run fails at
  `relay-started` naming DRV-44. Under the build-only fault the `probe` case fails naming
  DRV-84 while `guests` passes. The lifecycle against vz built for the host reports
  `darwin` `not run` and creates nothing.
- Use case 3 (a Windows guest): the fake's `windows` runs above are staged as `build.ps1`
  and played by `stubrelay` from the PowerShell body's `# stub:` lines. The body itself is
  run by the host's own `powershell.exe` on Windows, with a stand-in `warden-io` first on
  `PATH`, and must print the marker and exit with the code asked for; the sh body likewise
  by `/bin/sh` elsewhere. Without `stubrelay`'s skip, the `exited` case for `windows` fails
  with decision 11's line, and runs the given script with `--exit-script`. No Windows guest
  runs either body in this item: no driver binary boots one.
- The command line: each refusal of decisions 6 and 11, with `--tier static` against a
  driver that lists a guest the suite has no script for not refused; the run's five
  labels, the two of `--tier lifecycle` among them; and each exit code, in the package
  (How it works).
- The kit: an unlisted guest and an empty one are refused in a probe and in a build, before
  `Preflight` and `Run`, by name; a bad flag or key is still reported before the guest. For
  each linked row, a probe through `callLinkedRun` with no guest asked for and with each
  value the row lists gets past the kit's check.
- `warden`: vz with `--guest-os` `darwin`, `linux` and `windows`; a value off the list for
  container, qemu, hyperv and firecracker; the goldens above; and a vz `start` that carries
  `darwin`.
- `make lint`, and `GOOS=darwin`, `GOOS=linux` and `GOOS=windows make lint`.

In CI: the `integration` workflow runs the smoke tier, then the qualification,
against `dist/warden-driver-container` with docker (decision 16); the done-when is that run,
green.

On host `macos-vz`, unattended (no sudo; it uses the image the Mac already has), at the
pushed head after `make build`:

1. `dist/warden-driver-vz describe` lists `guest_os` `["darwin"]`.
2. Smoke: `make driver-conformance DRIVER=dist/warden-driver-vz
   DRIVER_CONFORMANCE_FLAGS=--smoke`, with no other flag, exits 0, prints `run: smoke;
   guest darwin`, the whole static tier with `guests` ok, the five lifecycle cases ok as
   `lifecycle[darwin]` lines, and `guest darwin: pass`.
3. Qualification: `make driver-conformance DRIVER=dist/warden-driver-vz` with no
   `DRIVER_CONFORMANCE_FLAGS`, the command of k2-vz-binary's evidence
   (`evidence/k2-vz-binary/macos-vz-829dcf93cd26.md`, case 3), exits 0 and prints `run:
   qualification; guests darwin`. The lifecycle has the same cases with the same results
   as there, each line now `lifecycle[darwin]`: 14 ok (`probe`, `sequence`, `success`,
   `inputs`, `failure`, `stop`, `end of input`, `orphaned`, `kill`, `reap`, `diagnostics`,
   `two at once`, `keep`, `doctor`), and `clean`, `shell` and `exited` skip themselves,
   since vz lists none of the three. No `--skip` is given, so the last line is `guest
   darwin: pass` with nothing after it.
4. Not run: the suite built with `go build -o "$TMPDIR/driver-conformance"
   ./conformance/driver/cmd/driver-conformance`, run with `--driver` a copy of the vz driver
   built with `go build` and not signed, exits 3 with `guest darwin: not run:` and the
   entitlement message, and leaves nothing in the temporary directory.
5. `warden`: `dist/warden build --driver vz` and again with `--guest-os darwin` each run to
   the end and `warden inspect` verifies the ledger; `--guest-os linux` and `--guest-os
   windows` are refused with the lines above, exit 1, and no output directory is made.
