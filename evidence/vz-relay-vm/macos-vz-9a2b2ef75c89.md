# vz-relay-vm: validate/macos-vz at driver-vz 9a2b2ef75c89, buildwarden 418f05e84389

Session `macbook.attended-20261226T034628Z`, 2026-12-26 03:48 to 04:08Z, in the Claude desktop app over Remote
Control, with nobody at the Mac. Mac, Apple M5 Max (18 CPUs), macOS 27.2.1 (26B131);
guest macOS 27.2.1, image `macos-0181f7e0b146845c`. Worktrees detached and clean:
buildwarden-driver-vz `9a2b2ef75c89e1580b4c32557a73c448a78c0e7f` (PR 4), buildwarden
`418f05e84389edd700a46ddac4a1d4b5351e0e1b` (PR 210, docs). Kit pin v0.7.0-dev.8
(`6835c2b8f224`); relay release v1.0.0-dev.1. No sudo, no install, no privacy setting
changed.

Every build but case 11's ran from Terminal, as Jeff asked: the session opened a script
with `open -g -a Terminal <script>.command`; no prompt had to be answered. finch's
Linux VM was up throughout, as in earlier rounds; no other macOS VM ran.

## Result: **fail**, in case 8's empty initramfs

A build whose relay release has an empty initramfs took 90 s to end, not seconds, and
its console shows about 1005 boots, not one:

```
== empty: exit 1 in 90s
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-relay-vm/dist/warden-driver-vz): the relay VM printed no start line within 90 s; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/r9a2b2ef/out/empty/relay.log
  The driver's last output:
grep -c 'Kernel panic' relay.log          # 1005
[    0.041605] No filesystem could mount root, tried:
[    0.041636] Kernel panic - not syncing: VFS: Unable to mount root fs on "" or unknown-block(0,0)
   (trace, then the next boot's first lines, about every 0.09 s)
```

