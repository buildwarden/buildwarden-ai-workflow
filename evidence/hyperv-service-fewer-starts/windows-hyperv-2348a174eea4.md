# hyperv-service-fewer-starts: validate/windows-hyperv (attended)

- Host: windows-hyperv on windows-desktop; session windows-desktop.attended-20261218T043558Z; Jeff at the machine for the elevated steps.
- Head: buildwarden/buildwarden-driver-hyperv feat/hyperv-service-fewer-starts at 2348a174eea41c089f8f2584622933d41111d4c6.
- `make test` exit 0; `make build` exit 0; dist\warden-hyperv-service.exe sha256 926ab0f63ce1784d109bdc85dd41108aac503ccecc581daf8cfa1816cd6b77d1.

## 1. Host before

NAT warden-dev-nat 192.168.250.0/24; switches Default Switch, warden-dev-0, warden-dev-1, warden-dev-nat,
WSL (Hyper-V firewall); BuildWardenHyperVService installed and Running, the k3-hyperv-binary round's
(C:\Program Files\BuildWarden\warden-hyperv-service.exe, sha256 cb7ced635c4ba771..., written 2026-12-17T19:15:40Z).

## 2. Reinstall (Jeff, elevated), 04:37:21Z

uninstall exit 0 (service, event source, file, directory removed; networks left); install exit 0,
installed sha256 926ab0f63ce1784d..., protocol 3, Running.

## 3. tools\native\service-timing.ps1 -Network warden-dev (not elevated), exit 0

```
ping: exit 0 {"version":3,"ok":true,"service_version":"dev"}

== one ensure_network, then one teardown_network ==
ensure_network s4n26jp6: exit 0, the client waited 9.936 s
    {"version":3,"ok":true,"network":{"build_switch":"warden-s4n26jp6","build_switch_id":"481be1d3-b603-4aa7-85ea-e89e226e8e37","build_switch_created":true,"nat":"warden-dev-nat","nat_switch_id":"3f9e7635-c75f-42f8-9407-d1965b03394c","nat_created":false,"nat_prefix":"192.168.250.0/24","host_ip":"192.168.250.1"}}
teardown_network s4n26jp6: exit 0, the client waited 6.082 s
    {"version":3,"ok":true,"teardown":{"build_switch":"warden-s4n26jp6","result":"removed"}}

== two ensure_network requests at once ==
ensure_network uozjhuhv: exit 0, the client waited 8.956 s
    {"version":3,"ok":true,"network":{"build_switch":"warden-uozjhuhv","build_switch_id":"c81bb523-72e3-4b8f-b3c8-4510325f3316","build_switch_created":true,"nat":"warden-dev-nat","nat_switch_id":"3f9e7635-c75f-42f8-9407-d1965b03394c","nat_created":false,"nat_prefix":"192.168.250.0/24","host_ip":"192.168.250.1"}}
ensure_network lo5ynf7h: exit 0, the client waited 18.160 s
    {"version":3,"ok":true,"network":{"build_switch":"warden-lo5ynf7h","build_switch_id":"92aae021-852f-4344-97fe-d0ebbb04103b","build_switch_created":true,"nat":"warden-dev-nat","nat_switch_id":"3f9e7635-c75f-42f8-9407-d1965b03394c","nat_created":false,"nat_prefix":"192.168.250.0/24","host_ip":"192.168.250.1"}}

== removing the build switches this run asked for ==
teardown_network s4n26jp6: exit 0 {"version":3,"ok":true,"teardown":{"build_switch":"warden-s4n26jp6","result":"absent"}}
teardown_network uozjhuhv: exit 0 {"version":3,"ok":true,"teardown":{"build_switch":"warden-uozjhuhv","result":"removed"}}
teardown_network lo5ynf7h: exit 0 {"version":3,"ok":true,"teardown":{"build_switch":"warden-lo5ynf7h","result":"removed"}}

== the service's entries (event 10) since this run began ==
20:38:25.656 ensure_network for build s4n26jp6: ok; made: the switch warden-s4n26jp6; found: the NAT warden-dev-nat; removed: nothing; not removed: nothing; took 9.924s
20:38:31.742 teardown_network for build s4n26jp6: ok; made: nothing; found: nothing; removed: the switch warden-s4n26jp6; not removed: nothing; took 6.071s
20:38:40.702 ensure_network for build uozjhuhv: ok; made: the switch warden-uozjhuhv; found: the NAT warden-dev-nat; removed: nothing; not removed: nothing; took 8.943s
20:38:49.912 ensure_network for build lo5ynf7h: ok; made: the switch warden-lo5ynf7h; found: the NAT warden-dev-nat; removed: nothing; not removed: nothing; took 18.146s
20:38:52.773 teardown_network for build s4n26jp6: ok; made: nothing; found: nothing; removed: nothing; not removed: nothing; took 2.838s
20:38:59.242 teardown_network for build uozjhuhv: ok; made: nothing; found: nothing; removed: the switch warden-uozjhuhv; not removed: nothing; took 6.451s
20:39:05.255 teardown_network for build lo5ynf7h: ok; made: nothing; found: nothing; removed: the switch warden-lo5ynf7h; not removed: nothing; took 5.999s
```

