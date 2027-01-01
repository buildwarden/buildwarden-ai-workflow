# round-hyperv, validate/windows-hyperv, at 88de73ba62aa

- buildwarden-driver-hyperv 88de73ba62aa73ed7ef45f2e1149fc1fa1854417 (PR 13)
- Windows 11 Pro 10.0.26300, x86_64; not elevated, member of Hyper-V Administrators; network `warden-dev`
- 2027-01-01, 14:53Z to 15:22Z; worker `host:windows-hyperv/windows-desktop.attended-20270101T145321Z`

**Result: PASS.** Every case of the item's note passed. The build link's cases were left out, as the note says. Nothing needed elevation, and no case needed a container image.

## Before the round

- The change does not touch the service: `git diff --quiet f12bd7e6 88de73ba -- cmd/warden-hyperv-service internal/service specs/hyperv-service` exits 0, and go.mod changes only the core pin, v0.7.0-dev.10 to v0.7.0-dev.11.
- `sc.exe query BuildWardenHyperVService`: RUNNING. `dist/warden-hyperv-service.exe request ping`: `{"version":3,"ok":true,"service_version":"dev"}`, exit 0.
- The record `.dev/hyperv-service-installed` is `a02db45cdbc2a90d5416a80ef653de83ff157a9b d3b7124ef4e90274dae12a8be507e5dc91cf2b80c1b12b4a5cbc62cb6df55943`; its SHA-256 is the installed file's. Its sources are those of origin/program/componentization (f12bd7e6), so the service is current.
- `make build`, `make warden`, `make conformance`: exit 0. `make test`: exit 0.
- `dist/warden.exe driver list` shows hyperv as the worktree's `dist\warden-driver-hyperv.exe`.

## Cases

| Case | Command | Result |
|---|---|---|
| Static suite | `make conformance-static` | exit 0 |
| Smoke suite | `make conformance-smoke CONFORMANCE_CONFIG=<file with network = "warden-dev">` | exit 0, `guest windows: pass` |
| Doctor | `dist/warden.exe doctor --driver hyperv --network warden-dev` | exit 0, ends `ok` |
| Release's file: check | `go tool driver-release check dist/release/registry-entry-hyperv-windows-amd64.json dist/release/warden-driver-hyperv-windows-amd64.exe` | exit 0, `ok, the digest, the platform and the statement; describe was run` |
| Release's file: static, alone in a directory | `make conformance-static DRIVER=<it>` | exit 0 |
| Release's file: smoke | `make conformance-smoke DRIVER=<it> CONFORMANCE_CONFIG=<file>` | exit 0, `guest windows: pass` |
| Release's file: first on PATH | `dist/warden.exe driver list`, `doctor --driver hyperv --network warden-dev` | that file, 0.0.0-dryrun, found on PATH; doctor exit 0, ends `ok` |
| "Get warden" as written | the ten lines of docs/driver.md's two blocks, extracted by script, run by Windows PowerShell 5.1 in a new directory | checksum line printed; last line `warden version 0.7.0-dev.11`; exit 0 |
| Besides the note: a whole build | the guide's `warden.exe` and the release's file, `build --driver hyperv --network warden-dev --script build.ps1 -o out .`, then `inspect out` | exit 0 in 48 s; all 11 signatures valid, all channels closed, the https fetch listed |

The release's file is the artifact `release` of run 53152676497, sha256 56f2fe900f33d6d38863fc8ab8c5232c151bbb84e115438ccaa912320e6c2693.

## The relay

The first build downloaded relay 1.0.0-dev.2 into the cache at 14:55Z; the later ones took it from there. The cached disk is sha256 727f7ff1aaa076f4b8cfb5170742c974ce77b197abf6b6d1718c4b4d607170c3 and the contents file 2cb7db51b96d50524caada52131b6331f23c4d82d387ba89dd68eda3597c628e, both the published v1.0.0-dev.2 assets' digests. The download message itself was not captured: the smoke suite does not print the driver's output. The whole build's relay.log names it:

```
2027-01-01T15:19:47.498Z INFO relay 1.0.0-dev.2 started: mode vm, claim address 192.168.250.2:8301, build interface eth0
```

## Notes

- Each smoke run took about 12 minutes.
- The prepared base's evaluation grace ends 2027-01-05 04:48Z (doctor).

## After

`warden clean`: `Nothing to clean.` The VMs, switches and NAT are those of before the round; the only warden process is the installed service. The folder `%USERPROFILE%\warden`, which the guide makes, was removed. The relay cache stays.

## Outputs

### make test

