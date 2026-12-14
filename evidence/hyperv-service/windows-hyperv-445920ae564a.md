# hyperv-service: windows-hyperv at 445920ae564a, attended

- Session: `windows-desktop.attended-20261214T173703Z`, attended with Jeff, on `windows-desktop`; the second round of the
  session, after case 4 failed at 483b193a2a1e (evidence/hyperv-service/windows-hyperv-483b193a2a1e.md)
  and build fixed it (`COMPUTERNAME` asked of Windows).
- `origin/feat/hyperv-service` after `git fetch origin`: `445920ae564a87fa861dce027121d47892005837`.
- Worktree `.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service`, at that head, clean.
- `make test`: exit 0, five packages ok (answered from Go's test cache: the builder ran
  them at this head on this machine). `make build`: exit 0, `dist/warden-hyperv-service.exe`
  5,285,888 bytes, SHA-256 `35245CB41C9960EDCE6F9DE63B6B095F09D942A6DC8A2D53F4C2002227E23FA0`.

## Case 1 (session): before. Pass.

Session shell: not elevated, member of Hyper-V Administrators. Identical to round 1's case 1:
`WardenHyperV` LocalSystem, AUTO_START, `C:\Users\jeff\AppData\Local\warden\service\warden.exe hyperv service run`,
Running; `BuildWardenHyperVService` exit 1060; NAT `warden-dev-nat` 192.168.250.0/24; switches
warden-dev-nat 3f9e7635…, warden-dev-0 801b7a69…, warden-dev-1 de585d46… (Private),
Default Switch c08cb7b8…, WSL (Hyper-V firewall) 790e58b4…; VM podman-machine-default
f1d9e537… Off; local users Administrator, DefaultAccount, Guest, jeff, WDAGUtilityAccount;
`C:\Program Files\BuildWarden` absent.

## Case 2 (Jeff, elevated): install. Pass.

`case2.ps1` in Jeff's elevated shell (elevated: True). `install` exit 0: LocalSystem,
automatic start, file `C:\Program Files\BuildWarden\warden-hyperv-service.exe`, sha256
`35245cb4…e23fa0`, pipe protocol 3. `sc.exe qc`: exit 0, AUTO_START, ERROR_CONTROL NORMAL,
`"C:\Program Files\BuildWarden\warden-hyperv-service.exe" run`, LocalSystem. Directory: the
one file, 5,285,888 bytes; `icacls` of both: write only for TrustedInstaller, SYSTEM and
Administrators (CREATOR OWNER inherit-only), Users and package groups read/execute; owner
BUILTIN\Administrators. `Get-FileHash` dist = installed = printed. Second `install`: exit 1,
"already installed … To fix: run warden-hyperv-service.exe uninstall, then install". Service
Running, Automatic. (N1, N7)

## Case 3 (session): ping. Pass.

`request ping`: exit 0, `{"version":3,"ok":true,"service_version":"dev"}`.
`sc.exe queryex` non-elevated: RUNNING, PID 36692. (N1, N3)

## Case 4 (session): ensure_network. Pass; the durable-network branch.

Build ID `k4oqtezw` (random, eight characters).

- `request ensure_network --build-id k4oqtezw --network warden-dev`: exit 0,
  `build_switch` warden-k4oqtezw, `build_switch_id` 03c3dae6-8e8b-4821-a556-ae3ef42ddc3b,
  `build_switch_created` true, `nat` warden-dev-nat, `nat_switch_id`
  3f9e7635-c75f-42f8-9407-d1965b03394c, `nat_created` false, `nat_prefix` 192.168.250.0/24,
  `host_ip` 192.168.250.1.
- `Get-VMSwitch`: warden-k4oqtezw 03c3dae6… Private, added; the rest as case 1.
  `Get-NetNat`: warden-dev-nat 192.168.250.0/24. `Get-NetIPAddress`: `vEthernet
  (warden-dev-nat)` ifIndex 20, 192.168.250.1/24: the host vNIC of the NAT's switch is
  `vEthernet (<NAT>)` and its one address is the answer's. (N2, N4, N13)
- Again: exit 0, the same answer with `build_switch_created` false.
- Without `--network`: exit 1, `nat_unusable` "the host already has the NAT warden-dev-nat,
  so the service's cannot be made", fix "send the durable network's name, or remove that NAT
  from an elevated shell (Remove-NetNat)". `Get-VMSwitch` and `Get-NetNat` as before it. (N6)
- The no-NAT branch (`nat_created` true) is not shown on this machine; it rests on tier 0.

## Case 5 (session): teardown with a VM attached. Pass.

`New-VM -Name bwhvs-case5-k4oqtezw -NoVHD -Generation 2 -SwitchName warden-k4oqtezw`:
VM a3d25094-bb7e-4bc9-83f4-0fa4cfae50c4, Off. `request teardown_network --build-id
k4oqtezw`: exit 1, `in_use` "the switch warden-k4oqtezw has 1 VM network adapter attached",
`teardown` result `not_removed`, `attached` 1. The switch is still there. Undone:
`Remove-VM -Force`, VM gone. (N5)

## Case 6 (session): teardown without. Pass.

`request teardown_network --build-id k4oqtezw`: exit 0, result `removed`. `Get-VMSwitch`
no longer shows it, at once; `Get-NetNat` unchanged. Again: exit 0, result `absent`. (N4, N10)

## Case 7 (session): refusals over the real pipe. Pass.

- `request ensure_network --build-id ABCDEFGH`: exit 1, `invalid_build_id`.
- `request ensure_network --build-id abcdefgh --network bad_name!`: exit 1, `invalid_network`.
- Switch Ids before and after: unchanged.
- Event log, Application, source BuildWardenHyperVService, Id 12 at 12:10:04 (28 s later):
  "refused requests in the last minute: invalid_build_id 1, invalid_network 1"; no request
  text. (N8)

