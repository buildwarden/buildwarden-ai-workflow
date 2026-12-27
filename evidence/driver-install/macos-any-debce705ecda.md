# driver-install: validate/macos-any at buildwarden debce705ecda

Session `macbook.attended-20261227T203409Z`, 2026-12-27 20:35 to 20:39Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktree detached and clean at the pushed
head, which had not moved at the end: `debce705ecdafbd7b14a85e2f0b7effb1abfeeb4` (PR 220). No sudo, no install outside the scratch folder.

## Result: pass

**The five commands of `docs/development/testing.md`, "macOS"**, each exit 0 on its first run,
`GOFLAGS=-count=1`; conformance and the live tests ran beside `make test`. The two targets of
`make conformance` were run apart, `collector-disk` and `warden-client`.

**The design's "Native" section**, all of what it asks of `macos-any`, with `WARDEN_DRIVER_DIR` and a
directory registry in a scratch folder:

- The stand-in driver of `conformance/driver/fake`, as 1.0.0 and 1.1.0, its `stubrelay` put in the
  drivers' folder by hand: install, `list`, a build, `outdated` (after `refresh`), `upgrade` and
  `uninstall`. During a build of it, `upgrade` and `uninstall` each exit 1 naming the build; the
  driver stays, and the build ends with exit 0.
- The qemu driver, built from buildwarden-driver-qemu's trunk (7ce53e8) with `VERSION=1.0.0-dev.1`:
  installed; `driver which --json` gives the installed file; a `--driver qemu` direct-boot build passes,
  7 signatures valid, and `driver.json` has the file's digest and `installed`. After `uninstall`,
  `driver which --json` gives the old copy in `warden`.
- Beyond the section: a wrong digest is refused, exit 1, and leaves no file.

`driver which --driver qemu` without `--json` prints only the selection line, with no path, before and
after the install. Nothing was written to `~/Library/Application Support/warden`; the copies of the
registry's files went to `~/Library/Caches/warden/registries`.

This file was committed after the mark, which the same session made: the item had no evidence folder.

```
build: exit 0 in 4s
help: exit 0 in 1s
conf: exit 0 in 8s
live: exit 0 in 18s
test: exit 0 in 58s
test.log: ok 40, fail 0, cached 0
warden-client: driver-registry v0.1.0, conformance v0.3.0, against tools/conformance/targets/warden-client.toml (client, exec)
driver-registry v0.1.0, conformance v0.3.0, against tools/conformance/targets/warden-client.toml: 25 passed, 0 failed, 0 not applicable (exit 0)

bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
--- PASS: TestLiveRead (0.03s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.096s
--- PASS: TestLiveClaimWithHostRoots (1.71s)
--- PASS: TestLiveRelayRefusesMalformed (14.56s)
--- PASS: TestLivePublishedRelease (0.56s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	16.946s

### net before 20:35:14Z
lo0 inet: 13
real	0m0.022s
HTTP/2 200 
utun: 6 bridge: 1
### net after 20:36:18Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```

## The native cases

