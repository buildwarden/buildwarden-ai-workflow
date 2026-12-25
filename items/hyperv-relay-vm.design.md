# hyperv-relay-vm: design

Refs: driver = buildwarden-driver-hyperv at `origin/program/componentization` (a02db45),
kit = buildwarden at `origin/program/componentization` (88824a2, which has
relay-vm-footprint and, before it, 84a2056's claim), relay = buildwarden-relay at
`origin/program/componentization` (040b345, which has the Hyper-V disk and the RSA
authority), shape `relay-shape-hyperv-vm/v1.md` in buildwarden-specs.

## Decisions

1. **The brief's approach, unchanged.** This is the driver's M6 adoption, the same move as
   the qemu driver's. The driver gets the disk with the kit's `relaysource.Get`, honours
   `relay_source`, `relay_shapes` and `relay_verify`, and defaults to a pinned release. It
   moves to a newer kit, which the Rust relay needs. The build VM's start script corrects
   its clock before anything connects, as tested on windows-hyperv. The driver's own disk
   recipe and its WSL step go. The driver's guide and buildwarden's docs follow. Real builds
   on windows-hyperv validate it, one of them with curl 8.8.0 and `--write-out` over HTTPS.
2. **One default source, pinned in the driver**: the download URL of the first relay
   release whose manifest has a `hyperv-vm/v1` entry, the pre-release Jeff tags at or after
   040b345 (`https://github.com/buildwarden/buildwarden-relay/releases/download/<tag>/`), a
   constant moved by an ordinary change. Why: the relay a build gets does not depend on the
   day, and that release is the first with both the disk and the RSA authority.
3. **One compatible entry, `hyperv-vm/v1`**, which is also the default of `relay_shapes`,
   with `Arch` `amd64` (the host's, the only one the driver is built for). Why: Hyper-V
   boots only a disk, and a binary entry would need a disk the driver builds itself, which
   is what goes.
4. **The kit pin moves to a tag**: `make pin-core CORE_TAG=<tag>`, the first kit tag Jeff
   makes at or after 88824a2. Why: `module-check.sh` holds the pin to a tag, and v0.7.0-dev.7
   leaves `upstream_ca_certs` out of the claim, which the Rust relay refuses, and has neither
   `relay_memory_mb` nor `relay_cpus`.
5. **Nothing of the driver's own disk stays**: `tools/relay-disk/` (the recipe, its lock,
   its init and its tests), `make relay`, `make relay-disk`, `make relay-disk-check`, CI's
   `relay-disk` job, the `tool` line for the kit's `cmd/relay`, `relaydisk.go` with its
   link-channel stamp and its tests, and the doctor cases of a disk beside the driver. Those
   tests go with the behaviour the brief removes. `relayseed.go` is unchanged: it writes the
   seed HYPERVVM-12 and HYPERVVM-13 describe.
6. **The disk is got per build into the work directory**: `Get` with `Dir` the build's work
   directory, after its visibility check and before the network is asked for, and
   `CacheDir` warden's cache. The driver renames `Get`'s copy, `relay-disk`, to
   `relay-disk.vhdx` in the same directory, since Hyper-V opens a disk by its extension, and
   the relay VM boots a differencing disk whose parent is that copy, as it does today
   (HYPERVVM-7). Why: what was checked is what boots, and the cache is never handed to
   Hyper-V, so a cache under `AppData` needs no check of its own.
7. **The relay VM is the shape's launcher (HYPERVVM-5 to HYPERVVM-13)**: as today's
   `relayVMScript`, plus the Time Synchronization integration service turned on explicitly
   and read back before `Start-VM` (HYPERVVM-10), and startup memory and processors from
   Decision 8. The fallbacks of 512 MiB and 2 CPUs inside `relayVMScript` go: an unset size
   is the caller's error. Why: the shape requires the service, and Hyper-V's default for it
   is a default this driver does not state.
8. **The relay VM's size is the kit's to decide**, from `relay_memory_mb` and `relay_cpus`,
   which the driver lists for `run` and `doctor` (DRV-72). `relaysource.CheckVMSize` is
   called in the preflight and `doctor` without a relay, and after `Get` with it, and the VM
   gets exactly what it returns: unset, the release's `memory_mib` (512) and the kit's
   default CPUs (4, or half the host's, rounded up, whichever is lower). The driver has no
   default of its own. Its limits (DRV-86):
   - memory: the host's physical memory, `this host has`;
   - CPUs: the host's logical processors, `this host has`. Why: Hyper-V refuses a VM more
     virtual processors than that;
   - and memory that is not a multiple of 2 MiB is refused, by the driver's own check after
     the kit's, the release's figure included. Why: Hyper-V takes startup memory only in
     2 MiB steps, and the size is never rounded.
9. **The relay VM's console is kept** (HYPERVVM-23) as `relay.log` in the build's output
   directory (`Start.DiagnosticsDir`), from its first line, read from the COM1 pipe the
   driver already wires, and echoed to standard error under `-v`, with every occurrence of
   the claim token replaced by `<claim token>`. Why: it is the relay's log and the boot's
   reason; the token is not on the console by HYPERVVM-24, but an own relay build may print
   it, and the file is one a user shares.
10. **Until `ClaimRelay` returns, the driver watches the relay VM** as it watches the build
    VM, by its state at `vmPoll`; read `Off` or gone, it sends `exited` with `which: relay`
    (DRV-48), whose detail is the console's last lines, and warden cancels the claim. The
    watch ends when `ClaimRelay` returns. A relay kernel that panics halts and stays on
    (the shape's note after HYPERVVM-26): the claim's own deadline ends that build, with the
    console in `relay.log`.
11. **The clock line** is the first line of `warden-run.ps1`, before the executor runs:
    `Set-Date -Date (Get-Date).AddSeconds(<s>)`, where `<s>` is the guest's offset from UTC
    at that moment, read by the line, minus the host's offset at staging, written by the
    driver. For the prepared image, whose zone is UTC, that is the tested patch's `-<host
    offset>`. Why: Hyper-V's firmware clock is the host's local time and Windows reads it as
    its own zone's, so the difference is what is wrong, and an `--image` disk in another
    zone is right too. The build VM's integration services stay off (the brief's
    alternative).
12. **A refused claim field** gets the fix `set relay_source to a newer relay release, or
    remove it to use this driver's default`, in place of `relayDiskFix`: no relay is built
    here any more.
13. **The build-link check judges what the relay reaches**: each relay-side line for a host
    address the relay refuses (loopback, private, link-local) and for `169.254.169.254`
    expects the relay's 502, recorded in the ledger, and fails otherwise; an address that is
    not private is expected carried and recorded, on a line that says so. Today those lines
    are reported unjudged.
14. **A host's own public address is still reached, and is documented, not refused**, as
    Jeff chose for qemu (qemu-relay-vm, q1.2). The guide says that a build reaches, through
    its relay and WinNAT, what the host listens on at an address that is not private, from
    inside the host's firewall, and that it is recorded. Refusing it is the idea
    relay-reaches-host-public-address.

## How it works

buildwarden-driver-hyperv:

```
preflight (plan), doctor:
    as today, without the relay disk and its stamp
    + the relay's five keys read and checked (the kit's; no download)
    + the VM's size without a relay (Decision 8)

run:
    plan; state file; host lock; work dir, visible (as today)
    r := relaysource.Get(source, shapes, Compatible [hyperv-vm/v1], Arch amd64,
                         check, Dir work dir, CacheDir, Log -> "[warden] ...")
    size := CheckVMSize(the two values, the two limits, r); even memory (Decision 8)
    rename r's disk to relay-disk.vhdx
    build seed (warden-run.ps1 begins with the clock line, Decision 11); describe
    ensure the network (the service, unchanged)
    startRelay: allocate, seed ISO, relayVMScript(parent relay-disk.vhdx, size,
                Time Synchronization on, read back), Start-VM
    console: COM1 pipe -> relay.log, token redacted; -v echoes it
    watch := the relay VM's state until the claim; Off -> Exited(ExitedRelay, last lines)
    host.ClaimRelay(...)       # claim values unchanged; OldRelayFix per Decision 12
    stop the watch; runGuest as today; teardown as today
```

`make build`, `make warden` and `make conformance` are unchanged; nothing builds a relay.
`loop-profile.yaml` drops `tools/relay-disk/make-disk.sh --tools` from `native.check`.
AGENTS.md drops the relay disk's row and `make relay-disk` from "A round's binaries".
README.md drops `make relay` and `make relay-disk`.

buildwarden, docs only: the pages that say which drivers read the relay's five keys, take
`[vm] upstream_allow` or write `relay.log`, and `bootstrap.md`'s hyperv rows, say what this
driver now does and link its guide. The frozen copy and its pages' description of it are
unchanged.

**Merge order.** Before the build: Jeff tags the relay pre-release of Decision 2 and the kit
tag of Decision 4. Then the driver's PR, then buildwarden's.

## What a user sees

- **`relay_source`, `relay_shapes`, `relay_verify`, `relay_memory_mb`, `relay_cpus`** under
  `[driver.hyperv]` and `[driver]`, for `run` and `doctor`, as the driver contract has them.
  Defaults: the pinned release's URL, `["hyperv-vm/v1"]`, `none`, the release's memory (512),
  the kit's default CPUs. `describe` lists all five and `capabilities.relay_shapes:
  ["hyperv-vm/v1"]`; each key's usage states its default and range. No flag and no variable.
- Line: `[warden] Downloading relay <version> from <source>` (the kit's, on a download only).
- **`relay.log`** in the build's output directory: the relay VM's console, the token
  replaced by `<claim token>`; with `-v`, also on standard error.
- **A relay VM that stops before its claim**: `[warden] ERROR: the relay exited before it
  was claimed: the relay VM warden-relay-<id> powered off: <the console's last lines, joined
  by " / ">; its console is in <output>\relay.log`.
- **doctor**: the row `Relay boot disk` goes, with its three refusals. In its place:
  `Relay ................................ <relay_shapes> from <source> (<where>), check
  <relay_verify>, <n> CPUs, <memory>`, where `<memory>` is `<n> MiB` when set and `the
  release's memory` when not; a refused key or size is `BLOCKED: <the refusal>` and `->
  <fix>`, and blocks.
- **New refusals**, each with `To fix:`: the kit's refusals of the five keys, of the size and
  of the release, unchanged, with this driver's limits: `<place>: <n> is more than the <m>
  CPUs that this host has` / `set it to <m> or less`, and `<place>: <n> is more than the <m>
  MiB that this host has` / `set it to <m> or less`; and the driver's own `<place>: <n> MiB
  is not a multiple of 2, which Hyper-V needs of a VM's memory` / `set it to <n-1> or <n+1>`
  (for the release's figure: `the relay release <source> states <n> MiB for hyperv-vm/v1,
  which is not a multiple of 2, which Hyper-V needs of a VM's memory` / `set relay_memory_mb
  to <n+1>`).
- **Gone**: `hyperv-relay-boot.vhdx`, `.link-channel` and `.source` beside the driver (left
  ones are not read; the guide says they can be deleted), `make relay`, `make relay-disk`,
  `make relay-disk-check`, the relay disk's refusals and fixes, and WSL as a requirement.
- **The guide** (`docs/driver.md`): the files table, "The relay" with its keys, its size,
  `relay.log` and the stop above, "The build link"'s relay limit (refused addresses,
  `upstream_allow` with the host's address on the NAT, Decision 14), the integration
  services bullet (the clock is corrected once, as the build starts, and nothing corrects
  it afterwards), the messages table and the side-by-side section.

## Defaults and fallbacks

- The default source is the pinned release, the default entry `hyperv-vm/v1`, the default
  check none. A source that cannot be read is an error: nothing else is tried (the kit).
- The relay VM's memory: the release's figure, which is also the floor; a release that
  states none and no `relay_memory_mb` is refused (the kit); an odd figure is refused.
- The relay VM's CPUs: the kit's default, in place of today's 2; floor 1.
- The limits: the host's physical memory and logical processors, with no override. Nothing
  is raised or lowered to fit, a default included.
- `relayVMScript`'s own 512 MiB and 2 CPUs go (Decision 7). Hyper-V's default for Time
  Synchronization is no longer relied on: it is set on.
- The clock: no override; the line runs on every build. The build VM's size defaults are
  unchanged.
- `relay.log` goes to the output directory warden gives; none other.

## Security

- **What a build reaches** narrows: the Rust relay refuses loopback, private, link-local and
  metadata addresses, so the host's vNIC on the NAT, its LAN and `169.254.169.254` answer
  502, except what `[vm] upstream_allow` lists, which warden puts in the claim. The guide
  says to list a service's own address, and that the host's NAT address opens every service
  the host listens on there. A host's address that is not private is still reached, from
  inside its firewall, and recorded (Decision 14).
- **The NAT's Internal switch**: the image answers nothing on its upstream link but its
  claim endpoint (HYPERVVM-16), as today's init does, so the guide's account of the shared
  NAT holds.
- **The relay**: no check by default (the driver contract); `relay_verify` turns one on.
  `Get` copies into the work directory before it checks, and Hyper-V opens the copy, so
  what was checked is what runs. The disk is unsigned and booted with Secure Boot off, as
  today.
- **Time Synchronization on the relay VM** is a channel between the host and the relay VM,
  the relay's side and not the build's, which the shape requires. The build VM's services
  all stay off and are read back as today.
- **The claim token** stays in the per-build seed only, and is kept out of `relay.log` and
  the error.
- **The clock line** is written by the driver from the host's offset alone; nothing of the
  build feeds it.
- **The relay VM's size** comes from the operator's file and release, never from the build.

## Tests

- **Unit**: `relayVMScript` with the size given and refused unset, Time Synchronization
  enabled and read back; the five keys from each place, `describe` and their usage; the
  request given to `Get`, and the rename; the size check with both limits and the even
  memory, in the preflight, `doctor` and `run`, each refused before any VM; doctor's `Relay`
  row and its blocked form; the console's redaction across reads; the watch: the relay VM
  read `Off` before the claim sends one `exited` with the last lines, none after
  `ClaimRelay` returned; the clock line for hosts east and west of UTC and at UTC
  (`TestStageSeedDir`, `TestStageSeedDirConfiguredLink`); `tools/build-link`'s verdicts for
  the refused, the public and the allowed addresses. The contract's static tier covers the
  keys.
- **CI**: `make lint` (Linux and Windows), `make test`, `make build`, the static tier.
- **`windows-hyperv`** (unattended unless a case says otherwise; the change does not touch
  the service), after AGENTS.md's round binaries:
  1. `warden doctor --driver hyperv`: the `Relay` row, no relay disk row; then a default
     build twice: the first downloads the release, the second does not; `warden inspect`
     passes; `relay.log` begins with the image's first line, has the relay's start line
     with `mode vm`, and no token;
  2. five one-line builds, timed as in evidence/minimal-vm-hyperv/windows-hyperv-a597e4e0d6f8.md
     case 4: the median build near its 45 s, against 103 s before;
  3. the clock, with the host's time zone set east of UTC (+09:00) and then west (-08:00),
     each restored after: a build prints the guest's UTC within 5 s of the host's, and
     fetches an HTTPS URL; the zone change is the session's, under no elevation, or Jeff's
     if Windows asks for it;
  4. a build running `curl.exe` 8.8.0 with `--write-out '%{http_code}'` on an HTTPS URL:
     exit 0, the code printed;
  5. `relay_source` as a local copy of the release with `relay_verify = "manifest"`, then
     `relay_verify` naming a wrong digest, which fails before any VM exists;
  6. the relay VM turned off before its claim by a script in the session's shell that polls
     `Get-VM` and runs `Stop-VM -TurnOff` on `warden-relay-<id>` as soon as it exists (run
     again if the claim came first): the build stops within `vmPoll` with the console's
     last lines and the path of `relay.log`. No release on hand makes the image stop by
     itself; its reason lines reach the same detail, which the unit test covers;
  7. the size, read from `Get-VM` while a build runs: unset, 512 MiB and the default CPUs;
     `relay_memory_mb = 1024`, `relay_cpus = 2`, those, and the build passes;
     `relay_memory_mb = 256`, `513`, and `relay_cpus` one above the host's, each refused
     with no VM created; `relay_cpus = 0` refused by `doctor`;
  8. a host service on the host's NAT address: 502, in the ledger, without `upstream_allow`;
     carried with `[vm] upstream_allow = ["<that address>"]`;
  9. `make build-link`, both configurations as AGENTS.md says (attended, for the durable
     network's elevated steps), with Decision 13's expectations; the machine has no public
     address, so the public line is not applicable there and says so;
  10. `make conformance-smoke`.
