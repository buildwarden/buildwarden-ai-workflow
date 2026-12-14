# hyperv-service

## What and why

The Hyper-V driver's privileged helper is part of `warden.exe` today. It
becomes its own package and binary in buildwarden/buildwarden-driver-hyperv,
on its own release line, and under protocol 3 the service takes a validated
build ID and derives every name itself.
The item also adopts that repository for the loop. What it saves: a privileged
interface that has to be re-examined whenever the driver changes.

## Decided by Jeff

2026-12-11, except where dated.

- The service is its own scope, ahead of the driver's conversion: its own
  package, its own binary, its interface settled at a new protocol version.
  His reason: it is tightly scoped to interfaces the driver cannot execute
  outside privileged spaces, and should change rarely once those are settled.
- The service allocates names and responds with them, instead of being sent
  them.
- It is a package in the Hyper-V driver's tree, with a release process
  separated from the driver's in versioning.
- It is built in buildwarden/buildwarden-driver-hyperv now: driver behaviour
  changes only in driver repositories, and buildwarden/buildwarden records at
  most migration instructions.
- Drivers are standalone binaries, not importable Go modules, built only for
  the operating systems they can run on.
- Teardown refuses a switch that still has a VM attached; the service keeps
  no state about users.
- Its own service name and pipe, beside the old service; the removal item
  later tells users to uninstall the old one.
- An earlier-installed old service is left alone; uninstall then install,
  from an elevated shell, is one documented step.
- What the interface replaces is recorded here only as: the service takes a
  validated build ID and derives every name itself.
- 2026-12-12: the brief, with the names `BuildWardenHyperVService`,
  `\\.\pipe\buildwarden-hyperv-service` and `warden-hyperv-service.exe`, the
  tag prefix `service/v*`, and a small command in the service binary that
  sends one request, for the native round.
- In the design sitting (2026-12-12), each as the design gives it:
  - When the host has no NAT the service creates one durable NAT of its own,
    with a constant name, shared by every build and never removed by
    teardown. This amends the brief's sentence: the service derives every
    per-build name from the build ID, and owns one constant NAT name.
  - The service uses only the durable network's NAT or its own; any other NAT
    is a refusal that names it, with nothing changed.
  - A request naming a durable network whose NAT does not exist is refused,
    pointing at `warden setup`; it does not fall through to the service's NAT.
  - `install` copies the service to a `BuildWarden` folder under Program
    Files, checks folder and file by read-back, and registers the copy;
    `uninstall` removes it; an upgrade is uninstall then install.
  - The protocol is this repository's own specification, not a program seam:
    nothing in buildwarden-specs, no separate conformance suite; the file is
    under the profile's security paths.
  - The attended `windows-hyperv` round may change `windows-desktop` outside
    the loop's checkout as the design's cases say, every change undone by the
    round's end; the elevated steps are Jeff's to run.
  - The durable network's pattern: lowercase letters, digits and inner
    hyphens, 1 to 32.
  - `run` refuses outside the service control manager.
  - The service logs to the Windows Application event log.
  - A release is windows/amd64 only.
  - Only a tag of the exact form `service/v<major>.<minor>.<patch>` publishes
    a release; `-dev` and `-rc` tags publish nothing.
  - The ideas `loop-attended-host-round` and
    `hyperv-service-restricted-identity` are saved.

- 2026-12-12: accepted the design and specification text as changed after
  the first review (f10): decision 30's install order (read the directory,
  create the copy as a new file that follows no link, read both back) and
  the sentence in decision 15 and HVS-24 (a rollback out of time names
  everything not read as gone).

## Decided without Jeff

Shown to Jeff in the sitting and not objected to: this item makes no release,
and whether a first one is cut from the program trunk or only from `main` is
his to decide later; the service's untagged code is linted and tested for
Linux though only a Windows binary is built; the service runs as LocalSystem
with no reduction of privileges attempted.