```
Sun Dec 27 20:35:59 UTC 2026
warden version dev
f4ebe76d0f8faabb3773b880a2f54e08c0ce99eb702325ccccd9876166e1bb56  <scratch>/di.ki9Q/reg/files/fake-1.0.0
863a503beeb811e9211012cdeca92404082d73db4dcf58859adc9544e27c6230  <scratch>/di.ki9Q/reg/files/fake-1.1.0
1126b6e73ddec7c3dbbaf762ef1e9969db3afe46f46d824cd3e0ce871478662c  <scratch>/di.ki9Q/reg/files/qemu-1.0.0-dev.1
#### stand-in driver, two versions
$ warden driver install fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] registry: <scratch>/di.ki9Q/reg
[warden] copying fake 1.0.0 for darwin/arm64 from <scratch>/di.ki9Q/reg/files/fake-1.0.0
[warden] installed fake 1.0.0: <scratch>/di.ki9Q/drivers/warden-driver-fake
exit 0
$ warden driver list
NAME           VERSION  RUNS                                                                                  FOUND
container      -        -                                                                                     not found
qemu           dev      (the old copy compiled into warden)                                                   linked
vz             -        -                                                                                     not found
hyperv         dev      (the old copy compiled into warden)                                                   linked
firecracker    dev      (the old copy compiled into warden)                                                   linked
fake           1.0.0    <scratch>/di.ki9Q/drivers/warden-driver-fake  installed
warden driver install puts drivers in <scratch>/di.ki9Q/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
$ warden build --driver fake -o <scratch>/di.ki9Q/o1 <scratch>/di.ki9Q/quick
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: fake for container:linux/arm64 (driver: --driver; guest: the driver's first)
warden-driver-fake: greeting="hello" from the default
warden-driver-fake: image_refresh_after="" from the default
warden-driver-fake: relay_shapes="" from the default
warden-driver-fake: relay_source="" from the default
warden-driver-fake: relay_verify="" from the default
warden-driver-fake: relay_memory_mb="" from the default
warden-driver-fake: relay_cpus="" from the default
fake: hello, build j8q8fsfn
quick build ran
fake: tearing down (0)
warden: build SUCCEEDED (output: <scratch>/di.ki9Q/o1)
exit 0
  "name": "fake",
  "version": "1.0.0",
  "path": "<scratch>/di.ki9Q/drivers/warden-driver-fake",
  "sha256": "f4ebe76d0f8faabb3773b880a2f54e08c0ce99eb702325ccccd9876166e1bb56",
  "found": "installed",
$ warden driver outdated
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
every installed driver is the newest its registry has
as read on 2026-12-27 12:36: warden driver refresh reads the registries again
exit 0
$ warden driver refresh
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] read fake: <scratch>/di.ki9Q/reg
exit 0
$ warden driver outdated
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
NAME  INSTALLED  NEWEST  REGISTRY
fake  1.0.0      1.1.0   <scratch>/di.ki9Q/reg
as read on 2026-12-27 12:36: warden driver refresh reads the registries again
exit 0
#### upgrade and uninstall during a build
build running: yes
$ warden driver upgrade fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: build 4p8icnr6 is running with fake 1.0.0
  To fix: wait for the build, or stop it
exit 1
$ warden driver uninstall fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: build 4p8icnr6 is running with fake
  To fix: wait for the build, or stop it
exit 1
build still running: yes
stubrelay
warden-driver-fake
the build: exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: fake for container:linux/arm64 (driver: --driver; guest: the driver's first)
warden-driver-fake: greeting="hello" from the default
warden-driver-fake: image_refresh_after="" from the default
warden-driver-fake: relay_shapes="" from the default
warden-driver-fake: relay_source="" from the default
warden-driver-fake: relay_verify="" from the default
warden-driver-fake: relay_memory_mb="" from the default
warden-driver-fake: relay_cpus="" from the default
fake: hello, build 4p8icnr6
long build started
long build ended
fake: tearing down (0)
warden: build SUCCEEDED (output: <scratch>/di.ki9Q/o2)
  "name": "fake",
  "version": "1.0.0",
  "path": "<scratch>/di.ki9Q/drivers/warden-driver-fake",
  "sha256": "f4ebe76d0f8faabb3773b880a2f54e08c0ce99eb702325ccccd9876166e1bb56",
  "found": "installed",
#### after it
$ warden driver upgrade
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] registry: <scratch>/di.ki9Q/reg
[warden] copying fake 1.1.0 for darwin/arm64 from <scratch>/di.ki9Q/reg/files/fake-1.1.0
[warden] installed fake 1.1.0: <scratch>/di.ki9Q/drivers/warden-driver-fake
[warden] as read on 2026-12-27 12:36: warden driver refresh reads the registries again
exit 0
$ warden driver list
NAME           VERSION  RUNS                                                                                  FOUND
container      -        -                                                                                     not found
qemu           dev      (the old copy compiled into warden)                                                   linked
vz             -        -                                                                                     not found
hyperv         dev      (the old copy compiled into warden)                                                   linked
firecracker    dev      (the old copy compiled into warden)                                                   linked
fake           1.1.0    <scratch>/di.ki9Q/drivers/warden-driver-fake  installed
warden driver install puts drivers in <scratch>/di.ki9Q/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
$ warden build --driver fake -o <scratch>/di.ki9Q/o3 <scratch>/di.ki9Q/quick
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: fake for container:linux/arm64 (driver: --driver; guest: the driver's first)
warden-driver-fake: greeting="hello" from the default
warden-driver-fake: image_refresh_after="" from the default
warden-driver-fake: relay_shapes="" from the default
warden-driver-fake: relay_source="" from the default
warden-driver-fake: relay_verify="" from the default
warden-driver-fake: relay_memory_mb="" from the default
warden-driver-fake: relay_cpus="" from the default
fake: hello, build amvziaxg
quick build ran
fake: tearing down (0)
warden: build SUCCEEDED (output: <scratch>/di.ki9Q/o3)
exit 0
  "name": "fake",
  "version": "1.1.0",
  "path": "<scratch>/di.ki9Q/drivers/warden-driver-fake",
  "sha256": "863a503beeb811e9211012cdeca92404082d73db4dcf58859adc9544e27c6230",
  "found": "installed",
$ warden driver install fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] fake 1.1.0 is already installed: warden driver upgrade fake installs a newer one
exit 0
$ warden driver install fake@1.0.0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] registry: <scratch>/di.ki9Q/reg
[warden] copying fake 1.0.0 for darwin/arm64 from <scratch>/di.ki9Q/reg/files/fake-1.0.0
[warden] installed fake 1.0.0: <scratch>/di.ki9Q/drivers/warden-driver-fake
exit 0
$ warden driver uninstall fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] removed fake: <scratch>/di.ki9Q/drivers/warden-driver-fake
[warden] no driver fake is left
exit 0
.lock
stubrelay
$ warden driver list
NAME           VERSION  RUNS                                 FOUND
container      -        -                                    not found
qemu           dev      (the old copy compiled into warden)  linked
vz             -        -                                    not found
hyperv         dev      (the old copy compiled into warden)  linked
firecracker    dev      (the old copy compiled into warden)  linked
warden driver install puts drivers in <scratch>/di.ki9Q/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
$ warden driver which --driver fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver "fake" not found (searched PATH, then <scratch>/di.ki9Q/drivers, where warden installs drivers, then <scratch>/di.ki9Q/bin, where warden is installed)
  To fix: install it with `warden driver install fake`, put warden-driver-fake on PATH or beside warden, or name its file: --driver /path/to/warden-driver-fake. `warden driver list` shows the drivers warden can find
exit 1
#### a file that differs from its digest
$ warden driver install fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] registry: <scratch>/di.ki9Q/reg
[warden] copying fake 1.1.0 for darwin/arm64 from <scratch>/di.ki9Q/reg/files/fake-1.1.0
[warden] ERROR: fake 1.1.0 for darwin/arm64: <scratch>/di.ki9Q/reg/files/fake-1.1.0: its SHA-256 is 863a503beeb811e9211012cdeca92404082d73db4dcf58859adc9544e27c6230, and the registry lists 00000000eeb811e9211012cdeca92404082d73db4dcf58859adc9544e27c6230
  To fix: tell the registry's operator; nothing was installed
exit 1
.lock
stubrelay
#### qemu
$ warden driver which --driver qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: qemu for vm:linux/arm64 (driver: --driver; guest: the driver's first)
exit 0
$ warden driver install qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] registry: <scratch>/di.ki9Q/reg
[warden] copying qemu 1.0.0-dev.1 for darwin/arm64 from <scratch>/di.ki9Q/reg/files/qemu-1.0.0-dev.1
[warden] installed qemu 1.0.0-dev.1: <scratch>/di.ki9Q/drivers/warden-driver-qemu
[warden] builds now use it in place of the old copy of qemu compiled into warden
exit 0
$ warden driver which --driver qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: qemu for vm:linux/arm64 (driver: --driver; guest: the driver's first)
exit 0
$ warden build --driver qemu -o <scratch>/di.ki9Q/o4 --timeout 15m <scratch>/di.ki9Q/vm
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: qemu for vm:linux/arm64 (driver: --driver; guest: the driver's first)
[warden] preparing build environment...
[warden] starting relay...
[warden] starting build...
[warden] running...
direct-boot build ok
warden: build SUCCEEDED (output: <scratch>/di.ki9Q/o4)
exit 0
  "name": "qemu",
  "version": "1.0.0-dev.1",
  "path": "<scratch>/di.ki9Q/drivers/warden-driver-qemu",
  "sha256": "1126b6e73ddec7c3dbbaf762ef1e9969db3afe46f46d824cd3e0ce871478662c",
  "found": "installed",
      "path": "<scratch>/di.ki9Q/bin/warden",
      "found": "linked"
1126b6e73ddec7c3dbbaf762ef1e9969db3afe46f46d824cd3e0ce871478662c  <scratch>/di.ki9Q/reg/files/qemu-1.0.0-dev.1
1126b6e73ddec7c3dbbaf762ef1e9969db3afe46f46d824cd3e0ce871478662c  <scratch>/di.ki9Q/drivers/warden-driver-qemu
  SIGNATURES: ✅ All 7 signatures valid
exit 0
$ warden driver uninstall qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] removed qemu: <scratch>/di.ki9Q/drivers/warden-driver-qemu
[warden] builds now use the old copy of qemu compiled into warden
exit 0
$ warden driver which --driver qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: qemu for vm:linux/arm64 (driver: --driver; guest: the driver's first)
exit 0
.lock
stubrelay
folders in <scratch>/di.ki9Q
ls: ~/Library/Application Support/warden: No such file or directory
Sun Dec 27 20:36:15 UTC 2026
```

