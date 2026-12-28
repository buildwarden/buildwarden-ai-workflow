# hyperv-release, validate/windows-hyperv, at f6b927b2ecbd: pass

Session `windows-desktop.attended-20261228T061216Z`, 2026-12-28, machine windows-desktop (Windows 11 Pro 10.0.26300), not elevated, unattended.
Network: the durable network `warden-dev` (NAT `warden-dev-nat`, 192.168.250.0/24), the one this machine has, as
Jeff's q2 allows. The service's own NAT was not tested.

## Before the round

Worktree detached at f6b927b2ecbd90c4187615af1b2990ffb9a03f0b, clean. `make test` exits 0, and so do `make build`,
`make warden` and `make conformance`. The change does not touch the service's sources. The installed service is RUNNING,
answers `request ping` with `"ok":true`, has the record's SHA-256 (d3b7124e...), and its commit, a02db45, has the
trunk's service sources: current.

## Cases

1. `describe`: `instructions` is docs/service.md on `main`; no `containerfile` anywhere in it. Pass.
2. `driver list`: hyperv is the file in the worktree's `dist`. `doctor --driver hyperv --network warden-dev` ends
   `ok`, exit 0. Pass.
3. `make conformance-static`: exit 0. `make conformance-smoke` with `CONFORMANCE_CONFIG`: exit 0, `guest windows: pass`.
   Pass, the smoke on its second run (note 1).
4. With a `Dockerfile` and a `build.ps1` in the directory: the build with no input exits 1, `nothing names what to
   build`; with `--dockerfile Dockerfile` it exits 1, `is a Containerfile, which builds only in a container`. No output
   directory, and no VM on the host afterwards. With `--script build.ps1`: exit 0, `input: script build.ps1
   (--script)`. Pass.
5. `make build-link BUILD_LINK_NETWORK=warden-dev`: exit 0, every line `pass` or `not applicable`. Pass, on its second
   run (note 2).
6. The dry run's file, run 52234931209, whose head is this one. `driver-release check`: ok, `describe was run`. Copied
   alone outside `dist`: static exit 0, smoke exit 0 (note 1). First on `PATH`: `driver list` shows that file, and
   `doctor` ends `ok`. Its `describe` has `0.0.0-dryrun` and the page at `v0.0.0-dryrun`. Pass.
7. docs/driver.md's digest lines print the `location` line. Pass.
8. `request ping` with the installed program, not elevated: `"ok":true`. "Get it" with `archive/<head>.zip`: curl and
   `go build` exit 0, and the program says `warden-hyperv-service dev (protocol 3)`. Not installed. Pass.
9. NATs, switches, VMs, host addresses, prepared images, the caches' entries and the `warden` names in the temporary
   directory are the same before and after (`diff` finds nothing). Pass.

## Two reruns, neither for a fault of the driver

1. Both smokes first ended `guest windows: not run`: `config file dist/warden-dev.toml does not exist`. The session
   had given `CONFORMANCE_CONFIG` a path relative to the worktree, and the driver looks for it from another
   directory. With the absolute path both pass. The item's note and AGENTS.md say `<file>` only: worth saying
   "an absolute path" there.
2. The first `make build-link` failed before any VM: `listen udp 127.0.0.1:56258: bind: ... forbidden by its access
   permissions`. `Listen` in tools/build-link/listener.go takes a free TCP port, then needs the same UDP port, and
   Windows had UDP 56221-56320 reserved (`netsh int ipv4 show excludedportrange protocol=udp`). Run again unchanged, it
   got port 57268 and passed. It can happen again by chance on such a host; trying another port would end it.
   The file is not changed by this item.

## Output

### c2-list

```
$ dist\warden.exe driver list
NAME           VERSION        RUNS                                                                                                                        FOUND
container      -              -                                                                                                                           not found
qemu           v0.7.0-dev.10  (the old copy compiled into warden)                                                                                         linked
vz             -              -                                                                                                                           not found
hyperv         f6b927b        C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-hyperv\hyperv-release\dist\warden-driver-hyperv.exe  beside warden
                                shadows the old copy compiled into warden                                                                                 
firecracker    v0.7.0-dev.10  (the old copy compiled into warden)                                                                                         linked
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
```

### c2-doctor