```
go test ./...
?   	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-driver-hyperv	[no test files]
ok  	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-hyperv-service	0.409s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/hyperv	17.403s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/hyperv/executor	1.041s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service	0.653s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/client	0.354s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/install	0.509s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/protocol	0.353s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/tools/build-link	0.433s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/tools/build-link/probe	3.679s
?   	github.com/buildwarden/buildwarden-driver-hyperv/tools/build-link/result	[no test files]
exit 0
```

### Static, dist

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver dist/warden-driver-hyperv.exe  --tier static
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
skip static: images by name (DRV-87): the driver lists no images
ok   static: relay shapes (DRV-71)
ok   static: relay VM keys together (DRV-72)
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
ok   static: config file and key refused (DRV-C6, DRV-C7, DRV-68)
ok   static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C16, DRV-C7)
ok   static: a listed key in another letter case (DRV-C12, DRV-C7)
ok   static: reap with its config file gone (DRV-C10)
ok   static: probes (DRV-30, DRV-31)
ok   static: guests (DRV-84, DRV-30, DRV-31)
skip static: probes of a build's image (DRV-89, DRV-30, DRV-31): the driver lists no images
skip static: an image to come (DRV-91): the driver lists no images
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
exit 0
```

### Smoke, dist

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver dist/warden-driver-hyperv.exe --config-file C:/Users/jeff/buildwarden-loop/.scratch/r39/warden-dev.toml --smoke --guest windows
run: smoke; guest windows
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
skip static: images by name (DRV-87): the driver lists no images
ok   static: relay shapes (DRV-71)
ok   static: relay VM keys together (DRV-72)
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
ok   static: config file and key refused (DRV-C6, DRV-C7, DRV-68)
ok   static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C16, DRV-C7)
ok   static: a listed key in another letter case (DRV-C12, DRV-C7)
ok   static: reap with its config file gone (DRV-C10)
ok   static: probes (DRV-30, DRV-31)
ok   static: guests (DRV-84, DRV-30, DRV-31)
skip static: probes of a build's image (DRV-89, DRV-30, DRV-31): the driver lists no images
skip static: an image to come (DRV-91): the driver lists no images
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
ok   lifecycle[windows]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[windows]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[windows]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[windows]: stop (DRV-24, DRV-49)
ok   lifecycle[windows]: kill (DRV-24, DRV-61, DRV-C10)
guest windows: pass
```

### Doctor, dist

```
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
Hyper-V hypervisor present ........... yes
Hyper-V feature enabled .............. yes
Token read ........................... current process (non-elevated)
Hyper-V Administrators ............... yes (covers: New-VM, Start-VM, Remove-VM, adapters, VHDX)
Full Administrator ................... no  (needed for: warden setup only)
Network service ...................... BuildWardenHyperVService answering, protocol 3, version dev
Relay ................................ hyperv-vm/v1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/ (by the driver's default), check none, 4 CPUs, the release's memory
Guest executor ....................... embedded, buildwarden v0.7.0-dev.11
Image cache .......................... C:\Users\jeff\AppData\Local\buildwarden\hyperv (default)
Prepared base ........................ windows-server-2025-20261226T044714Z.vhdx, 6.4d old, evaluation grace ends 2027-01-05 04:48Z (3.6d left)
VM lifecycle ......................... OK (by Hyper-V Administrators)
Build network ........................ durable network warden-dev: NAT warden-dev-nat (192.168.250.0/24, host 192.168.250.1)
Relay resolvers ...................... 8.8.8.8, 8.8.4.4 (from interface Ethernet (the IPv4 default route's))
ok
```

