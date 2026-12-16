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
