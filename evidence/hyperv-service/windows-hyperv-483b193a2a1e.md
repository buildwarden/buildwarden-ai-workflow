# hyperv-service: windows-hyperv at 483b193a2a1e, unattended

- Session: `windows-desktop.20261212T181002Z`, unattended, on `windows-desktop`.
- Repository: buildwarden/buildwarden-driver-hyperv, `origin/feat/hyperv-service`
  at `483b193a2a1e9c61ec6b554936cf1f6724a4de64`, the head build and review
  passed at.
- Worktree: `.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service`,
  new, detached at that head.

Result: not a pass and not a fail. The step is given back: the 13 native
cases need Jeff's elevated shell (design decision 37; the branch's
`AGENTS.md`, "How `windows-hyperv` validates"). Unattended, only `make test`
and `make build` run; both passed. None of the 13 cases ran, and
`dist/wf native -check` (N14) was not run.

## Commands

Each from the loop checkout's root.

### `make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service test`

Exit code 0.

```
go test ./...
ok  	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-hyperv-service	0.570s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service	0.954s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/client	0.699s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/install	0.311s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/protocol	0.820s
```

This is the first run of the Windows-tagged tests on this machine; before it
they had run only in CI.

### `make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service build`

Exit code 0.

```
go build -o dist/warden-hyperv-service.exe ./cmd/warden-hyperv-service
```

The binary was not run.

## Not run

- Native cases 1 to 13 of the design ("Tests", on host `windows-hyperv`):
  attended only. Nothing on the machine outside the loop's checkout and the
  worktree was read or changed.
- The profile's check, `dist/wf native -check` (N14).
- Finding f7 (the address read with `-ErrorAction SilentlyContinue`) was
  left for the native round; it waits for the attended round, cases 4 and 13.

# Second unattended session at the same head

- Session: `windows-desktop.20261213T001002Z`, unattended, on `windows-desktop`.
- `origin/feat/hyperv-service` after `git fetch origin`: still `483b193a2a1e`.
- Worktree: `.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service`
  under `C:/Users/jeff/buildwarden-loop`, new in this checkout, detached at
  that head (`git worktree add --detach`).

Result: the same, not a pass and not a fail. The step is given back a second
time at the same commit: the 13 native cases need Jeff's elevated shell.
`make test` and `make build` passed again. None of the 13 cases ran, and
`dist/wf native -check` (N14) was not run.

## Commands

Each from the loop checkout's root.

### `make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service test`

Exit code 0.

```
go test ./...
ok  	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-hyperv-service	(cached)
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service	(cached)
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/client	(cached)
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/install	(cached)
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/protocol	0.484s
```

Four packages were answered from Go's test cache, so they were not executed
again in this session; the cache was left as it was.

### `make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service build`

Exit code 0.

```
go build -o dist/warden-hyperv-service.exe ./cmd/warden-hyperv-service
```

The binary was not run.

## Not run

- Native cases 1 to 13, the profile's check (N14) and finding f7's question:
  as above, they wait for `/native attended windows-desktop`.

# Attended round, 2026-12-14

- Session: `windows-desktop.attended-20261214T173703Z`, attended with Jeff, on `windows-desktop`. q2 answered by Jeff
  ("attended round with Jeff now").
- `origin/feat/hyperv-service` after `git fetch origin`: `483b193a2a1e9c61ec6b554936cf1f6724a4de64`.
- Worktree `.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service` (scratch loop
  checkout), detached at that head. go1.26.3 windows/amd64.
- `make test`: exit 0, all five packages ok (not cached). `make build`: exit 0,
  `dist/warden-hyperv-service.exe` 5,283,328 bytes. No other binary is used in the round.
- `wf native -prepare` refreshed the relay boot VHDX (relay source ca7485b8f00e) before the
  claim; unrelated to this item.

## Case 1 (session): before

Session shell: elevated False, member of Hyper-V Administrators.

- `sc.exe qc WardenHyperV`: exit 0; WIN32_OWN_PROCESS, AUTO_START, LocalSystem,
  `C:\Users\jeff\AppData\Local\warden\service\warden.exe hyperv service run`.
  `Get-Service WardenHyperV`: Running, Automatic.
- `sc.exe qc BuildWardenHyperVService`: exit 1060 (not installed).
- `Get-NetNat`: one, `warden-dev-nat` 192.168.250.0/24, Active.
- `Get-VMSwitch`: warden-dev-nat 3f9e7635-c75f-42f8-9407-d1965b03394c Internal;
  warden-dev-0 801b7a69-b98a-4b70-aabc-8c6165f58872 Private;
  warden-dev-1 de585d46-e8fd-4a19-96f4-2c9355cde11a Private;
  Default Switch c08cb7b8-9b3c-408e-8e30-5e16a3aeb444 Internal;
  WSL (Hyper-V firewall) 790e58b4-7939-4434-9358-89ae7ddbe87e Internal.
- `Get-VM`: podman-machine-default f1d9e537-19db-4847-95dd-a3f27c2e725c Off.
- `Get-LocalUser`: Administrator, DefaultAccount, Guest, WDAGUtilityAccount (disabled), jeff.
- `C:\Program Files\BuildWarden`: absent.

The machine has a durable network (`warden-dev`), so case 4 shows that branch.