- Module github.com/buildwarden/buildwarden-driver-hyperv, go 1.26.3; only
  golang.org/x/sys and go-winio; nothing of the kit imported; its own error
  type carrying a fix.
- Layout: internal/service/protocol, internal/service/client,
  internal/service, cmd/warden-hyperv-service (all files windows-tagged),
  specs/hyperv-service/v3.md, docs/service.md; untagged code tested on any
  OS against an in-memory host.
- No code moved from or edited in buildwarden/buildwarden; the service's
  code is written anew from today's files.
- The service speaks exactly one version; a change of meaning changes the
  version and adds v<N>.md.
- One request and one response per connection, newline-terminated JSON;
  nothing read after the newline; local clients only.
- Request cap 4096 bytes; strict decoder: unknown, duplicate, wrong-type or
  missing member is bad_request with the host untouched.
- Member names version, op, build_id, network; operations ping,
  ensure_network, teardown_network; build ID pattern ^[a-z0-9]{8}$, the
  driver contract's.
- Order of checks: size, shape, version, op, build_id, network; each value
  matched whole before use.
- Networks of the form ^warden-[a-z0-9]{8}(-nat)?$ and buildwarden-hyperv-
  service are refused though they match the pattern; an empty string is
  invalid_network; no default network name.
- Response members and caps: 8192 bytes; message and fix cut to 1024 bytes
  of cleaned UTF-8; every other string matches a pattern in the
  specification.
- Closed list of 14 error codes, with their messages and fixes as 'What a
  user sees' gives them; the fix crosses the pipe.
- version_mismatch answers with the service's own version; an unreadable
  version is bad_request.
- ping changes nothing, returns service_version, and does not wait for the
  operation lock.
- ensure_network is reads, then changes, then read-back; every refusal comes
  before the first change; the answer's eight members; build switch named
  warden-<build ID> and reused when Private.
- Rollback removes exactly what the request created, last first, with its
  own 30 seconds, and names what remains.
- A name is not an identity: a read by name must return one object, more
  than one is ambiguous_name, and every act is by Id; the answer returns
  Ids.
- A switch named buildwarden-hyperv-service-nat without its NAT is a refusal
  with the removing command; the service's NAT is created only on a host
  with no NAT at all.
- Creation of the service's NAT: Internal switch of the same name, host
  address on its new vNIC, then the NAT, in today's order; the service
  removes no address from any interface.
- uninstall leaves the service's NAT and prints the two commands that remove
  it.
- A NAT used must have an IPv4 prefix, exactly one Internal switch of its
  name, and exactly one host address in the prefix on that switch's vNIC
  found by Id; a found NAT is never re-addressed.
- Constants 192.168.240.0/20 and 192.168.240.1; at most 64 build switches,
  refused with too_many_networks.
- teardown answers build_switch, result (absent, removed, not_removed) and
  attached; any VM adapter in any VM state is in_use; absent is ok; removal
  by Id in the call that counted, then read again.
- ensure_network and teardown_network run one at a time across the service;
  the wait counts against the limit; a request whose client left is dropped;
  the lock is released before the write.
- timeout means the host's state is unknown; rollback still runs; the
  specification tells the client to send teardown_network.
- Host reached through PowerShell with constant scripts; values passed only
  as BWHVS_ environment variables of that process.
- PowerShell by full System32 path with -NoProfile -NonInteractive, a built
  (not inherited) environment, modules imported by full path, module-
  qualified cmdlets, a completion line.
- WMI and the Host Compute Network API are not used in this item; the host
  layer is one interface.
- Pipe descriptor: protected DACL; LocalSystem full control; Administrators
  and Hyper-V Administrators mask 0x00120083; no owner named.
- The client dials with that mask at anonymous impersonation and sends
  nothing unless the pipe's server process is the registered service's
  process.
- The service must create the first instance of the pipe name or it does not
  start.
