# hyperv-service-install-idempotent: windows-hyperv at 3257e56dfc04

Session `windows-desktop.20261216T001001Z`, unattended, machine
`windows-desktop`. `buildwarden/buildwarden-driver-hyperv`, branch
`feat/hyperv-service-install-idempotent`, pushed head
`3257e56dfc0467359a1ff5397c28beac32a76c32`, in the worktree
`.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent`.

Result: **not run, given back**. The repository's `AGENTS.md` ("How
`windows-hyperv` validates") has an unattended session run `make test` and
`make build` and none of the cases: installing the service needs Jeff's
elevated shell. Both ran and passed; no native case ran, and nothing on the
machine outside the loop's checkout was changed.

## Commands

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent test

Exit 0.

    go test ./...
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-hyperv-service	1.398s
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service	1.331s
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/client	1.229s
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/install	1.201s
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/protocol	1.224s

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent build && sha256sum .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent/dist/warden-hyperv-service.exe

Exit 0.

    go build -o dist/warden-hyperv-service.exe ./cmd/warden-hyperv-service
    e7c2eaa3598f6f31322992531138b7e17a4ec090577e5c0c4eb03608ceaaa949 *.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent/dist/warden-hyperv-service.exe

## Not run

Every native case of the item: the queue has no
`items/hyperv-service-install-idempotent.design.md`, so the cases an attended
round runs are those of the brief's shape (same binary registered and
running; registered but stopped; a different binary registered; marked for
deletion), ending with the uninstall and the comparison with what the first
case recorded.

To run them: `/native attended windows-desktop`, with Jeff's elevated shell.

## Session `windows-desktop.20261216T061001Z`

Unattended again, at the same pushed head
`3257e56dfc0467359a1ff5397c28beac32a76c32`, in a new worktree at the same
path (detached at `origin/feat/hyperv-service-install-idempotent`). Result:
**not run, given back**, for the same reason: the second release in a row at
this commit. No native case ran, and nothing on the machine outside the
loop's checkout was changed.

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent test

Exit 0.

    go test ./...
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-hyperv-service	(cached)
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service	(cached)
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/client	(cached)
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/install	(cached)
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/protocol	0.714s

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent build

Exit 0.

    go build -o dist/warden-hyperv-service.exe ./cmd/warden-hyperv-service

    sha256sum .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent/dist/warden-hyperv-service.exe

Exit 0.

    e7c2eaa3598f6f31322992531138b7e17a4ec090577e5c0c4eb03608ceaaa949 *.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent/dist/warden-hyperv-service.exe

Not run: every native case, as above. The queue still has no
`items/hyperv-service-install-idempotent.design.md`.

## Attended round, session `windows-desktop.attended-20261216T191429Z`

Jeff at windows-desktop with an elevated shell (q1's answer). Pushed head
`3257e56dfc0467359a1ff5397c28beac32a76c32`, worktree detached at
`origin/feat/hyperv-service-install-idempotent`. Result: **pass**, every
case of the brief's shape and the item's notes, ending with the uninstall.

### Build (session, non-elevated)

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent test

Exit 0: the five packages `ok` (cmd/warden-hyperv-service, internal/service,
internal/service/client, internal/service/install, internal/service/protocol).

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent build

Exit 0, go1.26.3 windows/amd64. `dist/warden-hyperv-service.exe` sha256
`b67f27ca01dcef404437c522cd2ddb42f894ac5c548c0a3a17818d5ad350f309` (the
unattended sessions' build printed `e7c2eaa3...`: another toolchain; this
round used only this build). For case 4, a copy of it with one NUL byte
appended (not a build; `version` prints `warden-hyperv-service dev
(protocol 3)`), sha256
`3778aabbc467a6115d63f1f3caf13daa7a3170e47b71af553a8b77896dee7067`.

### Cases (Jeff, elevated: one script, round.ps1, transcript round.log)

PowerShell 5.1, `elevated: True`.

0. Before: service absent, no copy, no `Program Files\BuildWarden`, no
   event source key.
1. `install`: exit 0, `Installed BuildWardenHyperVService (LocalSystem,
   automatic start).`, sha256 b67f27ca.... Running, Auto, LocalSystem,
   pid 18920, command `"C:\Program Files\BuildWarden\warden-hyperv-service.exe" run`,
   copy written 2026-12-16T19:16:49.5414718Z; `sc.exe qc` as expected.
2. `install` again, running: exit 0, `BuildWardenHyperVService is already
   installed from this file; it runs.` State unchanged: pid 18920, same
   command, copy's hash and write time unchanged.
3. `Stop-Service`, then `install`: exit 0, `... is already installed from
   this file; it was stopped and is started.` Running, pid 41600; copy
   unchanged.
4. `install` from the other file: exit 1, `ERROR: BuildWardenHyperVService
   is already installed ("C:\Program Files\BuildWarden\warden-hyperv-service.exe"
   run), with another file: its sha256 is b67f27ca..., this file's
   3778aabb...`, fix `run warden-hyperv-service.exe uninstall, then
   install`. Service unchanged (pid 41600, copy unchanged).
5. Registered command set to `... run extra` (Win32_Service Change, 0),
   `install`: exit 1, `... is already installed ("...warden-hyperv-service.exe"
   run extra)`, same fix. Command restored (Change 0).
6. Registered command set to its upper-case form
   `"C:\PROGRAM FILES\BUILDWARDEN\WARDEN-HYPERV-SERVICE.EXE" RUN`,
   `install`: exit 0, `... already installed from this file; it runs.`
   Command restored; state after: Running, pid 41600, original command, copy
   unchanged.
7. A service handle held open (OpenService, SERVICE_QUERY_STATUS), then
   `uninstall`: exit 1, `service: remains: it is marked for deletion`,
   event source, file and directory removed, `ERROR: uninstall left the
   service` with its fix; `DeleteFlag: 1`. Then `install`: exit 1,
   `ERROR: BuildWardenHyperVService is marked for deletion`, fix `close the
   Services console and any tool that has the service open, then install
   again; a restart clears it`. Nothing recreated: no copy, directory or
   event source.
8. Handle closed; `uninstall`: exit 0, `BuildWardenHyperVService is not
   installed.` After: service absent (`sc.exe query` 1060), no copy, no
   directory, no event source key: as in case 0. No switch or NAT named
   `buildwarden-hyperv-service-nat` (session, Get-VMSwitch, Get-NetNat: 0).

Findings f1-f4 were not exercised beyond case 6 (f2's Unicode folding needs
a registration to another file, which this round did not make).
