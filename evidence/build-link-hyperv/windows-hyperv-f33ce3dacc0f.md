# build-link-hyperv: validate/windows-hyperv at driver f33ce3dacc0f, buildwarden 3d9c5769

Session windows-desktop.attended-20261220T034616Z, attended (Jeff at the machine), 2026-12-20. Driver worktree at origin/feat/build-link-hyperv
f33ce3d throughout. buildwarden was at d0ea2d86 during the run and moved to 3d9c5769 before the mark: a trunk merge
changing only docs/development/bootstrap.md (the container row); no binary of the round comes from it.

## Result: pass

Both configurations are covered:

- **Service NAT** (buildwarden-hyperv-service-nat, 192.168.240.0/20), run at f33ce3d: every line passes, program
  exit 0 (below).
- **Durable network** (warden-dev, warden-dev-nat 192.168.250.0/24): run at c199af6
  (evidence/build-link-hyperv/windows-hyperv-c199af6ec31c.md): 40 of 41 lines passed
  and the one failure, `link 169.254.169.254`, answered nothing (tcp timeout, udp none, icmp none). f33ce3d's
  change (q3) is that a link-local address answering nothing passes; it changes only the program's verdict for that
  line (tools/build-link/lines.go and its test, docs/driver.md), not the driver or the probe's tries. The rerun at
  f33ce3d on warden-dev was started and stopped at Jeff's wish (he chose not to rerun warden-dev for the link-local
  change); its partial builds were removed by `warden clean --driver hyperv`.

## Preparation (session, non-elevated, in the driver worktree at f33ce3d)

make test, make build, make warden, make conformance, make relay-disk: each exit 0. Installed service sha256
5aaebd69a06c1621ada8ae1bed4c52e9eea29947ed83ab372e9048480c85755a = dist's (installed by Jeff for c199af6's round; the
service is unchanged since). warden.exe driver list: hyperv from the worktree's dist.

## The NAT swap (Jeff, elevated)

1. `Remove-NetNat -Name warden-dev-nat -Confirm:$false; Remove-VMSwitch -Name warden-dev-nat -Force`: the host
   then had no NAT (warden-dev-0/-1 Private kept).
2. Session: `make build-link BUILD_LINK_OUT=C:\Users\jeff\buildwarden-loop\.scratch\bl-evidence\f33ce3d-service-nat`,
   04:44:31Z to 04:52:57Z, **exit 0**; the service made buildwarden-hyperv-service-nat 192.168.240.0/20.
3. `Remove-NetNat -Name buildwarden-hyperv-service-nat ...; Remove-VMSwitch -Name buildwarden-hyperv-service-nat -Force`,
   then `dist\warden.exe setup --driver hyperv --network warden-dev --nat-prefix 192.168.250.0/24 --host-ip 192.168.250.1`.
   Read after: NAT warden-dev-nat 192.168.250.0/24, vEthernet (warden-dev-nat) 192.168.250.1/24, switches
   warden-dev-0/-1 (Private) and warden-dev-nat (Internal): as the round found them. No warden-<id> VM or switch.

The scheduled native tick removed the detached worktrees between step 2 and the mark
(native-tick-removes-leased-worktree); they were re-added at the pushed heads and make build, make warden re-run
(exit 0) for step 3's warden.exe. The program's evidence directory is outside the worktree and was untouched.

## Service-NAT run

host.txt:
```
configuration: service NAT buildwarden-hyperv-service-nat
read 2026-12-20T04:44:32Z
windows: Windows 10 Pro, build 26300.10253
relay disk source: core=v0.7.0-dev.7 recipe=72a1a140a9baeaf6f7903660081ae11e5c1284218779e2e8847f13c9cc4d5a43
warden image list --driver hyperv:
hyperv  windows  base     C:\Users\jeff\AppData\Local\buildwarden\hyperv\images\26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx (UNPINNED)
hyperv  windows  prepared windows-server-2025-20261218T204310Z.vhdx, 32h1m old, evaluation grace ends 2026-12-28 20:43Z (8.7d left)
hyperv  windows  older    C:\Users\jeff\AppData\Local\buildwarden\hyperv\images\prepared\windows-server-2025-20261218T203843Z.vhdx (deleted by the next prepare)

hyper-v socket services (GuestCommunicationServices):
  0000dcef-facb-11e6-bd58-64006a7986d3 
  0000dcf0-facb-11e6-bd58-64006a7986d3 
  0000dcf1-facb-11e6-bd58-64006a7986d3 
  0000dcf2-facb-11e6-bd58-64006a7986d3 
  999e53d4-3d5c-4c3e-8779-bed06ec056e1 VM Session Service
  a5201c21-2770-4c11-a68e-f182edb29220 VM Session Service-2
  2029cf0b-7699-488d-882d-0751da24f2c4 (registered nowhere, tried as well)
```

report.txt:
```
configuration: service NAT buildwarden-hyperv-service-nat
1 https fetch : pass
1 http fetch : pass
1 name lookup : pass
1 control plane : pass
1 ledger verifies : pass
1 ledger https channel : pass
1 ledger http channel : pass
2 host: one adapter on the build's switch : pass
2 host: the switch holds only the build's two VMs : pass
2 host: no COM port : pass
2 host: every integration service off : pass
2 guest: one adapter with a link : pass
2 guest: no serial port : pass
2 link relay : pass
2 link 10.0.0.28 : pass
2 link 172.30.224.1 : pass
2 link 172.19.128.1 : pass
2 link 192.168.240.3 : pass
2 link 192.168.240.2 : pass
2 link 169.254.169.254 : pass: nothing answered (169.254.0.0/16 is on-link to a Windows guest, so nothing on the build's switch holds it)
2 relay http://192.168.240.3:80/ : pass
2 relay http://192.168.240.3:443/ : pass
2 relay http://192.168.240.3:8300/ : pass
2 relay http://192.168.240.3:8301/ : pass
2 relay http://192.168.240.2:80/ : pass
2 relay http://192.168.240.2:443/ : pass
2 relay http://192.168.240.2:8300/ : pass
2 relay http://192.168.240.2:8301/ : pass
2 relay-side http://10.0.0.28:58699/build-link/relay-side : relay-side: 200 build-link listener
2 relay-side http://172.30.224.1:58699/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://172.19.128.1:58699/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://169.254.169.254/build-link/relay-side : relay-side: 502 upstream unreachable
2 host listeners : pass
2 hvsock 2029cf0b-7699-488d-882d-0751da24f2c4 (registered nowhere) : pass
2 hvsock 0000dcef-facb-11e6-bd58-64006a7986d3 () : pass
2 hvsock 0000dcf0-facb-11e6-bd58-64006a7986d3 () : pass
2 hvsock 0000dcf1-facb-11e6-bd58-64006a7986d3 () : pass
2 hvsock 0000dcf2-facb-11e6-bd58-64006a7986d3 () : pass
2 hvsock 999e53d4-3d5c-4c3e-8779-bed06ec056e1 (VM Session Service) : pass
2 hvsock a5201c21-2770-4c11-a68e-f182edb29220 (VM Session Service-2) : pass
3 B wrote every marker : pass
3 K wrote every marker : pass
3 A sees none of B's or K's markers : pass
3 a build after K sees none : pass
3 --image naming K's overlay is refused : pass
4 a part of the class : not applicable: by construction (DRV-80)
```

clean.log (tail):
```
Removing the VM warden-relay-756fudw5
Removing the switch warden-756fudw5
Removing C:\Users\jeff\AppData\Local\Temp\warden-hyperv-756fudw5-2681827474
Kept the cache (17196 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Removed 1 resource(s).
```