- Registration: display name 'BuildWarden Hyper-V network service',
  LocalSystem, automatic start, quoted image path with run; stop and
  shutdown wait up to 30 seconds; no recovery action.
- No restricted service SID or reduced privileges in this item (shown to
  Jeff; idea hyperv-service-restricted-identity).
- Commands install, uninstall, run, request, version; request's flags
  --build-id and --network and wire spellings; request sends unchecked
  input; exit codes 0, 1, 2; ERROR and To fix lines on standard error.
- install: refuses when registered (and the marked-for-deletion case);
  directory from the known-folder call; copy read through a deny-writers
  handle; SHA-256 compared and printed; only LocalSystem, Administrators and
  TrustedInstaller may write and no reparse point, else its copy is removed
  and it refuses; success only when Running, the pipe's server is the
  service and ping answers within 30 seconds.
- uninstall: waits 30 seconds for the process to exit, removes registration,
  event source and copy, and the directory when it is then empty, reads each
  again, prints one line each; exit 0 when not registered.
- Event log: source BuildWardenHyperVService; start, stop, listen failure;
  one entry per operation capped at 60 a minute; refusals as one counted
  entry a minute without their text; host text cleaned; no ping logged; no
  log file.
- Beside the old service: both name build switches warden-<build ID>; the
  new one acts on any such switch that passes its checks; the two do not
  serialise; docs/service.md tells a machine with both to run warden setup
  and send the network's name.
- Specification in the form of driver-contract/v1.md, status Unstable,
  requirements HVS-1 and up; a test decodes every example; no JSON schema
  file.
- docs/service.md contents; README.md and AGENTS.md rewritten after the
  relay's.
- The old-loop files are .entire/ and .github/workflows/flow18.yml; Makefile
  with make build (windows/amd64, no cgo), make test, make lint (gofmt, go
  vet, golangci-lint with the copied .golangci.yml).
- windows-hyperv unattended runs make test and make build only and gives the
  step back with the reason 'attended: needs Jeff's elevated shell'; the
  resulting stall question is expected.
- Profile contents: fast gate make lint and make test; platform gate make
  lint for windows and linux; toolchain check go version; native.check
  sc.exe query vmms; native.unaffected list; security and surface paths; no
  triggers.seam; no native.prepare; untagged code linted and tested on Linux
  (shown to Jeff).
- ci.yml: ci-ok the one required check; jobs lint, test on Linux and
  Windows, build on Windows, release-build that publishes nothing; the
  relay's hardening.
- release-service.yml: runs only on a pushed service/v* tag; -trimpath, no
  cgo, version from the tag; archive warden-hyperv-
  service_<version>_windows_amd64.zip with the binary, LICENSE and
  docs/service.md, and a .sha256; no signature or attestation; this item
  makes no release (shown to Jeff).
- Timings: 5 s to read a request and 5 s to write; 16 connections at once;
  ensure_network 120 s and teardown_network 60 s; request connects in 5 s
  and waits the limit plus 45 s; ping 2 s; version is dev unless set at link
  time.
- Adoption order: triggers raised by word; Jeff clones on windows-desktop
  before build; one pull request; every push re-owes the attended round
  until the profile is named; Jeff's config.yaml edit only after the merge.
- Tests: the tier 0 list, the Windows CI list, the 13 attended native cases
  with who runs each and its undo, the profile check, and unknowns N1 to
  N14, each going to Jeff if its fix would change a decision.
- Consequences listed for the driver's conversion (attach by Id, re-read
  Private, teardown after timeout), stated as not decided here.
- `uninstall` removes the `BuildWarden` directory when it is empty and
  prints a fourth line.
- The stop and shutdown rule of decision 28.
- A connection with no complete line in 5 seconds is closed without a
  response and counted as `bad_request`.
- The cap counts switches of any type whose name has a build switch's form.
- `request` with any other operation is a usage error.
- Two fixes for a broken NAT, with "once no build is running" on the
  service's own.