`driver which --json`, before the install, after it and after the uninstall:

```
$ warden driver which --driver qemu --json
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
{"guest":"vm:linux/arm64","guest_source":"the driver's first","driver":"qemu","driver_source":"--driver","candidates":[{"name":"qemu","path":"<scratch>/di.ki9Q/bin/warden","found":"linked","state":"selected","reason":""}]}
exit 0
$ warden driver install qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] registry: <scratch>/di.ki9Q/reg
[warden] copying qemu 1.0.0-dev.1 for darwin/arm64 from <scratch>/di.ki9Q/reg/files/qemu-1.0.0-dev.1
[warden] installed qemu 1.0.0-dev.1: <scratch>/di.ki9Q/drivers/warden-driver-qemu
[warden] builds now use it in place of the old copy of qemu compiled into warden
exit 0
$ warden driver which --driver qemu --json
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
{"guest":"vm:linux/arm64","guest_source":"the driver's first","driver":"qemu","driver_source":"--driver","candidates":[{"name":"qemu","path":"<scratch>/di.ki9Q/drivers/warden-driver-qemu","found":"installed","state":"selected","reason":""}]}
exit 0
$ warden driver which --driver qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: qemu for vm:linux/arm64 (driver: --driver; guest: the driver's first)
exit 0
$ warden driver which
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: none for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
  vz           not installed
  hyperv       the copy linked into warden runs on windows/amd64, not darwin/arm64
  firecracker  the copy linked into warden runs on linux/amd64, not darwin/arm64
  qemu         runs vm:linux/arm64, vm:windows/arm64, not vm:darwin/arm64
  container    not installed
[warden] ERROR: no driver fits vm:darwin/arm64 (this machine's own):
  vz: not installed
  hyperv: the copy linked into warden runs on windows/amd64, not darwin/arm64
  firecracker: the copy linked into warden runs on linux/amd64, not darwin/arm64
  qemu: runs vm:linux/arm64, vm:windows/arm64, not vm:darwin/arm64
  container: not installed
  To fix: install what one of them lacks, ask for another guest with --guest, or name a driver with --driver; a container build is --guest container:linux
exit 1
$ warden driver uninstall qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] removed qemu: <scratch>/di.ki9Q/drivers/warden-driver-qemu
[warden] builds now use the old copy of qemu compiled into warden
exit 0
$ warden driver which --driver qemu --json
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
{"guest":"vm:linux/arm64","guest_source":"the driver's first","driver":"qemu","driver_source":"--driver","candidates":[{"name":"qemu","path":"<scratch>/di.ki9Q/bin/warden","found":"linked","state":"selected","reason":""}]}
exit 0
```