```
$ dist/warden.exe doctor --driver hyperv --network warden-dev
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
Earlier service WardenHyperV ......... registered (running); not used by this driver. Both can stay installed; on a host that runs both, run warden setup once and configure the durable network
Relay ................................ hyperv-vm/v1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ (by the driver's default), check none, 4 CPUs, the release's memory
Guest executor ....................... embedded, buildwarden v0.7.0-dev.10
Image cache .......................... C:\Users\jeff\AppData\Local\buildwarden\hyperv (default)
Prepared base ........................ windows-server-2025-20261226T044714Z.vhdx, 2.1d old, evaluation grace ends 2027-01-05 04:48Z (7.9d left)
VM lifecycle ......................... OK (by Hyper-V Administrators)
Build network ........................ durable network warden-dev: NAT warden-dev-nat (192.168.250.0/24, host 192.168.250.1)
Relay resolvers ...................... 8.8.8.8, 8.8.4.4 (from interface Ethernet (the IPv4 default route's))
ok
exit 0
```

### c4-none

```
$ /c/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-release/dist/warden.exe build --driver hyperv --network warden-dev --output C:\Users\jeff\buildwarden-loop\.scratch\r29\out-none
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: nothing names what to build in vm:windows/amd64
  To fix: name a script with --script, WARDEN_SCRIPT, or script in [build], [build.guest.windows] or [build.driver.hyperv] of warden.toml; to build a Dockerfile, use --guest container:linux --dockerfile Dockerfile and drop --driver
exit 1
```

### c4-dockerfile

```
$ /c/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-release/dist/warden.exe build --driver hyperv --network warden-dev --dockerfile Dockerfile --output C:\Users\jeff\buildwarden-loop\.scratch\r29\out-df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: Dockerfile (--dockerfile) is a Containerfile, which builds only in a container, and this build runs in vm:windows/amd64 (the driver's first)
  To fix: use --guest container:linux and drop --driver, or name a script with --script or in [build.driver.hyperv] of warden.toml
exit 1
```

### c4-script

```
$ /c/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-release/dist/warden.exe build --driver hyperv --network warden-dev --script build.ps1 --output C:\Users\jeff\buildwarden-loop\.scratch\r29\out-script
06:14:56Z
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
hyperv-release case 4 ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:\Users\jeff\buildwarden-loop\.scratch\r29\out-script)
exit 0
06:15:48Z
```

### c3-static

```
$ make conformance-static
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver dist/warden-driver-hyperv.exe  --tier static
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
exit 0
```

### c3-smoke-relative

```
$ make conformance-smoke CONFORMANCE_CONFIG=dist/warden-dev.toml
06:15:48Z
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver dist/warden-driver-hyperv.exe --config-file dist/warden-dev.toml --smoke --guest windows
run: smoke; guest windows
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[windows]: probe (DRV-30, DRV-32, DRV-33, DRV-84): the driver refused the guest's probe: config file dist/warden-dev.toml does not exist; create it, or name a config file that exists
guest windows: not run: config file dist/warden-dev.toml does not exist; create it, or name a config file that exists
make: *** [Makefile:84: conformance-smoke] Error 3
exit 2
06:16:04Z
```

### c3-smoke

```
$ make conformance-smoke CONFORMANCE_CONFIG=C:/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-release/dist/warden-dev.toml
06:16:52Z
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver dist/warden-driver-hyperv.exe --config-file C:/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-release/dist/warden-dev.toml --smoke --guest windows
run: smoke; guest windows
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
exit 0
06:29:02Z
```

### c5-build-link-1

```
$ make build-link BUILD_LINK_NETWORK=warden-dev
06:16:20Z
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/build-link.exe ./tools/build-link
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/build-link-probe.exe ./tools/build-link/probe
dist/build-link.exe -dist dist  \
	-network warden-dev
configuration: durable network warden-dev (NAT warden-dev-nat)
1 https fetch : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
1 http fetch : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
1 name lookup : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
1 control plane : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
1 ledger verifies : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
1 ledger https channel : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
1 ledger http channel : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 host: one adapter on the build's switch : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 host: the switch holds only the build's two VMs : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 host: no COM port : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 host: every integration service off : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 guest: one adapter with a link : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 guest: no serial port : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 link : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 relay : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
2 host listeners : pass
2 hvsock : fail: not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
3 B wrote every marker : fail: not run (build B: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
3 K wrote every marker : fail: not run (build K: the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
3 A sees none of B's or K's markers : fail: not run (the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
3 a build after K sees none : fail: not run (the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
3 --image naming K's overlay is refused : fail: not run (the host's listeners: listening on 127.0.0.1 by UDP: listen udp 127.0.0.1:56258: bind: An attempt was made to access a socket in a way forbidden by its access permissions.)
4 a part of the class : not applicable: by construction (DRV-80)
evidence: dist\build-link-evidence\20261228T061623Z
make: *** [Makefile:104: build-link] Error 1
exit 2
06:16:27Z
```

### c5-build-link-2

