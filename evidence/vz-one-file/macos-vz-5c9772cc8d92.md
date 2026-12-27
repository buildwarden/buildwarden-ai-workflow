# vz-one-file: validate/macos-vz at driver-vz 5c9772cc8d92

Two sessions in the Claude desktop app over Remote Control, at one head: `macbook.attended-20261227T020402Z`
(2026-12-27 02:06 to 02:08Z), which ran the note's cases 1 to 6, and `macbook.attended-20261227T171614Z` (17:16 to 17:33Z),
which ran case 7 and the whole of AGENTS.md's list. Between them Jeff ran the one `sudo` command, at
the Mac. Mac, Apple M5 Max, macOS 27.2.1; guest image `macos-0181f7e0b146845c`. Worktrees detached
and clean at buildwarden-driver-vz `5c9772cc8d92693d9d85c271d7fad043792c8d53` (PR 6), which had not moved at the end, and the kit pin,
buildwarden `529d25b22543`. The sessions used no sudo, installed nothing and changed no privacy
setting. Builds were started from Terminal, but case 11's; no prompt had to be answered.

## Result: pass

Every case of AGENTS.md, "macos-vz", was run at this head; none was left out.

| Case | Seen |
|---|---|
| 1 build | `make build`, `test-assets`, `test` (6 packages ok, none cached), `lint`: exit 0; the entitlement on the driver only; warden `CGO_ENABLED=0`; vz beside warden |
| 2 a build | exit 0, 11 signatures valid, all channels closed; driver.json `beside-warden`, its digest the binary's |
| 3 image prepare (the note's 7) | Jeff ran the command below; the image's disk was rewritten at 17:10:55Z and its last files at 17:11:18Z, and he reported it done. The session did not see its output. A build after it, without sudo, from the lone driver: exit 0, `prepared by warden dev`, 11 signatures valid, and it prints **6a514ea4c43a...**, the digest of the embedded `warden-io`. Before it the image's own was 9b7b0482... |
| 4 ends | nothing left after any; the second clean removes nothing |
| 5 the suite | `make driver-conformance`, no flags: exit 0, 118 s, 35 ok, `guest darwin: pass`; skipped as not declared: ext, clean, shell, exited |
| 6 comparison | doctor and image list identical; the build differs in its output path; relay.log as allowed; image verify identical once an old record was cleared, below |
| 7 build link | exit 0, 116 s: 255 pass, 0 fail, 24 relay-side, 1 not applicable (case 4, DRV-80) |
| 8 the relay's release | `Downloading` in the first build only; no token in relay.log; `manifest` builds; a wrong `sha256:` refused with no VM; empty initramfs, three times: 1 to 2 s, one panic line, nothing after its end; reset, three times: within 1 s, two `Run /init` lines, never a third |
| 9 throughput | medians 10.45 s (this driver) and 15.52 s (the copy at the pin) |
| 10 `upstream_allow` | with the Mac's LAN address listed, 200 and in the ledger; without, 502 and the listener sees nothing |
| 11 launchd | a build from a temporary launchd agent passes, exit 0 in 14 s; the agent is removed |
| 12 size | 524288K and 4 CPUs with nothing set; 1048576K and 2 when set, and that build passes; 256 MiB and 999 CPUs refused with no VM; 0 refused by doctor |
| 13 one file | the note's cases 2 to 6, below: the lone driver's doctor and build, the embedded file whole, image prepare refused only for want of root, plain `go build` drivers refused, and the embedded `warden-io` in a clone's guest |

Case 6: this driver's first `image verify` exited 1, `4 cached layer(s) changed or missing`, naming
four files of the clone that case 13 had made and removed. The copy's, run after it, exited 0. Run
again in the same order, both exit 0 with the same output: the first run drops the records of files
that are gone.

The command Jeff ran:

```
sudo env PATH="$HOME/.cache/vz-one-file/driver:/usr/bin:/bin:/usr/sbin:/sbin" $HOME/.cache/vz-one-file/warden/warden image prepare --driver vz
```

Case 3, the build after it:

```
Sun Dec 27 17:16:23 UTC 2026
uid 501
same active image
jeff Nov 11 10:17:26 2026 33579164 ~/.cache/warden/images/macos-0181f7e0b146845c/aux-storage
jeff Dec 27 09:10:55 2026 68719476736 ~/.cache/warden/images/macos-0181f7e0b146845c/disk.img
jeff Nov 11 10:14:19 2026 132 ~/.cache/warden/images/macos-0181f7e0b146845c/hardware-model
jeff Dec 27 09:11:18 2026 22 ~/.cache/warden/images/macos-0181f7e0b146845c/link-channel
jeff Nov 11 10:14:19 2026 60 ~/.cache/warden/images/macos-0181f7e0b146845c/machine-id
== refreshed: exit 0 in 13s; VMs seen 2
6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/refreshed)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:6390040c15ec  prepared by warden dev from 1 input(s)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "~/.cache/vz-one-file/driver/warden-driver-vz",
driver directory: warden-driver-vz
   end: driver run 0; VMs 0; work dirs 
Sun Dec 27 17:16:36 UTC 2026
```

Cases 1, 2, 4, 5 to 10 and 12:

```
make build: exit 0 in 2s
make test-assets: exit 0 in 0s
make test: exit 0 in 4s
make lint: exit 0 in 0s
test: ok 6, fail 0, cached 0
entitlement: driver 1, warden 0
	build	CGO_ENABLED=0
vz              ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz  beside warden
6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6  .scratch/buildwarden/buildwarden-driver-vz/vz-one-file/internal/vz/guestfiles/warden-io-darwin
3cc0651a7f5b1497f1ff45a98326d9331c4f4f2b95c695f6801b7accf92e6487  .scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz

Sun Dec 27 17:18:07 UTC 2026
## 8 and 2
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 12s; VMs seen 2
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
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz",
  "sha256": "3cc0651a7f5b1497f1ff45a98326d9331c4f4f2b95c695f6801b7accf92e6487",
  "found": "beside-warden",
  "shadowed": []
}
3cc0651a7f5b1497f1ff45a98326d9331c4f4f2b95c695f6801b7accf92e6487  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:6390040c15ec  prepared by warden dev from 1 input(s)
✅ ENVIRONMENT  (2264 bytes)
✅ GET /bootstrap (39 bytes)
✅ GET /build-script (200 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
== manifest: exit 0 in 10s; VMs seen 2
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
== wrong: exit 1 in 0s; VMs seen 0
== empty1: exit 1 in 1s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset1: exit 1 in 0s; VMs seen 1
   Run /init lines 2
== empty2: exit 1 in 2s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset2: exit 1 in 0s; VMs seen 1
   Run /init lines 2
== empty3: exit 1 in 1s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset3: exit 1 in 1s; VMs seen 1
   Run /init lines 2
## 12
== klog: exit 1 in 0s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=0 warden.claim_token=<claim token>
<6>[    0.015238] smp: Brought up 1 node, 4 CPUs
<6>[    0.016112] Memory: 466512K/524288K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 53840K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== klog2: exit 1 in 0s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=0 warden.claim_token=<claim token>
<6>[    0.014081] smp: Brought up 1 node, 2 CPUs
<6>[    0.014868] Memory: 981308K/1048576K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 63544K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== size2: exit 0 in 10s; VMs seen 2
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
== mem256: exit 1 in 1s; VMs seen 0
== cpu999: exit 1 in 0s; VMs seen 0
== cpu0: exit 1 in 0s; VMs seen 0
--- wrong
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-vz/vofull/rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-vz/vofull/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
--- empty1
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz): the relay VM stopped before its relay started (its kernel panicked): [    0.039936] md: Skipping autodetection of RAID arrays. (raid=autodetect will force) / [    0.039979] List of all partitions: / [    0.039995] No filesystem could mount root, tried: / [    0.039995] / [    0.040033] Kernel
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (its kernel panicked): [    0.039936] md: Skipping autodetection of RAID arrays. (raid=autodetect will force) / [    0.039979] List of all partitions: / [    0.039995] No filesystem could mount root, tried: / [    0.039995] / [    0.040033] Kernel panic - not syncing: VFS: Unable to mount root fs on "" or unknown-block(0,0); its console is in ~/bui

--- reset1
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz): the relay VM stopped before its relay started (it was reset and booted again): [    0.040506] Key type fscrypt-provisioning registered / [    0.040682] clk: Disabling unused clocks / [    0.040701] PM: genpd: Disabling unused power domains / [    0.040818] Freeing unused kernel memory: 2176K 
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it was reset and booted again): [    0.040506] Key type fscrypt-provisioning registered / [    0.040682] clk: Disabling unused clocks / [    0.040701] PM: genpd: Disabling unused power domains / [    0.040818] Freeing unused kernel memory: 2176K / [    0.040857] Run /init as init process; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/vo

--- klog
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz): the relay VM stopped before its relay started (it powered off): <7>[    0.042677]   with arguments: / <7>[    0.042678]     /init / <7>[    0.042678]   with environment: / <7>[    0.042678]     HOME=/ / <7>[    0.042678]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it powered off): <7>[    0.042677]   with arguments: / <7>[    0.042678]     /init / <7>[    0.042678]   with environment: / <7>[    0.042678]     HOME=/ / <7>[    0.042678]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/vofull/out/klog/relay.log

--- klog2
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz): the relay VM stopped before its relay started (it powered off): <7>[    0.044191]   with arguments: / <7>[    0.044192]     /init / <7>[    0.044192]   with environment: / <7>[    0.044192]     HOME=/ / <7>[    0.044193]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it powered off): <7>[    0.044191]   with arguments: / <7>[    0.044192]     /init / <7>[    0.044192]   with environment: / <7>[    0.044192]     HOME=/ / <7>[    0.044193]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/vofull/out/klog2/relay.log

--- mem256
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/vofull/cfg/mem256.toml [driver.vz] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
--- cpu999
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/vofull/cfg/cpu999.toml [driver.vz] relay_cpus: 999 is more than the 64 CPUs that Virtualization.framework allows on this Mac
  To fix: set it to 64 or less
--- cpu0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/vofull/cfg/cpu0.toml [driver.vz] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
## 6
item doctor 0
item list 0
item verify 1
== item-build: exit 0 in 11s; VMs seen 2
pin doctor 0
pin list 0
pin verify 0
== pin-build: exit 0 in 10s; VMs seen 1
--- diff doctor
--- diff list
--- diff verify
9,12d8
< vz      missing  ~/.cache/vz-one-file/clone/aux-storage
< vz      missing  ~/.cache/vz-one-file/clone/disk.img
< vz      missing  ~/.cache/vz-one-file/clone/hardware-model
< vz      missing  ~/.cache/vz-one-file/clone/machine-id
21,25d16
< [warden] ERROR: 4 cached layer(s) changed or missing
< 
<   If this is unexpected, please file a bug:
<   https://github.com/buildwarden/buildwarden/issues/new?title=Bug%3A+4+cached+layer%28s%29+changed+or+missing&body=%23%23+Environment%0A-+OS%3A+darwin%2Farm64%0A-+Version%3A+dev%0A%0A%23%23+Error%0A%60%60%60%0A4+cached+layer%28s%29+changed+or+missing%0A%60%60%60%0A%0A%23%23+Steps+to+reproduce%0A1.+%0A
< 
--- diff build
5c5
< warden: build SUCCEEDED (output: out/item-build)
---
> warden: build SUCCEEDED (output: out/pin-build)
--- item relay.log
2026-12-27T17:19:43.666Z INFO relay 1.0.0-dev.1 started: mode vm, claim address 192.168.64.168:8301, build interface eth0
2026-12-27T17:19:43.704Z INFO resolvers from the claim: 8.8.8.8, 8.8.4.4, 1.1.1.1
2026-12-27T17:19:43.705Z INFO relay address 100.127.255.253, build link 100.127.255.252/30
--- pin relay.log
2026/12/27 09:20:41 relay: awaiting claim on 127.0.0.1:53987
2026/12/27 09:20:41 relay: host mode, fd 3, link 100.127.255.252/30, relay 100.127.255.253, guest 100.127.255.254
2026/12/27 09:20:41 relay: upstream resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (claim)
2026/12/27 09:20:41 relay: loaded 1 upstream CA bundle(s)
2026/12/27 09:20:41 relay: environment recorded (2264 bytes)
2026/12/27 09:20:41 relay: listening on :53/udp :80/tcp :443/tcp :8300/tcp
## 4
== kill9warden: warden 37967 driver 37976
   before: driver run 1; VMs 2; work dirs warden-vz-j2pk64cu-3852229639 
   warden exit 137
   +4 s: driver run 0; VMs 0; work dirs 
== kill9driver: warden 38087 driver 38096
   before: driver run 1; VMs 2; work dirs warden-vz-2ecoqqva-1604167742 
   warden exit 1
   +4 s: driver run 0; VMs 0; work dirs 
Removing $TMPDIR/warden-vz-2ecoqqva-1604167742
warden: build FAILED
[warden] ERROR: driver defect: the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz) ended with neither stopped nor failed
== stop: warden 38206 driver 38215
   before: driver run 1; VMs 2; work dirs warden-vz-tv4ovuns-512204964 
   driver group 38215, holder in 38215
   warden exit 137
   +4 s: driver run 1; VMs 2; work dirs warden-vz-tv4ovuns-512204964 
   driver stat TN  
   clean 1 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build j2pk64cu (vz)
Cleaning up after build tv4ovuns (vz)
Removing the build's driver, process 38215 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz)
Removing $TMPDIR/warden-vz-tv4ovuns-512204964
Kept the cache (85714 MB, ~/Library/Caches/warden); --cache removes it
Removed 4 resource(s).
   clean 2 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85714 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
   after clean: driver run 0; VMs 0; work dirs 
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85714 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
   end: driver run 0; VMs 0; work dirs 
Sun Dec 27 17:21:36 UTC 2026

Sun Dec 27 17:21:36 UTC 2026
## 10
== lan-allow: exit 0 in 10s; VMs seen 2
lan status 200
curl exit 0
hello from the Mac's LAN address
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
✅ GET http://10.0.0.27/hello.txt (33 bytes)
   server saw 1 requests: ::ffff:192.168.64.172 - - [27/Dec/2026 09:21:47] "GET /hello.txt HTTP/1.1" 200 -
== lan-none: exit 0 in 10s; VMs seen 2
lan status 502
curl exit 0
upstream unreachable
   server saw 0 more requests
2026-12-27T17:21:57.234Z WARN 502 for http://10.0.0.27/hello.txt: 10.0.0.27 resolves to 10.0.0.27, which is refused: a private or local address that upstream_allow does not list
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
Sun Dec 27 17:23:55 UTC 2026
## 9
== tput-item-1: exit 0 in 21s; VMs seen 2
   item 1 tput 9.52 s
== tput-pin-1: exit 0 in 27s; VMs seen 1
   pin 1 tput 15.52 s
== tput-item-2: exit 0 in 22s; VMs seen 2
   item 2 tput 10.45 s
== tput-pin-2: exit 0 in 26s; VMs seen 1
   pin 2 tput 15.37 s
== tput-item-3: exit 0 in 24s; VMs seen 2
   item 3 tput 11.96 s
== tput-pin-3: exit 0 in 26s; VMs seen 1
   pin 3 tput 14.68 s
== tput-item-4: exit 0 in 23s; VMs seen 2
   item 4 tput 11.58 s
== tput-pin-4: exit 0 in 27s; VMs seen 1
   pin 4 tput 16.14 s
== tput-item-5: exit 0 in 22s; VMs seen 2
   item 5 tput 10.11 s
== tput-pin-5: exit 0 in 29s; VMs seen 1
   pin 5 tput 17.53 s
Sun Dec 27 17:28:02 UTC 2026
## 7
== build-link: exit 0 in 116s; VMs seen 4
3 build 2 sees nothing of build 1, kept (--keep-vms) : pass
# build 1 kept 1 work directory(ies); removed with ~/buildwarden-loop/.scratch/c-macos-vz/vofull/bl/kept
4 each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
build-link: evidence in ~/buildwarden-loop/.scratch/c-macos-vz/vofull/bl
   end: driver run 0; VMs 0; work dirs 
Sun Dec 27 17:29:58 UTC 2026
```

Case 11:

```
62584 /bin/zsh
== launchd: exit 0 in 14s; VMs seen 2
   end: driver run 0; VMs 0; work dirs 
```

```
### net before-suite 17:17:58Z
lo0 inet: 13
real	0m0.021s
HTTP/2 200 
utun: 6 bridge: 1
### net after-suite 17:29:58Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
```

## The first session's record

| Case of the note | Seen |
|---|---|
| 1 build | `make build`, `test-assets` (runs the embedded `warden-io`), `test` (6 packages ok, none cached) and `lint` (0 issues), each exit 0; the entitlement on the driver only; warden `CGO_ENABLED=0`; vz beside warden. The signed driver is 18,251,232 bytes |
| 2 the driver alone | no `go` on `PATH`: doctor `ok`; a build from the active image exit 0, 11 signatures valid; driver.json names that copy, its digest the binary's; the directory still holds one file. The image's own `warden-io` is 9b7b0482..., from an earlier prepare |
| 3 the embedded file | whole in the signed driver; SHA-256 6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6 |
| 4 `image prepare` without root | exit 1, `preparing a macOS base image needs root`, past the guest files |
| 5 a plain `go build` driver | doctor, a build and image prepare each refused with `built without its guest files` and the fix, unsigned and signed; no VM started |
| 6 the embedded `warden-io` in a guest | macOS allowed the attach and the copy with no prompt; the build from the clone exit 0, 11 signatures valid, and printed 6a514ea4..., the embedded file's digest. The clone is removed; the real image's files kept their sizes and times |

```
Sun Dec 27 02:06:09 UTC 2026
## 1
== m-build: exit 0 in 3s; VMs seen 0
== m-test-assets: exit 0 in 0s; VMs seen 0
== m-test: exit 0 in 4s; VMs seen 0
== m-lint: exit 0 in 2s; VMs seen 0
   test ok 6 fail 0 cached 0
go test -tags guestfiles ./internal/vz/guestfiles
ok  	github.com/buildwarden/buildwarden-driver-vz/internal/vz/guestfiles	0.332s
0 issues.
-rwxr-xr-x@ 1 jeff  staff  5953010 Dec 26 18:06 ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/internal/vz/guestfiles/warden-io-darwin

~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist:
total 72360
-rwxr-xr-x@ 1 jeff  staff  18796274 Dec 26 18:06 warden
-rwxr-xr-x@ 1 jeff  staff  18251232 Dec 26 18:06 warden-driver-vz
driver entitlement 1, warden 0
	build	CGO_ENABLED=0
NAME            RUNS                                                                                                       FOUND
vz              ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz  beside warden
## 2
go on PATH: none
== doctor: exit 0 in 1s; VMs seen 0
ok
== lone: exit 0 in 12s; VMs seen 2
9b7b0482af17b150eb9ed2380b3bc2c23e6e920ad1f741c0b93327e9c258c888  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/lone)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:8d9e062f1fd8  prepared by warden dev from 1 input(s)
    nvram    aux-storage  32.0 MB  sha256:24f2aa83611e  prepared by warden dev from 1 input(s)
    platform hardware-model  132 B  sha256:976e66740c64  prepared by warden dev from 1 input(s)
    platform machine-id  60 B  sha256:dc388cdbcd38  prepared by warden dev from 1 input(s)
✅ ENVIRONMENT  (2264 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/.cache/vz-one-file/driver/warden-driver-vz",
  "sha256": "3cc0651a7f5b1497f1ff45a98326d9331c4f4f2b95c695f6801b7accf92e6487",
  "found": "PATH",
  "shadowed": []
}
3cc0651a7f5b1497f1ff45a98326d9331c4f4f2b95c695f6801b7accf92e6487  ~/.cache/vz-one-file/driver/warden-driver-vz
6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/internal/vz/guestfiles/warden-io-darwin
## 3
embedded whole: exit 0
## 4
== prepare: exit 1 in 0s; VMs seen 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver vz: preparing a macOS base image needs root (it installs root-owned system files into the image)
[warden] ERROR: preparing a macOS base image needs root (it installs root-owned system files into the image)
  To fix: sudo warden image prepare --driver vz
driver directory: warden-driver-vz
## 5
plain go build 0
-- unsigned: entitlement 0
== p-unsigned-doctor: exit 1 in 0s; VMs seen 0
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
== p-signed-doctor: exit 1 in 1s; VMs seen 0
== p-signed-build: exit 1 in 0s; VMs seen 0
== p-signed-prepare: exit 1 in 0s; VMs seen 0
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
   end: driver run 0; VMs 0; work dirs 
Sun Dec 27 02:06:33 UTC 2026
Sun Dec 27 02:07:26 UTC 2026
== clone: exit 0 in 34s; VMs seen 2
6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/clone)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:a2d1938b92b2  local
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "~/.cache/vz-one-file/driver/warden-driver-vz",
   end: driver run 0; VMs 0; work dirs 
Sun Dec 27 02:08:00 UTC 2026
```
