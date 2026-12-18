# hyperv-service-fewer-starts

## What and why

The Hyper-V network service starts a new PowerShell process for every host
call, about 2.5 s each whatever the script does. `ensure_network` makes ten
(about 24 s) and `teardown_network` three (about 8 s), and the service runs
one operation at a time, so builds started together queue. On windows-desktop
the second of two builds reached relay-started at 57.3 s against the suite's
60 s (`evidence/k3-hyperv-binary/windows-hyperv-46525d7c88ce.md`, case 1(d)),
and a build that fails after its network exists reports late because its
teardown queues too. Of the ten starts of `ensure_network`, nine are reads and
three repeat earlier ones.

The fix: one constant read script returns everything `ensure_network` judges
in one start. The operation becomes read, create the switch as its own start,
read again: three starts for ten. `teardown_network` is shortened the same way
as far as its count-and-remove rule (HVS-25) allows.

## Decided by Jeff

- 2026-12-16 (k3-hyperv-binary, Q15): "Faster service calls" — the remedy for
  two builds at once is a change in the service that shortens its host calls,
  its own item with an attended reinstall, not a suite option and not a
  skipped case.
- 2026-12-17: "Let's prioritize the faster service calls now".
- 2026-12-17, the approach: "Script merge now, native as a later item" — one
  read script, the create as its own start, the read script again; native COM
  or WMI calls in place of PowerShell are a later item of their own.
- 2026-12-17: "Brief is right", to this brief:
  - Use cases: two Hyper-V builds started together both reach relay-started
    well inside 60 s; a build that fails after its network was made reports
    promptly even while another build's network is being made; a native
    session runs the suite's two-at-once and clean cases with room to spare;
    one build waits about half as long to start.
  - Out of scope: native host calls; a long-lived PowerShell process; serving
    more than one operation at a time; skipping or caching the NAT's
    read-back; any driver change, including the relay start under the
    driver's shared lock; the protocol, the specification's requirements and
    the service's allowed dependencies (all unchanged); the saved ideas
    hyperv-service-address-read-refusal and hyperv-service-restricted-identity.
  - Approach: all judging stays in Go and every refusal still comes before
    the first change; the round times one `ensure_network`, one
    `teardown_network` and two requests at once on windows-desktop after an
    attended reinstall.
  - Alternatives turned down: native calls now (the larger change, a
    dependency decision first, more attended rounds before the conversion can
    rerun); a long-lived PowerShell process (gives up the fresh process per
    call); more than one operation at a time (changes a requirement, adds
    races, a worse result); checking the NAT once instead of per request
    (reverses his decision that the service answers with what it read back).
- 2026-12-17: kind "fix"; name "hyperv-service-fewer-starts"; priority "3";
  k3-hyperv-binary and this item: "No, keep them independent".
- 2026-12-18 (finding f2): "Docs only" — the number of starts of each path,
  what the read script prints and the `host_failed` step texts live in
  `docs/service.md`; the text the branch added to
  `specs/hyperv-service/v3.md` comes out, and the specification is unchanged
  by this item.

## Decided without Jeff

- From the study before the brief (read from code and the round's numbers,
  nothing run on Windows), for the builder to weigh, not his decisions:
  - Keep the creating call its own start: a script stopped at the limit has
    its output discarded, so a create merged with its read-back would lose
    the new switch's Id and the rollback could not remove it (HVS-24).
  - Keep name matching and the build-switch count inside the script, with the
    names passed as values, so names match as the host matches them (the
    specification has a refusal for a name that differs only in case).
  - The merged read hands the NAT switch's Id to the host-adapter lookup
    inside PowerShell; Go still checks every Id the script prints.
  - A merged read cannot name which read failed unless the script labels the
    step; the specification's message form allows any step text.
  - The estimate (about 7.5-10 s per `ensure_network`, the second of two
    builds about 23-29 s) assumes most of a start is fixed cost; only the
    host proves it.
  - The service's own-NAT branch cannot be proven on windows-desktop while
    warden-dev-nat exists (k3-hyperv-binary, decision 120).