## Case 2 (Jeff, elevated): install. Pass.

Jeff's elevated shell, `case2.ps1` with its transcript (elevated: True).

- `dist\warden-hyperv-service.exe install`: exit 0. "Installed BuildWardenHyperVService
  (LocalSystem, automatic start)", file `C:\Program Files\BuildWarden\warden-hyperv-service.exe`,
  sha256 `2356fa95…f806d8`, pipe `\\.\pipe\buildwarden-hyperv-service (protocol 3)`.
- `sc.exe qc BuildWardenHyperVService`: exit 0; WIN32_OWN_PROCESS, AUTO_START, ERROR_CONTROL
  NORMAL, `"C:\Program Files\BuildWarden\warden-hyperv-service.exe" run`, LocalSystem.
- Directory: one file, 5,283,328 bytes. `icacls`: inherited; full control for
  TrustedInstaller, SYSTEM, Administrators (and CREATOR OWNER, inherit-only); Users and the
  two application package groups read and execute. Owner of both: BUILTIN\Administrators.
  Only LocalSystem, Administrators and TrustedInstaller can write, as install requires.
- `Get-FileHash`: dist and installed both `2356FA954E8C3CE04461B80E61AD3200B31BBF86B37F95CF59E9C09EF3F806D8`,
  equal to the printed hash.
- Second `install`: exit 1, "ERROR: BuildWardenHyperVService is already installed (…) To fix:
  run warden-hyperv-service.exe uninstall, then install".
- `Get-Service`: Running, Automatic. (N1, N7 for install)

## Case 3 (session): ping. Pass.

- `request ping`: exit 0, `{"version":3,"ok":true,"service_version":"dev"}`. The client
  compares the pipe server's process id with the service's before sending, so the answer
  shows the comparison held.
- `sc.exe queryex BuildWardenHyperVService` non-elevated: exit 0, RUNNING, PID 36560. (N1, N3)

## Case 4 (session): ensure_network. Fail.

Session error first, not a case result: three requests with the build ID `r1214095801`
(11 characters) were refused `invalid_build_id` ("build_id must be eight lowercase letters
and digits"), exit 1 each, host unchanged. They count among case 7's refusals.

With build ID `v1409581`:

- `request ensure_network --build-id v1409581 --network warden-dev`: exit 1,
  `{"ok":false,"error":{"code":"host_failed","message":"read the switch warden-v1409581: Value cannot be null.  Parameter name: name"}}`.
- Again: the same. Without `--network`: the same (not `nat_unusable`).
- `Get-VMSwitch`, `Get-NetNat`, `Get-NetIPAddress` after: as case 1 recorded; nothing created.

Cause, reproduced non-elevated outside the service: under decision 25's environment
(`SystemRoot`, `windir`, `PATH`, `PSModulePath`, `BWHVS_MODULES`, nothing else),
`Hyper-V\Get-VMSwitch`, `Get-VMNetworkAdapter -ManagementOS` and `Get-VMNetworkAdapter -All`
each throw "Value cannot be null. Parameter name: name". With `COMPUTERNAME` added and
nothing else, each works (5, 3, 3). `NetAdapter\Get-NetAdapter -IncludeHidden`,
`NetNat\Get-NetNat` and `NetTCPIP\Get-NetIPAddress` work without it. The Hyper-V module
takes its default `-ComputerName` from `$env:COMPUTERNAME`. Of `USERNAME`, `USERPROFILE`
and `TEMP`, none alone fixes it. N2 fails as built. Decision 25 provides for this ("what
else PowerShell needs to start is found by the builder … and added as a constant or a value
asked of Windows"); Windows CI has no Hyper-V, so it could not show it.

The round ends at case 4, as the design says; case 13 runs. Cases 5 to 12 were not run.

## Case 13 (Jeff, then session): uninstall and the end state. Pass.

Nothing to remove by Id first: the round created no VM, switch, account or NAT.

- Jeff, `uninstall`: exit 0; "service: removed", "event source: removed", "file: removed",
  "directory: removed", and the two commands for the service's NAT (not created this round,
  so not run).
- `sc.exe qc BuildWardenHyperVService`: exit 1060. Event source key
  `HKLM:\SYSTEM\CurrentControlSet\Services\EventLog\Application\BuildWardenHyperVService`:
  absent. File and directory: absent (case 1 recorded no directory).
- Second `uninstall`: exit 0, "BuildWardenHyperVService is not installed."
- Session, `request ping`: exit 1, "the service does not answer on
  \\.\pipe\buildwarden-hyperv-service … To fix: install it from an elevated shell
  (warden-hyperv-service.exe install), or start it".
- Session, case 1's reads again: `WardenHyperV` as recorded (LocalSystem, AUTO_START, same
  path, Running); `Get-NetNat`, `Get-VMSwitch` (names and Ids), `Get-VM`, `Get-LocalUser` and
  the directory equal case 1. (N7, N9)

## Result

Fail at case 4: `ensure_network` answers `host_failed` ("Value cannot be null. Parameter
name: name") because decision 25's environment lacks `COMPUTERNAME`, which the Hyper-V
module needs. Cases 1, 2, 3 and 13 pass; 5 to 12 and the profile's check (N14) not run.
f7 waits for the next round.