**Cause.** The design ("panic=-1 turns a panic into a reset, and Virtualization.framework
has no reset: the VM stops") does not hold here: the VM resets and boots again, and
neither `guestDidStop` nor `didStopWithError` reaches the driver, which waits out its
90 s for a start line. So any panic of the relay's kernel before the relay starts gives
this, not only an empty initramfs. One run; every one of its boots did the same.

## The other cases

| Case | Result |
|---|---|
| 1 build, test, lint | as expected: build, test, the darwin-only tests by name, lint for the host, darwin, windows and linux (golangci-lint 2.15.0), all exit 0; entitlement on the driver only; warden `CGO_ENABLED=0`; vz found beside warden |
| 2 a build | as expected: exit 0, 11 signatures valid, all channels closed; driver.json `beside-warden`, its digest the binary's |
| 3 image prepare | **left out, not passed**: needs `sudo`; Jeff agreed on a card, for this change only (the item's note, 2026-12-25). Builds used the existing image, `prepared by warden dev` |
| 4 ends | as expected, below |
| 5 the suite | `make driver-conformance`, no flags: exit 0, 117 s, 34 ok, `guest darwin: pass`; skipped as not declared: ext, clean, shell, exited |
| 6 comparison | doctor, image list, image verify identical; the build's output differs in the output path; relay.log as allowed |
| 7 build link | `make build-link` exit 0, 115 s: 255 pass, 0 fail, 36 relay-side, 1 not applicable (case 4, DRV-80) |
| 8 the release | but for the empty initramfs, as expected: `Downloading relay 1.0.0-dev.1` once, in the first build only; `relay 1.0.0-dev.1 started: mode vm`, no token; a local copy with `manifest` builds; a wrong `sha256:` is refused with no VM started |
| 9 throughput | within the limit, but the internet link sets both figures, below |
| 10 `upstream_allow` | as expected: with the Mac's 10.0.0.27 listed, 200, and the ledger has the GET; without it, 502, the listener sees nothing, and relay.log says why |
| 11 launchd | the Local Network error, an accepted end: exit 1 in 11 s |
| 12 size | as expected, below |

Case 10's first try was my mistake: its listener was on port 18099, and the relay carries
80 and 443 only. It was rerun with port 80.

### Case 4

```
## 4
== kill9warden: warden 82905 driver 82914
   before: driver run 2; VMs 2; work dirs warden-vz-dwehztw5-1563255760 
   warden exit 137
   +4 s: driver run 1; VMs 0; work dirs 
== kill9driver: warden 83025 driver 83034
   before: driver run 2; VMs 2; work dirs warden-vz-rq1nvbfm-3694248994 
   warden exit 1
   +4 s: driver run 1; VMs 0; work dirs 
Removing /var/folders/4m/c4_8507d2_34mhx8_l_29f8w0000gn/T/warden-vz-rq1nvbfm-3694248994
warden: build FAILED
[warden] ERROR: driver defect: the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-relay-vm/dist/warden-driver-vz) ended with neither stopped nor failed
== stop: warden 83145 driver 83154
   before: driver run 2; VMs 2; work dirs warden-vz-z12trg6p-1115565264 
   driver group 83154, holder in 83154
   warden exit 137
   +4 s: driver run 2; VMs 2; work dirs warden-vz-z12trg6p-1115565264 
   driver stat TN  
   clean 1 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
   clean 1 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build dwehztw5 (vz)
Cleaning up after build z12trg6p (vz)
Removing the build's driver, process 83154 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-relay-vm/dist/warden-driver-vz)
Removing /var/folders/4m/c4_8507d2_34mhx8_l_29f8w0000gn/T/warden-vz-z12trg6p-1115565264
Kept the cache (85612 MB, ~/Library/Caches/warden); --cache removes it
Removed 4 resource(s).
   clean 2 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85612 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
   after clean: driver run 1; VMs 0; work dirs 
```

"driver run" counts one too many throughout: my own shell's command line matched the
pattern. After the round no `warden-driver-vz run` exists. A second process in the stopped
driver's group keeps macOS from ending that group by itself when warden is killed.

### Case 9

Eight fetches at once of go1.26.5.linux-amd64.tar.gz (66,879,095 bytes each, 535 MB
together, each hash checked), timed in the guest, the two drivers in turn, in seconds:

```
this driver     20.53 20.85 21.76 23.86 25.52    median 21.76
copy at the pin 21.72 22.31 22.32 23.70 25.37    median 22.32
the Mac itself, the same eight fetches, no build: 23.20 24.71 
```

The ratio is 0.97. The Mac alone is no faster, so this shows only that neither relay is the
bottleneck at about 200 Mbit/s, not which is faster.

### Case 11

```
[warden] ERROR: the relay VM has the address 192.168.64.99 on VZ's NAT, and this Mac refuses a connection to it: no route to host. The likely cause is macOS's Local Network privacy
  To fix: allow the app that started warden in System Settings > Privacy & Security > Local Network, or run warden from Terminal, which macOS exempts
```

The temporary launchd job is removed.

### Case 12

```
## 12
== klog: exit 1 in 1s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=-1 warden.claim_token=<claim token>
<6>[    0.015031] smp: Brought up 1 node, 4 CPUs
<6>[    0.015877] Memory: 466616K/524288K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 53736K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== klog2: exit 1 in 0s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=-1 warden.claim_token=<claim token>
<6>[    0.014294] smp: Brought up 1 node, 2 CPUs
<6>[    0.015160] Memory: 981412K/1048576K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 63440K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== size2: exit 0 in 10s; VMs seen 2
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
== mem256: exit 1 in 1s; VMs seen 0
== cpu999: exit 1 in 0s; VMs seen 0
== cpu0: exit 1 in 0s; VMs seen 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/r9a2b2ef/cfg/mem256.toml [driver.vz] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/r9a2b2ef/cfg/cpu999.toml [driver.vz] relay_cpus: 999 is more than the 64 CPUs that Virtualization.framework allows on this Mac
  To fix: set it to 64 or less
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/r9a2b2ef/cfg/cpu0.toml [driver.vz] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
```

## Network state

```
### net before 03:49:51Z
lo0 inet: 13
real	0m0.016s
HTTP/2 200 
utun: 6 bridge: 1
### net after 04:07:42Z
lo0 inet: 13
real	0m0.044s
HTTP/2 200 
utun: 6 bridge: 1
```

Kept on the Mac: `~/buildwarden-loop/.scratch/c-macos-vz/r9a2b2ef` (logs, relay.log of each build, build-link's
evidence in `bl`).
