# vz-release-on-mac-runner: validate/macos-vz at driver-vz 879ea2c053e6

Session `macbook.attended-20261228T201553Z`, 2026-12-28 20:15 to 21:00Z, in the Claude desktop app over Remote Control, without Jeff but for case 3's
command. Mac, Apple M5 Max, macOS 27.2.1; guest image `macos-0181f7e0b146845c`. Worktrees detached and clean at
buildwarden-driver-vz `879ea2c053e6cdfadfee9749c6fc8fe049431dfa` (PR 8), which had not moved at the end, and the kit pin, buildwarden
`63ff63c1b2d8`. The session used no sudo, installed nothing and changed no privacy setting. Builds were started from Terminal,
but case 11's.

## Result: **pass**

The whole suite; no case was left out.

**The oldest macOS stated** (`xcrun vtool -show-build`):

| File | minos | SDK | Go |
|---|---|---|---|
| a local `make build` | 13.0 | 27.2 | 1.26.5 |
| dry run 52376497376's, built on GitHub's Mac | 13.0 | 26.5 | 1.26.3 |

| Case | Seen |
|---|---|
| 1 build | `make build`, `test-assets`, `test` (6 packages ok, none cached), `lint`: exit 0; no warning in the build; the entitlement on the driver only; warden `CGO_ENABLED=0`; vz beside warden. `tools/release`'s tests are for Linux now, so they do not run here |
| 2 a build | exit 0, 11 signatures valid; driver.json `beside-warden`, its digest the binary's |
| 3 image prepare | Jeff ran the command below; its saved output ends with `Base image ready` (its exit code was not seen). The active image is the same one, its disk rewritten at 20:56:37Z. The build after it, without sudo, from the lone driver: exit 0, `prepared by warden dev`, 11 signatures valid, and it prints e12a522f2c26, the digest of the embedded `warden-io`. The image had that same file already, from vz-release's round, so the digest alone would not show a new install |
| 4 ends | nothing left after any; the second clean removes nothing |
| 5 the suite | `make driver-conformance`, no flags: exit 0, 118 s, 35 ok, `guest darwin: pass`; skipped as not declared: ext, clean, shell, exited |
| 6 comparison | doctor and list are the same; build differs in paths and the relay only; verify: see below |
| 7 the build link | exit 0, 116 s, no line fails; "each part DRV-79 rests on, broken" is not applicable, by construction (DRV-80) |
| 8 the relay's release | `Downloading` in the first build only; no token in relay.log; `manifest` builds; a wrong `sha256:` refused with no VM; empty initramfs, three times: 1 to 2 s, one panic line, nothing after its end; reset, three times: within 1 s, two `Run /init` lines |
| 9 throughput | medians 11.20 s (this driver) and 14.42 s (the copy at the pin) |
| 10 `upstream_allow` | with the Mac's LAN address listed, 200 and in the ledger; without, 502 and the listener sees nothing |
| 11 launchd | the agent's build passes, exit 0 in 16 s; no prompt was answered. The agent is removed |
| 12 size | 524288K and 4 CPUs with nothing set; 1048576K and 2 when set, and that build passes; 256 MiB and 999 CPUs refused with no VM; 0 refused by doctor |
| 13 one file | the lone driver's doctor and build pass, the embedded file is whole, image prepare refused only for want of root, plain `go build` drivers refused, unsigned and signed. The clone's guest prints e12a522f2c26, but the image had that file already (case 3), so this build does not tell the two apart. The clone is removed |
| 14 a release's file | the check passes with `describe was run`, version `0.0.0-dryrun`; strict signature, entitlement, minos 13.0, 0 lines with `/Users/`; alone on PATH, doctor `ok` and a build pass, driver.json naming that copy and its digest |

**Case 6, `image verify`.** The item's first run exited 1: 4 recorded layers were missing, all of the clone that vz-release's
round made and removed. The pin's run right after it, and one more of each, exited 0, with the same output for both. Removing this
round's clone gives the same again: the first verify after it exits 1, and the second 0 (`after-verify`, last). So it is the round's
own leftover, and neither driver's.

