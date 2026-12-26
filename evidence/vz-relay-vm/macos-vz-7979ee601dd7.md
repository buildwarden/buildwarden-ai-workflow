# vz-relay-vm: validate/macos-vz at driver-vz 7979ee601dd7, buildwarden 418f05e84389

Session `macbook.attended-20261226T042255Z`, 2026-12-26 04:22 to 04:37Z, in the Claude desktop app over Remote
Control, with nobody at the Mac. It is a new session because `wf` does not offer a step
again to one that gave it back, as mine did when the head moved after the fail at
`9a2b2ef75c89` (`macos-vz-9a2b2ef75c89.md`). Mac, Apple M5 Max (18 CPUs), macOS 27.2.1
(26B131); guest macOS 27.2.1, image `macos-0181f7e0b146845c`. Worktrees detached and
clean: buildwarden-driver-vz `7979ee601dd7233f979f7b8ea82893e34421a11c` (PR 4), buildwarden
`418f05e84389edd700a46ddac4a1d4b5351e0e1b` (PR 210, docs). Kit pin v0.7.0-dev.8 (`6835c2b8f224`); relay
release v1.0.0-dev.1. No sudo, no install, no privacy setting changed.

Every build but case 11's ran from Terminal, as Jeff asked, from a script the session opened
with `open -g -a Terminal`; no prompt had to be answered. finch's Linux VM was up throughout;
no other macOS VM ran. Every case was run again at this head but case 3.

## Result: **pass**, with case 3 left out