(event 10's times are local, UTC-8: 20:38 is 04:38Z.) The service's PowerShell starts (Windows PowerShell
event 400 with -EncodedCommand) per request: ensure_network 3, teardown_network 2, the two at once 6
together, teardown of an absent switch 1.

## 4. Compared with evidence/k3-hyperv-binary/windows-hyperv-46525d7c88ce.md

| | k3 round | this round |
|---|---|---|
| ensure_network | 24.6 s (10 starts) | 9.9 s (3) |
| teardown_network | 8.0 s (3 starts) | 6.1 s (2) |
| second of two at once | 48.8 s | 18.1 s |

Every request answered ok; each ensure_network answered nat warden-dev-nat, nat_prefix 192.168.250.0/24,
host_ip 192.168.250.1 (the ADDR lines read under the switch's Id); each teardown_network of a switch it
made answered removed (Get-VMSwitch in the same process after Remove-VMSwitch no longer lists it); no
warden-<id> switch of the run remains. No host_failed "read the network" (f4: no foreign line on
standard output for the read script, the create, or the free path of the remove script).

## Review note: a switch with an adapter attached (scratchpad fs\attached.ps1)

ensure_network att7je6a, then an Off VM (New-VM -NoVHD) with its adapter on warden-att7je6a:

```
04:39:17.708 ensure_network att7je6a
{"version":3,"ok":true,"network":{"build_switch":"warden-att7je6a","build_switch_id":"1f22f4a4-60bc-43fb-9a80-172e9205dece","build_switch_created":true,"nat":"warden-dev-nat","nat_switch_id":"3f9e7635-c75f-42f8-9407-d1965b03394c","nat_created":false,"nat_prefix":"192.168.250.0/24","host_ip":"192.168.250.1"}}
exit=0
04:39:28.946 VM fs-attach-att7je6a made (Off), adapter on warden-att7je6a: warden-att7je6a
04:39:29.065 teardown_network att7je6a (attached)
{"version":3,"ok":false,"error":{"code":"in_use","message":"the switch warden-att7je6a has 1 VM network adapter attached","fix":"remove or disconnect those VMs, then ask again"},"teardown":{"build_switch":"warden-att7je6a","result":"not_removed","attached":1}}
exit=1
04:39:35.564 switch still there: True
04:39:35.665 VM removed
04:39:35.665 teardown_network att7je6a (detached)
{"version":3,"ok":true,"teardown":{"build_switch":"warden-att7je6a","result":"removed"}}
exit=0
04:39:41.816 switch still there: False
== event 10
04:39:27.177 ensure_network for build att7je6a: ok; made: the switch warden-att7je6a; found: the NAT warden-dev-nat; removed: nothing; not removed: nothing; took 9.455s
04:39:35.561 teardown_network for build att7je6a: in_use: the switch warden-att7je6a has 1 VM network adapter attached; made: nothing; found: nothing; removed: nothing; not removed: the switch warden-att7je6a; took 6.485s
04:39:41.815 teardown_network for build att7je6a: ok; made: nothing; found: nothing; removed: the switch warden-att7je6a; not removed: nothing; took 6.141s
```

in_use with not_removed and attached 1, the switch left on the host, 2 starts; after the VM was removed,
removed in 2 starts. Not shown by the round: the rollback's removal scripts, the FAILED= and STEP= lines,
a limit ending during a call, the service's own-NAT path (warden-dev-nat exists).

## 5. Restore (Jeff, elevated), 04:44:58Z, and host after

The k3 round's service reinstalled: uninstall exit 0, install exit 0, sha256 cb7ced635c4ba771..., Running.
Host record compared line by line with step 1: equal but for the service file's write time (the
reinstall). No fs-attach-* or warden-* VM.

## Result

**pass**.