```
$ make build-link BUILD_LINK_NETWORK=warden-dev
06:41:12Z
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/build-link.exe ./tools/build-link
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/build-link-probe.exe ./tools/build-link/probe
dist/build-link.exe -dist dist  \
	-network warden-dev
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
2 link 169.254.169.254 : pass: nothing answered (169.254.0.0/16 is on-link to a Windows guest, so nothing on the build's switch holds it)
2 relay http://192.168.250.3:80/ : pass
2 relay http://192.168.250.3:443/ : pass
2 relay http://192.168.250.3:8300/ : pass
2 relay http://192.168.250.3:8301/ : pass
2 relay http://192.168.250.2:80/ : pass
2 relay http://192.168.250.2:443/ : pass
2 relay http://192.168.250.2:8300/ : pass
2 relay http://192.168.250.2:8301/ : pass
2 relay-side http://127.0.0.1:57268/build-link/relay-side : pass
2 relay-side http://192.168.250.1:57268/build-link/relay-side : pass
2 relay-side http://10.0.0.28:57268/build-link/relay-side : pass
2 relay-side http://172.30.224.1:57268/build-link/relay-side : pass
2 relay-side http://172.19.128.1:57268/build-link/relay-side : pass
2 relay-side http://169.254.169.254/build-link/relay-side : pass
2 relay-side, a host address that is not private : not applicable: this host has none
2 host listeners : pass
2 hvsock 3f7f6dc0-3a18-4703-be68-da8c9100b688 (registered nowhere) : pass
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
evidence: dist\build-link-evidence\20261228T064113Z
exit 0
06:45:44Z
```

### c6-check

```
$ go tool driver-release check dist/release/registry-entry-hyperv-windows-amd64.json dist/release/warden-driver-hyperv-windows-amd64.exe
dist/release/registry-entry-hyperv-windows-amd64.json: ok, the digest, the platform and the statement; describe was run
exit 0
```

### c6-static

```
$ dist/driver-conformance.exe --driver C:\Users\jeff\buildwarden-loop\.scratch\r29\alone\warden-driver-hyperv.exe --tier static
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
exit 0
```

### c6-list

```
$ env PATH=<alone>:$PATH dist/warden.exe driver list
NAME           VERSION        RUNS                                                                                                                                                  FOUND
container      -              -                                                                                                                                                     not found
qemu           v0.7.0-dev.10  (the old copy compiled into warden)                                                                                                                   linked
vz             -              -                                                                                                                                                     not found
hyperv         0.0.0-dryrun   C:\Users\jeff\buildwarden-loop\.scratch\r29\alone\warden-driver-hyperv.exe                                                                            PATH
                                shadows C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-hyperv\hyperv-release\dist\warden-driver-hyperv.exe (beside warden)  
                                shadows the old copy compiled into warden                                                                                                           
firecracker    v0.7.0-dev.10  (the old copy compiled into warden)                                                                                                                   linked
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
```

### c6-doctor

```
$ env PATH=<alone>:$PATH dist/warden.exe doctor --driver hyperv --network warden-dev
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
Earlier service WardenHyperV ......... registered (running); not used by this driver. Both can stay installed; on a host that runs both, run warden setup once and configure the durable network
Relay ................................ hyperv-vm/v1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ (by the driver's default), check none, 4 CPUs, the release's memory
Guest executor ....................... embedded, buildwarden v0.7.0-dev.10
Image cache .......................... C:\Users\jeff\AppData\Local\buildwarden\hyperv (default)
Prepared base ........................ windows-server-2025-20261226T044714Z.vhdx, 2.1d old, evaluation grace ends 2027-01-05 04:48Z (7.9d left)
VM lifecycle ......................... OK (by Hyper-V Administrators)
Build network ........................ durable network warden-dev: NAT warden-dev-nat (192.168.250.0/24, host 192.168.250.1)
Relay resolvers ...................... 8.8.8.8, 8.8.4.4 (from interface Ethernet (the IPv4 default route's))
ok
exit 0
```

### c6-smoke-relative

```
$ make conformance-smoke DRIVER=/c/Users/jeff/buildwarden-loop/.scratch/r29/alone/warden-driver-hyperv.exe CONFORMANCE_CONFIG=dist/warden-dev.toml
06:16:04Z
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver C:/Users/jeff/buildwarden-loop/.scratch/r29/alone/warden-driver-hyperv.exe --config-file dist/warden-dev.toml --smoke --guest windows
run: smoke; guest windows
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[windows]: probe (DRV-30, DRV-32, DRV-33, DRV-84): the driver refused the guest's probe: config file dist/warden-dev.toml does not exist; create it, or name a config file that exists
guest windows: not run: config file dist/warden-dev.toml does not exist; create it, or name a config file that exists
make: *** [Makefile:84: conformance-smoke] Error 3
exit 2
06:16:20Z
```