**Case 14, the dry run.** Its first attempt built nothing: GitHub gave the job no Mac for 15 minutes and cancelled it ("The job was
not acquired by Runner of type hosted even after multiple attempts"). "Re-run failed jobs" at 20:33Z got one at once and passed. The
`warden-io` in that file is not this Mac's build of it, as this Mac's Go is 1.26.5; one built here with 1.26.3 is in it, whole.

Case 3's command, and its output:

```
sudo env PATH="$HOME/.cache/vz-mac-runner/driver:/usr/bin:/bin:/usr/sbin:/sbin" $HOME/.cache/vz-mac-runner/warden/warden image prepare --driver vz
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Refreshing boot agent on ~/.cache/warden/images/macos-0181f7e0b146845c
Hashing disk.img...
Hashing aux-storage...
Hashing hardware-model...
Hashing machine-id...
warning: the active macOS image is macOS 27.2.1 (26B131); macOS 27.3.1 (26C91) is available. To update (about 25 GB, 15 minutes): sudo warden image prepare --driver vz --update
Base image ready: ~/.cache/warden/images/macos-0181f7e0b146845c
```

Case 3, the build after it:

```
Mon Dec 28 20:58:07 UTC 2026
uid 501; go on PATH: none
== three: exit 0 in 11s; VMs seen 2
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/three)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:b99439fb7d8d  prepared by warden dev from 1 input(s)
    nvram    aux-storage  32.0 MB  sha256:24f2aa83611e  prepared by warden dev from 1 input(s)
✅ ENVIRONMENT  (2264 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/.cache/vz-mac-runner/driver/warden-driver-vz",
  "sha256": "814ad94c61f61943a3dbb62d7a047c4465fddd72bbe499486d3dcf3289792e3e",
  "found": "PATH",
  "shadowed": []
}
driver directory: warden-driver-vz
   end: driver run 0; VMs 0; work dirs
Mon Dec 28 20:58:18 UTC 2026
```

Case 1:

```
Mon Dec 28 20:16:51 UTC 2026
m-build: exit 0 in 2s
m-test-assets: exit 0 in 0s
m-test: exit 0 in 5s
m-lint: exit 0 in 0s
test: ok 6, fail 0, cached 0
warnings in the build: 0
entitlement: driver 1, warden 0
	build	CGO_ENABLED=0
vz             ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz  beside warden
~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz:
Load command 11
      cmd LC_BUILD_VERSION
  cmdsize 32
 platform MACOS
    minos 13.0
      sdk 27.2
   ntools 1
     tool LD
  version 27106.1
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/internal/vz/guestfiles/warden-io-darwin
814ad94c61f61943a3dbb62d7a047c4465fddd72bbe499486d3dcf3289792e3e  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz
```

Case 14, but its build:

```
Mon Dec 28 20:34:51 UTC 2026
download 0
total 35592
-rw-r--r--@ 1 jeff  staff       350 Dec 28 12:34 registry-entry-vz-darwin-arm64.json
-rw-r--r--@ 1 jeff  staff     61232 Dec 28 12:34 third-party-licenses.txt
-rwxr-xr-x@ 1 jeff  staff  18154432 Dec 28 12:34 warden-driver-vz-darwin-arm64
dist/release/registry-entry-vz-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
check exit 0
{
  "name": "vz",
  "version": "0.0.0-dryrun",
  "spec_version": [
    1
  ],
  "host": "darwin/arm64",
  "guests": [
    "vm:darwin/arm64"
  ],
  "location": "https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v0.0.0-dryrun/warden-driver-vz-darwin-arm64#sha256:cd2412ca2b63674f1c4507dfc638dc3558056c813aea0726ce53989f6b2936dd"
}

cd2412ca2b63674f1c4507dfc638dc3558056c813aea0726ce53989f6b2936dd  dist/release/warden-driver-vz-darwin-arm64
codesign --verify --strict exit 0
	[Key] com.apple.security.virtualization
	[Value]
		[Bool] true
Signature=adhoc
TeamIdentifier=not set
dist/release/warden-driver-vz-darwin-arm64:
Load command 11
      cmd LC_BUILD_VERSION
  cmdsize 32
 platform MACOS
    minos 13.0
      sdk 26.5
   ntools 1
     tool LD
  version 1267.0
lines with /Users/: 0
dist/release/warden-driver-vz-darwin-arm64: go1.26.3
	build	-tags=guestfiles
	build	-trimpath=true
	build	CGO_ENABLED=1
	build	vcs=git
	build	vcs.revision=879ea2c053e6cdfadfee9749c6fc8fe049431dfa
	build	vcs.time=2026-12-28T20:12:48Z
	build	vcs.modified=false
dist/release/warden-driver-vz-darwin-arm64: go1.26.3
this Mac's warden-io inside, whole: exit 1
git status lines: 0
warden-io built here with go1.26.3 is in the release's file, whole: exit 0
```

Case 14's build:

```
Mon Dec 28 20:34:57 UTC 2026
## 14: the release's file alone
== doctor14: exit 0 in 1s; VMs seen 0
ok
== rel: exit 0 in 10s; VMs seen 2
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/rel)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:f8c11667bb45  prepared by warden dev from 1 input(s)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
{
  "name": "vz",
  "version": "0.0.0-dryrun",
  "contract": 1,
  "path": "~/.cache/vz-mac-runner/release/warden-driver-vz",
  "sha256": "cd2412ca2b63674f1c4507dfc638dc3558056c813aea0726ce53989f6b2936dd",
  "found": "PATH",
  "shadowed": []
}
driver directory: warden-driver-vz
   end: driver run 0; VMs 0; work dirs
Mon Dec 28 20:35:08 UTC 2026
```

Cases 2, 4, 6, 8 and 12:

```
Mon Dec 28 20:17:40 UTC 2026
## 8 and 2
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 13s; VMs seen 2
== dl2: exit 0 in 10s; VMs seen 2
   dl1 Downloading lines: 1; 1 ok
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
   relay.log: relay 1.0.0-dev.1 started: mode vm; claim_token values: 0; placeholders 0
   dl2 Downloading lines: 0; 1 ok
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
   relay.log: relay 1.0.0-dev.1 started: mode vm; claim_token values: 0; placeholders 0
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz",
  "sha256": "814ad94c61f61943a3dbb62d7a047c4465fddd72bbe499486d3dcf3289792e3e",
  "found": "beside-warden",
  "shadowed": []
}
814ad94c61f61943a3dbb62d7a047c4465fddd72bbe499486d3dcf3289792e3e  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:f8c11667bb45  prepared by warden dev from 1 input(s)
✅ ENVIRONMENT  (2264 bytes)
✅ GET /bootstrap (39 bytes)
✅ GET /build-script (200 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
== manifest: exit 0 in 10s; VMs seen 2
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
== wrong: exit 1 in 0s; VMs seen 0
== empty1: exit 1 in 1s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset1: exit 1 in 1s; VMs seen 1
   Run /init lines 2
== empty2: exit 1 in 1s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset2: exit 1 in 0s; VMs seen 1
   Run /init lines 2
== empty3: exit 1 in 2s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset3: exit 1 in 0s; VMs seen 1
   Run /init lines 2
## 12
== klog: exit 1 in 0s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=0 warden.claim_token=<claim token>
<6>[    0.015755] smp: Brought up 1 node, 4 CPUs
<6>[    0.016664] Memory: 466512K/524288K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 53840K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== klog2: exit 1 in 1s; VMs seen 1
<5>[    0.000000] Kernel command line: console=hvc0 panic=0 warden.claim_token=<claim token>
<6>[    0.014413] smp: Brought up 1 node, 2 CPUs
<6>[    0.015251] Memory: 981308K/1048576K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 63544K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== size2: exit 0 in 10s; VMs seen 2
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
== mem256: exit 1 in 0s; VMs seen 0
== cpu999: exit 1 in 0s; VMs seen 0
== cpu0: exit 1 in 0s; VMs seen 0
--- wrong
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-vz/mr/rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-vz/mr/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
--- empty1
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz): the relay VM stopped before its relay started (its kernel panicked): [    0.045894] md: Skipping autodetection of RAID arrays. (raid=autodetect will force) / [    0.045932] List of all partitions: / [    0.045951] No filesystem could mount root, tried: / [    0.045951] / [    0.045980] Kernel panic - not syncing: VFS: Unable to mount root fs on "" or unknown-block(0,0); its console is in ~/buildwarden-loop/.scratch/c-macos-vz/mr/out/empty1/relay.log
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (its kernel panicked): [    0.045894] md: Skipping autodetection of RAID arrays. (raid=autodetect will force) / [    0.045932] List of all partitions: / [    0.045951] No filesystem could mount root, tried: / [    0.045951] / [    0.045980] Kernel panic - not syncing: VFS: Unable to mount root fs on "" or unknown-block(0,0); its console is in ~/buildwarden-loop/.scratch/c-macos-vz/mr/out/empty1/relay.log

--- reset1
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz): the relay VM stopped before its relay started (it was reset and booted again): [    0.042228] Key type fscrypt-provisioning registered / [    0.042436] clk: Disabling unused clocks / [    0.042458] PM: genpd: Disabling unused power domains / [    0.042569] Freeing unused kernel memory: 2176K / [    0.042614] Run /init as init process; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/mr/out/reset1/relay.log
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it was reset and booted again): [    0.042228] Key type fscrypt-provisioning registered / [    0.042436] clk: Disabling unused clocks / [    0.042458] PM: genpd: Disabling unused power domains / [    0.042569] Freeing unused kernel memory: 2176K / [    0.042614] Run /init as init process; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/mr/out/reset1/relay.log

--- klog
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz): the relay VM stopped before its relay started (it powered off): <7>[    0.046770]   with arguments: / <7>[    0.046771]     /init / <7>[    0.046771]   with environment: / <7>[    0.046772]     HOME=/ / <7>[    0.046772]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/mr/out/klog/relay.log
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it powered off): <7>[    0.046770]   with arguments: / <7>[    0.046771]     /init / <7>[    0.046771]   with environment: / <7>[    0.046772]     HOME=/ / <7>[    0.046772]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/mr/out/klog/relay.log

--- klog2
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz): the relay VM stopped before its relay started (it powered off): <7>[    0.043388]   with arguments: / <7>[    0.043389]     /init / <7>[    0.043389]   with environment: / <7>[    0.043390]     HOME=/ / <7>[    0.043390]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/mr/out/klog2/relay.log
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it powered off): <7>[    0.043388]   with arguments: / <7>[    0.043389]     /init / <7>[    0.043389]   with environment: / <7>[    0.043390]     HOME=/ / <7>[    0.043390]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/mr/out/klog2/relay.log

--- mem256
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/mr/cfg/mem256.toml [driver.vz] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
--- cpu999
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/mr/cfg/cpu999.toml [driver.vz] relay_cpus: 999 is more than the 64 CPUs that Virtualization.framework allows on this Mac
  To fix: set it to 64 or less
--- cpu0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/mr/cfg/cpu0.toml [driver.vz] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
## 6
item doctor 0
item list 0
item verify 1
== item-build: exit 0 in 10s; VMs seen 2
pin doctor 0
pin list 0
pin verify 0
== pin-build: exit 0 in 11s; VMs seen 1
--- diff doctor
--- diff list
--- diff verify
9,12d8
< vz      missing  ~/.cache/vz-release/clone/aux-storage
< vz      missing  ~/.cache/vz-release/clone/disk.img
< vz      missing  ~/.cache/vz-release/clone/hardware-model
< vz      missing  ~/.cache/vz-release/clone/machine-id
21,25d16
< [warden] ERROR: 4 cached layer(s) changed or missing
<
<   If this is unexpected, please file a bug:
<   https://github.com/buildwarden/buildwarden/issues/new?title=Bug%3A+4+cached+layer%28s%29+changed+or+missing&body=%23%23+Environment%0A-+OS%3A+darwin%2Farm64%0A-+Version%3A+dev%0A%0A%23%23+Error%0A%60%60%60%0A4+cached+layer%28s%29+changed+or+missing%0A%60%60%60%0A%0A%23%23+Steps+to+reproduce%0A1.+%0A
<
--- diff build
6c6
< warden: build SUCCEEDED (output: out/item-build)
---
> warden: build SUCCEEDED (output: out/pin-build)
--- item relay.log
2026-12-28T20:19:18.687Z INFO relay 1.0.0-dev.1 started: mode vm, claim address 192.168.64.254:8301, build interface eth0
2026-12-28T20:19:18.726Z INFO resolvers from the claim: 8.8.8.8, 8.8.4.4, 1.1.1.1
2026-12-28T20:19:18.727Z INFO relay address 100.127.255.253, build link 100.127.255.252/30
--- pin relay.log
2026/12/28 12:20:19 relay: awaiting claim on 127.0.0.1:52372
2026/12/28 12:20:19 relay: host mode, fd 3, link 100.127.255.252/30, relay 100.127.255.253, guest 100.127.255.254
2026/12/28 12:20:19 relay: upstream resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (claim)
2026/12/28 12:20:19 relay: loaded 1 upstream CA bundle(s)
2026/12/28 12:20:19 relay: environment recorded (2264 bytes)
2026/12/28 12:20:19 relay: listening on :53/udp :80/tcp :443/tcp :8300/tcp
## 4
== kill9warden: warden 54475 driver 54484
   before: driver run 1; VMs 2; work dirs warden-vz-fcg5jdjt-1552306070
   warden exit 137
   +4 s: driver run 0; VMs 0; work dirs
== kill9driver: warden 54595 driver 54604
   before: driver run 1; VMs 2; work dirs warden-vz-rrwuim1h-2918942523
   warden exit 1
   +4 s: driver run 0; VMs 0; work dirs
Removing $TMPDIR/warden-vz-rrwuim1h-2918942523
warden: build FAILED
[warden] ERROR: driver defect: the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz) ended with neither stopped nor failed
== stop: warden 55259 driver 55268
   before: driver run 1; VMs 2; work dirs warden-vz-cr00h17f-186243478
   driver group 55268, holder in 55268
   warden exit 137
   +4 s: driver run 1; VMs 2; work dirs warden-vz-cr00h17f-186243478
   driver stat TN
   clean 1 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build cr00h17f (vz)
Removing the build's driver, process 55268 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/dist/warden-driver-vz)
Removing $TMPDIR/warden-vz-cr00h17f-186243478
Cleaning up after build fcg5jdjt (vz)
Kept the cache (85761 MB, ~/Library/Caches/warden); --cache removes it
Removed 4 resource(s).
   clean 2 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85761 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
   after clean: driver run 0; VMs 0; work dirs
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85761 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
   end: driver run 0; VMs 0; work dirs
Mon Dec 28 20:21:13 UTC 2026
```

Cases 5, 7, 9 and 10:

```
Mon Dec 28 20:21:13 UTC 2026
## 10
== lan-allow: exit 0 in 10s; VMs seen 2
lan status 200
curl exit 0
hello from the Mac's LAN address
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
✅ GET http://<LAN address>/hello.txt (33 bytes)
   server saw 1 requests: ::ffff:192.168.64.5 - - [28/Dec/2026 12:21:24] "GET /hello.txt HTTP/1.1" 200 -
== lan-none: exit 0 in 10s; VMs seen 2
lan status 502
curl exit 0
upstream unreachable
   server saw 0 more requests
2026-12-28T20:21:35.222Z WARN 502 for http://<LAN address>/hello.txt: <LAN address> resolves to <LAN address>, which is refused: a private or local address that upstream_allow does not list
## 5
== conformance: exit 0 in 118s; VMs seen 4
run: qualification; guests darwin
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[darwin]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
skip lifecycle[darwin]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[darwin]: exited (DRV-48): capabilities.exited is false
guest darwin: pass
   ok 35
   after the suite: driver run 0; VMs 0; work dirs
Mon Dec 28 20:23:33 UTC 2026
## 9
== tput-item-1: exit 0 in 22s; VMs seen 2
   item 1 tput 10.16 s
== tput-pin-1: exit 0 in 26s; VMs seen 1
   pin 1 tput 14.42 s
== tput-item-2: exit 0 in 22s; VMs seen 2
   item 2 tput 10.82 s
== tput-pin-2: exit 0 in 25s; VMs seen 1
   pin 2 tput 13.75 s
== tput-item-3: exit 0 in 24s; VMs seen 2
   item 3 tput 11.55 s
== tput-pin-3: exit 0 in 25s; VMs seen 1
   pin 3 tput 13.93 s
== tput-item-4: exit 0 in 23s; VMs seen 2
   item 4 tput 11.55 s
== tput-pin-4: exit 0 in 26s; VMs seen 1
   pin 4 tput 15.19 s
== tput-item-5: exit 0 in 23s; VMs seen 2
   item 5 tput 11.20 s
== tput-pin-5: exit 0 in 26s; VMs seen 1
   pin 5 tput 14.47 s
Mon Dec 28 20:27:35 UTC 2026
## 7
== build-link: exit 0 in 116s; VMs seen 4
3 build 2 sees nothing of build 1, kept (--keep-vms) : pass
# build 1 kept 1 work directory(ies); removed with ~/buildwarden-loop/.scratch/c-macos-vz/mr/bl/kept
4 each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
build-link: evidence in ~/buildwarden-loop/.scratch/c-macos-vz/mr/bl
   end: driver run 0; VMs 0; work dirs
Mon Dec 28 20:29:31 UTC 2026
```

Case 13:

```
clone 0
attach 0
data volume on /dev/disk7s5, disk /dev/disk4
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  ~/.cache/vz-mac-runner/mnt/Data/usr/local/bin/warden-io
copy 0
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  ~/.cache/vz-mac-runner/mnt/Data/usr/local/bin/warden-io
"disk4" ejected.
still mounted: 0
Mon Dec 28 20:29:32 UTC 2026
## 13: the driver alone
go on PATH: none
== doctor13: exit 0 in 0s; VMs seen 0
ok
== lone: exit 0 in 11s; VMs seen 2
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/lone)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:f8c11667bb45  prepared by warden dev from 1 input(s)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/.cache/vz-mac-runner/driver/warden-driver-vz",
  "sha256": "814ad94c61f61943a3dbb62d7a047c4465fddd72bbe499486d3dcf3289792e3e",
  "found": "PATH",
  "shadowed": []
}
== prepare13: exit 1 in 0s; VMs seen 0
[warden] ERROR: preparing a macOS base image needs root (it installs root-owned system files into the image)
  To fix: sudo warden image prepare --driver vz
driver directory: warden-driver-vz
814ad94c61f61943a3dbb62d7a047c4465fddd72bbe499486d3dcf3289792e3e  ~/.cache/vz-mac-runner/driver/warden-driver-vz
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-release-on-mac-runner/internal/vz/guestfiles/warden-io-darwin
embedded whole: exit 0
## 13: a clone's guest with the embedded warden-io
== clone: exit 0 in 34s; VMs seen 2
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/clone)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:3706d4027fa8  local
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/.cache/vz-mac-runner/driver/warden-driver-vz",
  "sha256": "814ad94c61f61943a3dbb62d7a047c4465fddd72bbe499486d3dcf3289792e3e",
  "found": "PATH",
  "shadowed": []
}
## 13: plain go build
-- unsigned: entitlement 0
== p-unsigned-doctor: exit 1 in 1s; VMs seen 0
== p-unsigned-build: exit 1 in 0s; VMs seen 0
== p-unsigned-prepare: exit 1 in 0s; VMs seen 0
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
plain/warden-driver-vz: replacing existing signature
codesign 0
-- signed: entitlement 1
== p-signed-doctor: exit 1 in 0s; VMs seen 0
== p-signed-build: exit 1 in 0s; VMs seen 0
== p-signed-prepare: exit 1 in 0s; VMs seen 0
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
   end: driver run 0; VMs 0; work dirs
Mon Dec 28 20:30:18 UTC 2026
```

Case 11:

```
80882 /bin/zsh
== launchd: exit 0 in 16s; VMs seen 2
   end: driver run 0; VMs 0; work dirs
```

The network before and after:

```
### net before 20:16:42Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 8 bridge: 1
### net after 20:30:36Z
lo0 inet: 13
real	0m0.054s
HTTP/2 200 
utun: 8 bridge: 1
```

after-verify:

```
verify after the clone's removal, 1: exit 1
verify after the clone's removal, 2: exit 0
```
