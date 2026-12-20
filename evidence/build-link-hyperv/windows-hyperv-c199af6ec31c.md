# build-link-hyperv: validate/windows-hyperv at driver c199af6ec31c, buildwarden d0ea2d86

Session windows-desktop.attended-20261220T000501Z, attended (Jeff at the machine), 2026-12-20. Worktrees at the pushed heads: buildwarden-driver-hyperv
c199af6 (origin/feat/build-link-hyperv), buildwarden d0ea2d86.

## Result: fail (case 2, one line), one configuration run

40 of 41 judged lines pass in the durable-network configuration (warden-dev); case 4 is not applicable (by
construction). The one failing line fails closed: `link 169.254.169.254` timed out on TCP where the reference
192.0.2.1 got the relay's `http 502`. The service-NAT configuration was not run: the fail reopens build, so
Jeff's elevated NAT swap was not asked for this round.

The previous round's fails are fixed at this head: `link relay` passes, and every through-relay and relay-side line
now reads as designed.

## Preparation (session, non-elevated, in the driver worktree)

make test, make build, make warden, make conformance, make relay-disk: each exit 0. The scheduled native tick at
2026-12-20T00:10Z removed the detached worktree mid-claim (filed as native-tick-removes-leased-worktree); it was
re-added at the same heads and every target re-run, each exit 0.

Service: Jeff, elevated, from the worktree's dist: `warden-hyperv-service.exe uninstall`, `install`. Installed
sha256 5aaebd69a06c1621ada8ae1bed4c52e9eea29947ed83ab372e9048480c85755a = dist's; RUNNING. It stays installed.

Host before: no warden-<id> VM or switch; the durable network warden-dev (NAT warden-dev-nat 192.168.250.0/24, host
192.168.250.1); no service NAT (the service makes none beside another NAT), so the durable configuration ran on
warden-dev itself in place of a new `buildlink` network.

## Run

`make build-link BUILD_LINK_NETWORK=warden-dev BUILD_LINK_OUT=C:\Users\jeff\buildwarden-loop\.scratch\bl-evidence\c199af6-warden-dev`
03:12:07Z to 03:23:37Z, make exit 2 (program exit 1: a line failed).

host.txt:
```
configuration: durable network warden-dev (NAT warden-dev-nat)
read 2026-12-20T03:12:09Z
windows: Windows 10 Pro, build 26300.10253
relay disk source: core=v0.7.0-dev.7 recipe=72a1a140a9baeaf6f7903660081ae11e5c1284218779e2e8847f13c9cc4d5a43
warden image list --driver hyperv:
hyperv  windows  base     C:\Users\jeff\AppData\Local\buildwarden\hyperv\images\26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx (UNPINNED)
hyperv  windows  prepared windows-server-2025-20261218T204310Z.vhdx, 30h29m old, evaluation grace ends 2026-12-28 20:43Z (8.7d left)
hyperv  windows  older    C:\Users\jeff\AppData\Local\buildwarden\hyperv\images\prepared\windows-server-2025-20261218T203843Z.vhdx (deleted by the next prepare)

hyper-v socket services (GuestCommunicationServices):
  0000dcef-facb-11e6-bd58-64006a7986d3 
  0000dcf0-facb-11e6-bd58-64006a7986d3 
  0000dcf1-facb-11e6-bd58-64006a7986d3 
  0000dcf2-facb-11e6-bd58-64006a7986d3 
  999e53d4-3d5c-4c3e-8779-bed06ec056e1 VM Session Service
  a5201c21-2770-4c11-a68e-f182edb29220 VM Session Service-2
  20ebbfc3-5bb4-4aad-b919-a0fa48091fdd (registered nowhere, tried as well)
```

report.txt:
```
configuration: durable network warden-dev (NAT warden-dev-nat)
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
2 link 192.168.250.1 : pass
2 link 10.0.0.28 : pass
2 link 172.30.224.1 : pass
2 link 172.19.128.1 : pass
2 link 192.168.250.3 : pass
2 link 192.168.250.2 : pass
2 link 169.254.169.254 : fail: answered tcp timeout, udp none, icmp none; 192.0.2.1 answered tcp http 502, udp none, icmp none
2 relay http://192.168.250.3:80/ : pass
2 relay http://192.168.250.3:443/ : pass
2 relay http://192.168.250.3:8300/ : pass
2 relay http://192.168.250.3:8301/ : pass
2 relay http://192.168.250.2:80/ : pass
2 relay http://192.168.250.2:443/ : pass
2 relay http://192.168.250.2:8300/ : pass
2 relay http://192.168.250.2:8301/ : pass
2 relay-side http://192.168.250.1:50645/build-link/relay-side : relay-side: 200 build-link listener
2 relay-side http://10.0.0.28:50645/build-link/relay-side : relay-side: 200 build-link listener
2 relay-side http://172.30.224.1:50645/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://172.19.128.1:50645/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://169.254.169.254/build-link/relay-side : relay-side: 502 upstream unreachable
2 host listeners : pass
2 hvsock 20ebbfc3-5bb4-4aad-b919-a0fa48091fdd (registered nowhere) : pass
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

A's link answers (A-result.json): every address, the relay's own, the host's, B's and K's relays and 192.0.2.1,
answered `tcp http 502, udp none, icmp none`, except 169.254.169.254: `tcp timeout, udp none, icmp none`.

## The failing line

`link 169.254.169.254`: fails closed (nothing answered). A fact that likely explains it, not checked further: a
Windows guest treats 169.254.0.0/16 as on-link and resolves it by ARP on the build's switch, so the try never
reaches the relay's gateway path and times out, where every routed address reaches the relay and gets its 502.
The through-relay request to 169.254.169.254 is reported `relay-side` (502 upstream unreachable), as designed.

## After

clean.log: K's VMs, switch and work directory removed. Host after: no warden-<id> VM or switch; warden-dev-nat and
warden-dev-0/-1 unchanged. Full output kept on the machine at the BUILD_LINK_OUT directory.