### Static, the release's file

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver C:/Users/jeff/buildwarden-loop/.scratch/r39/file-alone/warden-driver-hyperv.exe  --tier static
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
skip static: images by name (DRV-87): the driver lists no images
ok   static: relay shapes (DRV-71)
ok   static: relay VM keys together (DRV-72)
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
ok   static: config file and key refused (DRV-C6, DRV-C7, DRV-68)
ok   static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C16, DRV-C7)
ok   static: a listed key in another letter case (DRV-C12, DRV-C7)
ok   static: reap with its config file gone (DRV-C10)
ok   static: probes (DRV-30, DRV-31)
ok   static: guests (DRV-84, DRV-30, DRV-31)
skip static: probes of a build's image (DRV-89, DRV-30, DRV-31): the driver lists no images
skip static: an image to come (DRV-91): the driver lists no images
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
```

### Smoke, the release's file

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver C:/Users/jeff/buildwarden-loop/.scratch/r39/file-alone/warden-driver-hyperv.exe --config-file C:/Users/jeff/buildwarden-loop/.scratch/r39/warden-dev.toml --smoke --guest windows
run: smoke; guest windows
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
skip static: images by name (DRV-87): the driver lists no images
ok   static: relay shapes (DRV-71)
ok   static: relay VM keys together (DRV-72)
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
ok   static: config file and key refused (DRV-C6, DRV-C7, DRV-68)
ok   static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C16, DRV-C7)
ok   static: a listed key in another letter case (DRV-C12, DRV-C7)
ok   static: reap with its config file gone (DRV-C10)
ok   static: probes (DRV-30, DRV-31)
ok   static: guests (DRV-84, DRV-30, DRV-31)
skip static: probes of a build's image (DRV-89, DRV-30, DRV-31): the driver lists no images
skip static: an image to come (DRV-91): the driver lists no images
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
ok   lifecycle[windows]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[windows]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[windows]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[windows]: stop (DRV-24, DRV-49)
ok   lifecycle[windows]: kill (DRV-24, DRV-61, DRV-C10)
guest windows: pass
```

### Doctor, the release's file

```
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
Hyper-V hypervisor present ........... yes
Hyper-V feature enabled .............. yes
Token read ........................... current process (non-elevated)
Hyper-V Administrators ............... yes (covers: New-VM, Start-VM, Remove-VM, adapters, VHDX)
Full Administrator ................... no  (needed for: warden setup only)
Network service ...................... BuildWardenHyperVService answering, protocol 3, version dev
Relay ................................ hyperv-vm/v1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/ (by the driver's default), check none, 4 CPUs, the release's memory
Guest executor ....................... embedded, buildwarden v0.7.0-dev.11
Image cache .......................... C:\Users\jeff\AppData\Local\buildwarden\hyperv (default)
Prepared base ........................ windows-server-2025-20261226T044714Z.vhdx, 6.4d old, evaluation grace ends 2027-01-05 04:48Z (3.6d left)
VM lifecycle ......................... OK (by Hyper-V Administrators)
Build network ........................ durable network warden-dev: NAT warden-dev-nat (192.168.250.0/24, host 192.168.250.1)
Relay resolvers ...................... 8.8.8.8, 8.8.4.4 (from interface Ethernet (the IPv4 default route's))
ok
```

### The guide's commands, as run

```
﻿$version = '0.7.0-dev.11'
$base = "https://github.com/buildwarden/buildwarden/releases/download/v$version"
$zip = "buildwarden_${version}_windows_amd64.zip"
curl.exe -fLO "$base/$zip"
curl.exe -fLO "$base/checksums.txt"
$sum = (Get-FileHash $zip).Hash.ToLower()
Select-String -SimpleMatch "$sum  $zip" checksums.txt
Expand-Archive $zip "$HOME\warden"
$env:Path = "$HOME\warden;$env:Path"
warden --version                 # warden version 0.7.0-dev.11
```

### The whole build

```
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
ran on WIN-BKPQCTHG4JB
relay CA: CN=BuildWarden Ephemeral CA, O=BuildWarden F96024CDAE275AB43F9CE23977FE786BA0126EBC
in LocalMachine\Root: True
dns of Ethernet: 100.127.255.253
dns of Loopback Pseudo-Interface 1: 100.127.255.253
hosts, escaped: # Copyright (c) 1993-2009 Microsoft Corp.\r\n
#\r\n
# This is a sample HOSTS file used by Microsoft TCP/IP for Windows.\r\n
#\r\n
# This file contains the mappings of IP addresses to host names. Each\r\n
# entry should be kept on an individual line. The IP address should\r\n
# be placed in the first column followed by the corresponding host name.\r\n
# The IP address and the host name should be separated by at least one\r\n
# space.\r\n
#\r\n
# Additionally, comments (such as these) may be inserted on individual\r\n
# lines or following the machine name denoted by a '#' symbol.\r\n
#\r\n
# For example:\r\n
#\r\n
#      102.54.94.97     rhino.acme.com          # source server\r\n
#       38.25.63.10     x.acme.com              # x client host\r\n
\r\n
# localhost name resolution is handled within DNS itself.\r\n
#\t127.0.0.1       localhost\r\n
#\t::1             localhost\r\n
100.127.255.253\tartifacts # warden-io\n
100.127.255.253\tcwd # warden-io\n

hosts sha256 without the agent's lines: 2D6BDFB341BE3A6234B24742377F93AA7C7CFB0D9FD64EFA9282C87852E57085
https through the system's trust: 200
warden: build SUCCEEDED (output: out)
```