- From the build (2026-12-17), each the builder's and none in the brief:
  - Starts per path, before to after. `ensure_network`: NAT there, build
    switch created 10 to 3; build switch there already 8 to 2 (the second
    read is kept although nothing changed: HVS-20 reads the answer "again");
    the service's NAT made 12 to 6 (each of the four creating calls its own
    start); a refusal 1-5 to 1. `teardown_network`: removed 3 to 2; in use 2
    to 2; absent or refused 1 to 1. Rollback: each removal with its read 2 to
    1; a thing whose creating call failed stays one read.
  - `teardown_network` is two starts, not one: the read of the name, judged
    in Go, then one script that counts and, for a count of zero, removes by
    Id and reads the host's switches again (HVS-25's "same host call that
    counted", "read again").
    One start would move the judging of the name, the type and the count of
    switches into the script.
  - The read script prints every switch of the host with how the host
    matched its name (build, NAT, neither); Go picks the build switch by Id
    from that for the answer, so one constant script serves both reads with
    the same two values (BWHVS_BUILD, BWHVS_NAT) and no Id is passed.
  - A script names its step before an error (`STEP=`), so `host_failed`
    says `read the switches`, `read the NATs` or `read the host addresses of
    <NAT>`; a read stopped at the limit can only say `read the network`.
    The old step texts `read the switch <name>` and `count the build
    switches` no longer occur in `ensure_network`'s reads.
  - The new and changed calls refuse a script's output unless every line is
    one that script prints and well formed; the three unchanged calls
    (SwitchesNamed, NATs, CreateSwitch) parse as before.
  - A failure of the address lookup now fails the read even when the NAT's
    switch would have been refused as ambiguous or of the wrong type: the
    lookup runs for every switch of the NAT's name inside the one script.
  - `tools/native/service-timing.ps1` is new, for the round; it was written
    without a Windows host and has not been run.

- From the fix round after the first review (2026-12-18):
  - f1: `teardown_network` judges the count first: a count above zero is
    `in_use`, `not_removed` and `attached` whatever else the counting call
    returned. Two changes carry it. The script ends with the count when it
    is above zero and takes no second read of the switches (the first build
    read again there too), so no read can fail or run out of time after the
    count; and `RemoveSwitchIfFree` returns a count the script printed
    beside the script's error. A call the limit ends before the count is
    printed is still a timeout.
  - f2, f3: `specs/hyperv-service/v3.md` is the trunk's again (Jeff's
    "Docs only"). `docs/service.md` carries the starts of each path as
    `TestHostCallsOfEachPath` pins them, and says which calls each
    `host_failed` step text belongs to; it makes no statement about how
    output is checked.

## The native round (attended, windows-desktop)

At the pushed head, after `make test` and `make build`:

1. Record the host's switches, NATs and the service's state.
2. Jeff, elevated: `dist\warden-hyperv-service.exe uninstall`, then
   `dist\warden-hyperv-service.exe install`.
3. The session, not elevated: `powershell -NoProfile -ExecutionPolicy Bypass
   -File tools\native\service-timing.ps1 -Network warden-dev` (the host's NAT
   is the durable network's). Record its whole output: each response, and
   event 10's "took" for the one `ensure_network`, the one
   `teardown_network` and the two requests sent at once.
4. Compare with `evidence/k3-hyperv-binary/windows-hyperv-46525d7c88ce.md`:
   `ensure_network` 24.6 s, `teardown_network` 8.0 s, the second of two at
   once 48.8 s. Every request answers ok, each `ensure_network` answers with
   the durable NAT's prefix and host address, and no `warden-<id>` switch of
   the run remains.
5. Jeff, elevated: uninstall (and reinstall what the machine had, if it had
   one); compare with step 1.

The service's own-NAT path (six starts) cannot be run on this host while
warden-dev-nat exists.

From the reviews (2026-12-18), for the session that runs the round:

- Step 1 also records the installed service binary's path and sha256, if a
  service is installed, so that step 5 can reinstall what the machine had.
- The removal script's path for a switch with adapters attached has never
  run. If a VM network adapter can be attached to a build switch during the
  round, one `teardown_network` on it must answer `in_use` with
  `not_removed` and `attached`, leave the switch on the host, and take two
  starts; the adapter is then detached and the switch torn down. If none can
  be attached, the evidence says this path was not run.
- Not shown by the round either way: the rollback's removal scripts, the
  `FAILED=` and `STEP=` lines, and a limit ending during a call.