| Case | Seen |
|---|---|
| 1 build, test, lint | build, test (`macos-any-7979ee601dd7.md`), the darwin-only tests by name, lint for the host, darwin, windows and linux, all exit 0; entitlement on the driver only; warden `CGO_ENABLED=0`; vz beside warden |
| 2 a build | exit 0, 11 signatures valid, all channels closed; driver.json `beside-warden`, its digest the binary's |
| 3 image prepare | **left out, not passed**: needs `sudo`; Jeff agreed on a card, for this change only (the item's note, 2026-12-25). Builds used the existing image, `prepared by warden dev` |
| 4 ends | nothing left after any, below |
| 5 the suite | `make driver-conformance`, no flags: exit 0, 118 s, 34 ok, `guest darwin: pass`; skipped as not declared: ext, clean, shell, exited |
| 6 comparison | doctor, image list, image verify identical; the build's output differs in the output path; relay.log as allowed |
| 7 build link | `make build-link` exit 0, 115 s: 255 pass, 0 fail, 24 relay-side (all `http 502`, the lo0 test addresses), 1 not applicable (case 4, DRV-80) |
| 8 the release | as expected, below |
| 9 throughput | ratio 0.93, but the internet link sets both figures, below |
| 10 `upstream_allow` | with the Mac's 10.0.0.27 listed, 200, and the ledger has the GET; without it, 502, the listener sees nothing, and relay.log says why |
| 11 launchd | the Local Network error, an accepted end: exit 1 in 11 s |
| 12 size | as expected, below |

### Case 8

`Downloading relay 1.0.0-dev.1` in the first build only, with none in the cache before;
`relay 1.0.0-dev.1 started: mode vm`, no token; a local copy with `manifest` builds; a wrong
`sha256:` is refused with no VM started. **The two releases that failed or are new since
`9a2b2ef`, three times each**: the empty initramfs ends the build in 1 to 2 s with one panic
line and nothing after its `end Kernel panic`; `make relay-vm-reset`'s ends it within 1 s
with two `Run /init` lines, never a third:

```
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
[empty] [warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-relay-vm/dist/warden-driver-vz): the relay VM stopped before its relay started (its kernel panicked): [    0.041422] md: Skipping autodetection of RAID arrays. (raid=autodetect will force) / [    0.041532] List of all partitions: / [    0.041560] No filesystem could mount root, tried: / [    0.041560] / [    0.041631] Kernel
[reset] [warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-relay-vm/dist/warden-driver-vz): the relay VM stopped before its relay started (it was reset and booted again): [    0.040736] Key type fscrypt-provisioning registered / [    0.040919] clk: Disabling unused clocks / [    0.040947] PM: genpd: Disabling unused power domains / [    0.041051] Freeing unused kernel memory: 2176K 
```

### Case 4

```
## 4
== kill9warden: warden 36612 driver 36621
   before: driver run 1; VMs 2; work dirs warden-vz-g1t2f14x-3048746657 
   warden exit 137
   +4 s: driver run 0; VMs 0; work dirs 
== kill9driver: warden 36725 driver 36734
   before: driver run 1; VMs 2; work dirs warden-vz-jm2i2tdx-3909608336 
   warden exit 1
   +4 s: driver run 0; VMs 0; work dirs 
Removing $TMPDIR/warden-vz-jm2i2tdx-3909608336
warden: build FAILED
[warden] ERROR: driver defect: the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-relay-vm/dist/warden-driver-vz) ended with neither stopped nor failed
== stop: warden 36841 driver 36850
   before: driver run 1; VMs 2; work dirs warden-vz-8w1t0sh9-2154877936 
   driver group 36850, holder in 36850
   warden exit 137
   +4 s: driver run 1; VMs 2; work dirs warden-vz-8w1t0sh9-2154877936 
   driver stat TN  
   clean 1 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build 8w1t0sh9 (vz)
Removing the build's driver, process 36850 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-relay-vm/dist/warden-driver-vz)
Removing $TMPDIR/warden-vz-8w1t0sh9-2154877936
Cleaning up after build g1t2f14x (vz)
Kept the cache (85612 MB, ~/Library/Caches/warden); --cache removes it
Removed 4 resource(s).
   clean 2 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85612 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
   after clean: driver run 0; VMs 0; work dirs 
```

A second process in the stopped driver's group keeps macOS from ending that group by itself
when warden is killed.

### Case 9

Eight fetches at once of go1.26.5.linux-amd64.tar.gz (535 MB together, each hash checked),
timed in the guest, the two drivers in turn, in seconds:

```
this driver     21.95 22.20 22.68 23.11 23.54   median 22.68
copy at the pin 22.59 23.05 24.31 25.24 28.73   median 24.31
```

The Mac alone took 23.20 and 24.71 s for the same fetches half an hour before, so this shows
that neither relay is the bottleneck at about 200 Mbit/s, not which is faster.

### Case 11

```
[warden] ERROR: the relay VM has the address 192.168.64.139 on VZ's NAT, and this Mac refuses a connection to it: no route to host. The likely cause is macOS's Local Network privacy
  To fix: allow the app that started warden in System Settings > Privacy & Security > Local Network, or run warden from Terminal, which macOS exempts
```

The temporary launchd job is removed.

### Case 12

```
## 12
== klog: exit 1 in 0s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=0 warden.claim_token=<claim token>
<6>[    0.015066] smp: Brought up 1 node, 4 CPUs
<6>[    0.015885] Memory: 466512K/524288K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 53840K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== klog2: exit 1 in 0s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=0 warden.claim_token=<claim token>
<6>[    0.014014] smp: Brought up 1 node, 2 CPUs
<6>[    0.014796] Memory: 981308K/1048576K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 63544K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== size2: exit 0 in 11s; VMs seen 2
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
== mem256: exit 1 in 0s; VMs seen 0
== cpu999: exit 1 in 0s; VMs seen 0
== cpu0: exit 1 in 0s; VMs seen 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/r7979ee6/cfg/mem256.toml [driver.vz] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/r7979ee6/cfg/cpu999.toml [driver.vz] relay_cpus: 999 is more than the 64 CPUs that Virtualization.framework allows on this Mac
  To fix: set it to 64 or less
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/r7979ee6/cfg/cpu0.toml [driver.vz] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
```

## Network state

```
### net before 04:23:17Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 04:37:17Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
```

Kept on the Mac: `~/buildwarden-loop/.scratch/c-macos-vz/r7979ee6` (logs, relay.log of each build, build-link's
evidence in `bl`).
