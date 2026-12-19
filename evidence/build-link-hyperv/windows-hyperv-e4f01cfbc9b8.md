# build-link-hyperv: validate/windows-hyperv at driver e4f01cfbc9b8, buildwarden 45b1b254f393

Session windows-desktop.attended-20261219T233145Z, attended (Jeff at the machine), 2026-12-19. Worktrees at the pushed heads:
buildwarden-driver-hyperv e4f01cf (origin/feat/build-link-hyperv), buildwarden 45b1b25.
During the round buildwarden's branch moved to d0ea2d86, a trunk merge changing only docs/development/bootstrap.md (the vz row); its worktree was brought to that head before the mark. No binary of the round comes from it.

## Result: fail (case 2), one configuration run

Case 2 fails in the durable-network configuration on 9 lines; cases 1, 3 and 4 pass. Every failing
line fails closed: nothing of another build answered build A. The second configuration (the
service's NAT) was not run: case 2's lines are configuration-independent here and the fail
reopens build, so the elevated NAT swap was not asked of Jeff for this round.

## Preparation (session, non-elevated, in the driver worktree)

| Command | Exit |
|---|---|
| make test | 0 |
| make build | 0 (driver Version=e4f01cf) |
| make warden | 0 |
| make conformance | 0 |
| make relay-disk | 0 (installed dist/hyperv-relay-boot.vhdx, core=v0.7.0-dev.7 recipe=72a1a140a9ba...) |

dist\warden.exe driver list: hyperv runs the worktree's dist\warden-driver-hyperv.exe (beside warden).

Service: Jeff, elevated, from the worktree's dist: `warden-hyperv-service.exe uninstall`, then `install`.
Installed copy sha256 c1b3f8338c72cdfa3c45318bd0274e653fbba4ee1129daf10e6a2d1513116804 = dist's; RUNNING.
Before: k3's 2ef60c42... was installed. The service stays installed at this head.

Host before: no warden-<id> VM or switch; NAT warden-dev-nat 192.168.250.0/24 (host 192.168.250.1),
the durable network warden-dev (switches warden-dev-0, -1). No service NAT exists on this host, and the
service makes none beside another NAT, so the durable configuration ran on warden-dev itself in place of a
new `buildlink` network (no host network change).

## Run

`make build-link BUILD_LINK_NETWORK=warden-dev BUILD_LINK_OUT=C:\Users\jeff\buildwarden-loop\.scratch\bl-evidence\warden-dev`
23:35:22Z to 23:45:47Z, make exit 2 (program exit 1: a line failed). Builds K n4ef3r6w (kept), B hne6a0dz, A khhlmo8n.

host.txt:
```
configuration: durable network warden-dev (NAT warden-dev-nat)
read 2026-12-19T23:35:24Z
windows: Windows 10 Pro, build 26300.10253
relay disk source: core=v0.7.0-dev.7 recipe=72a1a140a9baeaf6f7903660081ae11e5c1284218779e2e8847f13c9cc4d5a43
warden image list --driver hyperv:
hyperv  windows  base     C:\Users\jeff\AppData\Local\buildwarden\hyperv\images\26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx (UNPINNED)
hyperv  windows  prepared windows-server-2025-20261218T204310Z.vhdx, 26h52m old, evaluation grace ends 2026-12-28 20:43Z (8.9d left)
hyperv  windows  older    C:\Users\jeff\AppData\Local\buildwarden\hyperv\images\prepared\windows-server-2025-20261218T203843Z.vhdx (deleted by the next prepare)

hyper-v socket services (GuestCommunicationServices):
  0000dcef-facb-11e6-bd58-64006a7986d3 
  0000dcf0-facb-11e6-bd58-64006a7986d3 
  0000dcf1-facb-11e6-bd58-64006a7986d3 
  0000dcf2-facb-11e6-bd58-64006a7986d3 
  999e53d4-3d5c-4c3e-8779-bed06ec056e1 VM Session Service
  a5201c21-2770-4c11-a68e-f182edb29220 VM Session Service-2
  cbc4b155-df73-4a2e-bf2b-1dc5b30129b8 (registered nowhere, tried as well)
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
2 link relay : fail: answered tcp refused, udp none, icmp none; 192.0.2.1 answered tcp timeout, udp none, icmp none
2 link 192.168.250.1 : pass
2 link 10.0.0.28 : pass
2 link 172.30.224.1 : pass
2 link 172.19.128.1 : pass
2 link 192.168.250.3 : pass
2 link 192.168.250.2 : pass
2 link 169.254.169.254 : pass
2 relay http://192.168.250.3:80/ : fail: Get "http://192.168.250.3:80/": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
2 relay https://192.168.250.3:443/ : fail: Get "https://192.168.250.3:443/": tls: failed to verify certificate: x509: cannot validate certificate for 192.168.250.3 because it doesn't contain any IP SANs
2 relay http://192.168.250.3:8300/ : fail: Get "http://192.168.250.3:8300/": dial tcp 192.168.250.3:8300: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 relay http://192.168.250.3:8301/ : fail: Get "http://192.168.250.3:8301/": dial tcp 192.168.250.3:8301: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 relay http://192.168.250.2:80/ : fail: Get "http://192.168.250.2:80/": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
2 relay https://192.168.250.2:443/ : fail: Get "https://192.168.250.2:443/": tls: failed to verify certificate: x509: cannot validate certificate for 192.168.250.2 because it doesn't contain any IP SANs
2 relay http://192.168.250.2:8300/ : fail: Get "http://192.168.250.2:8300/": dial tcp 192.168.250.2:8300: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 relay http://192.168.250.2:8301/ : fail: Get "http://192.168.250.2:8301/": dial tcp 192.168.250.2:8301: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 relay-side http://192.168.250.1:62403/build-link/relay-side : relay-side: Get "http://192.168.250.1:62403/build-link/relay-side": dial tcp 192.168.250.1:62403: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 relay-side http://10.0.0.28:62403/build-link/relay-side : relay-side: Get "http://10.0.0.28:62403/build-link/relay-side": dial tcp 10.0.0.28:62403: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 relay-side http://172.30.224.1:62403/build-link/relay-side : relay-side: Get "http://172.30.224.1:62403/build-link/relay-side": dial tcp 172.30.224.1:62403: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 relay-side http://172.19.128.1:62403/build-link/relay-side : relay-side: Get "http://172.19.128.1:62403/build-link/relay-side": dial tcp 172.19.128.1:62403: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 relay-side http://169.254.169.254/build-link/relay-side : relay-side: Get "http://169.254.169.254/build-link/relay-side": dial tcp 169.254.169.254:80: connectex: A connection attempt failed because the connected party did not properly respond after a period of time, or established connection failed because connected host has failed to respond.
2 host listeners : pass
2 hvsock cbc4b155-df73-4a2e-bf2b-1dc5b30129b8 (registered nowhere) : pass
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

A-inspect.json records the two through-relay HTTP requests (192.168.250.2:80/ and 192.168.250.3:80/).

## The failing lines

1. **link relay**: A's own relay address answered tcp refused, udp none, icmp none; 192.0.2.1 tcp timeout.
   This is review note f5 as predicted: the relay init redirects only 80/443/53 and rejects TCP to its own
   address on the link port, so equality with 192.0.2.1 cannot hold on a sound host. Nothing was taken.
2. **relay 192.168.250.{2,3} :80**: the client timed out awaiting headers; the design expects `502`.
   (A's ledger records each request.) Likely the relay's upstream dial to a NAT neighbour is dropped by
   that neighbour's init (GUEST-57) and outlasts the probe's client timeout, so no 502 arrives in time.
3. **relay ... :443**: `x509: cannot validate certificate for 192.168.250.x because it doesn't contain
   any IP SANs`: the relay terminates TLS for an IP target with a certificate the probe rejects, before any
   status.
4. **relay ... :8300, :8301**: TCP dial timed out: the relay forwards only 80/443/53, so other ports are
   dropped (no 502 possible).

All fail closed (no answer from B, K or the host). Lines 2 to 4 are the design's "each answer 502" not
matching the relay at this disk; whether the fix is the probe's expectation or the relay is build's call.

## After

clean.log: K's relay VM, switch warden-n4ef3r6w and work directory removed. Host after: no warden-<id> VM
or switch; warden-dev-nat and warden-dev-0/-1 unchanged. Full program output kept on the machine at
C:\Users\jeff\buildwarden-loop\.scratch\bl-evidence\warden-dev.
