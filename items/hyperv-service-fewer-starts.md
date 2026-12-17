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