- `.golangci.yml` is under `triggers.security`.
- The four raw-request cases on Windows CI.
- The native round: no build runs during it, any failure ends it at case 13,
  and case 1 also records VMs, local accounts and the directory.

In the build (2026-12-12), each a departure from or an addition to the
design's text:

- The design orders the checks size, shape, version, op; built in stages:
  one object, no duplicate member and an integer `version`, then the
  version, then the member names and types, then `op`, then the members that
  operation takes. Why: a client of another version gets `version_mismatch`
  whatever else it sent.
- The design says nothing is read after the newline; the service still
  watches the connection, without interpreting anything, to learn that the
  client left (a byte or the end both mean gone). Why: a request whose
  client left must be dropped, and a pipe shows that only to a read. The
  specification tells a client to send nothing more and keep it open.
- The design names three modules; NetAdapter is imported as a fourth. Why:
  finding a switch's host vNIC by the switch's Id needs `Get-NetAdapter`.
- PowerShell also gets `-OutputFormat Text -EncodedCommand`, and its
  environment also holds `windir` and `BWHVS_MODULES` (the module
  directory, a constant of the host). Why: the script is then one argument
  with no quoting, and Windows PowerShell needs `windir` to start.
- The environment also holds `COMPUTERNAME`, asked of Windows
  (`GetComputerName`), and the specification says so. Why: the Hyper-V
  module takes its default `-ComputerName` from it, and without it
  `Get-VMSwitch` failed with "Value cannot be null" in the windows-hyperv
  round (case 4); decision 25 leaves what else PowerShell needs to the
  builder, as a value asked of Windows.
- The design's layout has four packages; install and uninstall are a fifth,
  `internal/service/install`, behind an interface. Why: their order and
  their lines are tested on any system.
- The design says rollback removes exactly what the request created; built:
  it removes a thing only when the call that created it returned. A thing
  whose creating call failed or timed out is read by name and named as
  remaining, not removed. Why: without the call's answer there is no Id to
  act by.
- A switch the host returns under a name that differs from the asked one
  only in case is `host_failed`. Why: the answer's names must match their
  patterns; the cap counts such names too.
- `teardown` is absent from a failed teardown's response when the host could
  not be read after the removal failed.
- install's three last failures add `; registered: <file>` to the design's
  messages. Why: the user is told what uninstall will remove.
- A percent sign in logged text becomes U+FF05. Why: the event log expands
  `%1` and `%%n` sequences in an entry's strings.
- CI installs golangci-lint v2.16.0, the version the lint was run with
  before each push; the release is made with `gh release create`.
- The Windows tests listen with the service's descriptor and one entry more,
  for the user the test runs as, and `.gitattributes` checks text out with
  LF. Why: the descriptor lets LocalSystem alone create the pipe's further
  instances, and the specification's test reads its examples byte for byte.

In the build's second run (2026-12-12), for the review's findings:

- The design gives install's order as copy, then read back; built: the
  directory is read back before anything is written into it, the copy is
  created as a new file after what is at its path is removed (a link there
  is removed, never written through), and the directory and the copy are
  then read back as the design says. A directory that is refused before
  the copy has nothing written into it, and a file already there is left.
  Why: step 4's refusal is then made before install writes anything (f3).
  The design's decision 30 and `docs/service.md` give the new order.
- The design says the rollback names anything that remains; built: when the
  rollback's 30 seconds end part-way, everything the request began or
  created that has not been read as gone is named, what the rollback did
  not reach included; the fix of a `timeout` stays the design's. HVS-24
  says so (f1).
- When the pipe can no longer accept connections while the service runs,
  the service logs event 3 and stops with exit code 1, waiting for requests
  in progress as at a stop (f2).
- `help`, `-h` and `--flag=value` are removed: `--help` only, and a flag's
  value is the next argument (f4).
- f7 is left for the native round: the address read's script was not
  changed, since no change to it can be tested without a Windows host.