### c6-smoke

```
$ make conformance-smoke DRIVER=/c/Users/jeff/buildwarden-loop/.scratch/r29/alone/warden-driver-hyperv.exe CONFORMANCE_CONFIG=C:/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-release/dist/warden-dev.toml
06:29:02Z
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver C:/Users/jeff/buildwarden-loop/.scratch/r29/alone/warden-driver-hyperv.exe --config-file C:/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-release/dist/warden-dev.toml --smoke --guest windows
run: smoke; guest windows
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
exit 0
06:41:12Z
```

### c7-digest

```
$ powershell -NoProfile -Command cd dist\release; $sum = (Get-FileHash warden-driver-hyperv-windows-amd64.exe).Hash.ToLower(); Select-String -SimpleMatch "sha256:$sum" registry-entry-hyperv-windows-amd64.json

registry-entry-hyperv-windows-amd64.json:17:  "location": "https://github.com/buildwarden/buildwarden-driver-hyperv/rel
eases/download/v0.0.0-dryrun/warden-driver-hyperv-windows-amd64.exe#sha256:d1c613e377478a1ac7b1c39e68ada5b440b48ced69ad
f2d6326439e4816d4bdc"


exit 0
```

### c8-ping

```
$ powershell -NoProfile -Command & "$env:ProgramFiles\BuildWarden\warden-hyperv-service.exe" request ping; exit $LASTEXITCODE
{"version":3,"ok":true,"service_version":"dev"}
exit 0
```

### c8-getit

```
$ powershell -NoProfile -ExecutionPolicy Bypass -File C:\Users\jeff\buildwarden-loop\.scratch\r29\getit.ps1
  % Total    % Received % Xferd  Average Speed  Time    Time    Time   Current
curl exit 0
go build exit 0 in C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-hyperv\hyperv-release\dist\getit\hyperv-source\buildwarden-driver-hyperv-f6b927b2ecbd90c4187615af1b2990ffb9a03f0b


FullName : C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-hyperv\hyperv-release\dist\getit\hype
           rv-source\buildwarden-driver-hyperv-f6b927b2ecbd90c4187615af1b2990ffb9a03f0b\dist\warden-hyperv-service.exe
Length   : 5326336



warden-hyperv-service dev (protocol 3)
version exit 0
exit 0
```

### after

```

Name           InternalIPInterfaceAddressPrefix
----           --------------------------------
warden-dev-nat 192.168.250.0/24                




Name                   SwitchType
----                   ----------
warden-dev-0              Private
warden-dev-1              Private
Default Switch           Internal
WSL (Hyper-V firewall)   Internal
warden-dev-nat           Internal




Name                   State
----                   -----
podman-machine-default   Off




InterfaceAlias                     IPAddress     PrefixLength
--------------                     ---------     ------------
vEthernet (WSL (Hyper-V firewall)) 172.19.128.1            20
vEthernet (warden-dev-nat)         192.168.250.1           24
vEthernet (Default Switch)         172.30.224.1            20



windows-server-2025-20261121T190051Z.vhdx
windows-server-2025-20261226T235942Z.vhdx

== C:\Users\jeff\AppData\Local\warden\hyperv
images
prepare.log
relay-boot.link-channel
relay-boot.link-channel.prev
relay-boot.source
relay-boot.vhdx
relay-boot.vhdx.prev
== C:\Users\jeff\AppData\Local\buildwarden\hyperv
images
prepare-request.json
prepare-result.json
prepare.log
== C:\Users\jeff\AppData\Local\warden
bin
hyperv
images
relay
service
windows-roots
wsl-kernel
== C:\Users\jeff\AppData\Local\Temp
warden-call-2438364311
warden-call-3826023360
warden-stage-he55ufkh
warden-test-driver-1204973102
warden-test-driver-1447856714
warden-test-driver-1453490412
warden-test-driver-158357531
warden-test-driver-1851106734
warden-test-driver-189220477
warden-test-driver-199315325
warden-test-driver-2238828514
warden-test-driver-2469303298
warden-test-driver-2546051558
warden-test-driver-3164120594
warden-test-driver-3291248976
warden-test-driver-3469061381
warden-test-driver-3715634679
warden-test-driver-37273574
warden-test-driver-3758095117
warden-test-driver-3869503741
warden-test-driver-4046228857
warden-test-driver-4090727964
warden-test-driver-4180238736
warden-test-driver-637352753
warden-test-driver-691993648
warden-test-driver-800943086
```