## Case 8 (session, Jeff): names held twice. Pass.

- Session: `request ensure_network --build-id w70kof51 --network warden-dev`: exit 0,
  warden-w70kof51 d6829e73-c3b3-484c-a29d-940cb000dd7f created.
- Jeff (`case8-9a.ps1`, elevated): `New-VMSwitch -Name warden-w70kof51 -SwitchType Private`
  succeeded, 3729a8c7-a663-4c77-bbb5-460b8084970d: **Windows allows two switches of one
  name.** `Get-VMSwitch -Name WARDEN-W70KOF51` found both: **names match without regard to
  case.** (N11)
- Session: `ensure_network` exit 1 and `teardown_network` exit 1, both `ambiguous_name` "2
  switches are named warden-w70kof51", teardown result `not_removed`; both switches remain.
- Undone: Jeff removed both by Id (`case8-10-12.ps1`); neither present.

## Case 9 (Jeff, session): what a member can do directly. Recorded.

- Jeff made `bwhvs-case9` 46a9b933-21c5-447d-a6b3-fc32d34f990e. The session, non-elevated,
  a member of Hyper-V Administrators: `New-VMSwitch bwhvs-case9-session` created
  7e3033b4-f2b9-4398-8878-69ebaf1817ca; `Rename-VMSwitch` to `bwhvs-case9-renamed` done;
  `Remove-VMSwitch` of it done. **A member can create, rename and remove switches directly.**
  (N12)
- Jeff: switch `bwhvs-case9b` a2a31d95-45f4-4aee-b4ff-0f7ca3d18888 with diskless VM
  `bwhvs-case9b-vm` 07a56cd1-8d57-4d0d-abf7-36ba41aa8705 (Off) attached: `Remove-VMSwitch
  -Force` returned without error and the switch is gone; the VM's adapter then shows no
  switch. **A switch with a stopped VM's adapter attached can be removed.** (N10)
- Undone: the session removed 7e3033b4… by Id; Jeff removed the VM and a2a31d95…; the test
  switch was already removed. None present.

## Case 10 (Jeff): a non-member. Pass.

`case8-10-12.ps1`: throwaway local account `bwhvs10` (random password, never printed), in
no local group. As it, through `Start-Process -Credential`, the installed copy (SHA-256
`35245CB4…E23FA0`, the same file as dist's, which that account can read) ran `request ping`:
exit 1, "the service does not answer on \\.\pipe\buildwarden-hyperv-service: open …: Access
is denied." with the fix naming install, start, or joining Hyper-V Administrators. Undone:
account removed, its profile `C:\Users\bwhvs10` removed, the scratch directory removed. (N3)

## Case 11 (session): the event log. Pass.

Application log, source BuildWardenHyperVService, from 12:07:54: Id 1 "started: version
dev, protocol 3, pipe …"; one Id 10 entry per operation of cases 4 to 8 (k4oqtezw: three
ensure_network, three teardown_network; w70kof51: ensure, ensure `ambiguous_name`, teardown
`ambiguous_name`), each with made/found/removed/not removed and its time; Id 12 the refusals'
count; Id 2 "stopped" and Id 1 "started" at the case 12 restart. No request text. (N8)

An observation, not a judgment: `ensure_network` that creates a switch took 27 s, and one
that finds it 21 s (the Hyper-V cmdlets' start under LocalSystem); reads and refusals
2.5 to 8.5 s.

## Case 12 (Jeff, session): restart and rebuild. Pass.

Jeff: `Restart-Service BuildWardenHyperVService`, Running. Session: `request ping` exit 0.
`make build` in the worktree while the service ran (sources' times touched so it relinks):
exit 0, `dist/` rewritten at 12:15:06; the registered file's hash before and after
`35245CB41C9960EDCE6F9DE63B6B095F09D942A6DC8A2D53F4C2002227E23FA0`, unchanged; the
worktree clean. (N7)

## Case 13 (Jeff, then session): uninstall and the end state. Pass.

Nothing left to remove by Id: every VM, switch and account the round made was removed in
its case. The service's NAT was not created (the durable network was used).

- Jeff, `uninstall`: exit 0; service, event source, file and directory `removed`; the two
  NAT commands printed (not run). `sc.exe qc`: 1060. Event source key absent. File and
  directory absent (case 1 recorded none). Second `uninstall`: exit 0, "not installed".
- Session, `request ping`: exit 1, "the service does not answer … cannot find the file
  specified", the fix naming install or start.
- Session, case 1's reads again: `WardenHyperV` (LocalSystem, AUTO_START, same path,
  Running), the NAT, the switches with their Ids, the VM, the local accounts and the
  directory all equal case 1. (N7, N9)

## The profile's check (N14)

- The branch's `loop-profile.yaml` names `native.check.windows-hyperv: [sc.exe, query, vmms]`;
  run here: exit 0, vmms RUNNING.
- `dist/wf native -machine windows-desktop -check` (profiles at each trunk, so without this
  branch's): exit 1 on one line only, `buildwarden/buildwarden-relay toolchain: cargo
  --version: exec: "cargo": executable file not found`; no Rust toolchain on this machine.
  Not this item's; every other line ok, the windows-hyperv relay boot disk current.

## f7 (note)

The address read under LocalSystem returned the NAT switch's one address (case 4,
`host_ip` 192.168.250.1 = `Get-NetIPAddress`). The path f7 describes (a failed read taken as
"no address") was not reached; f7 stays a note.

## Result

Pass: cases 1 to 13 ran at 445920ae564a and showed what the design expects; the machine
ends as it began.
