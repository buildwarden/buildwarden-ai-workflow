# qemu-relay-vm: validate/macos-qemu at driver-qemu 60cf92f3ce01, buildwarden 955c5e2ced36

Session `macbook.attended-20261226T034628Z`, 2026-12-26 04:10 to 04:20Z, in the Claude desktop app over Remote
Control, with nobody at the Mac. Mac, Apple M5 Max (18 CPUs), macOS 27.2.1 (26B131),
QEMU 11.2.0 from Homebrew with HVF. Worktrees detached and clean at the pushed heads,
which had not moved at the end: buildwarden-driver-qemu
`60cf92f3ce01dcc1e68aca52f58cd286a225756f` (PR 4), buildwarden
`955c5e2ced36bfe69f7cb906cad19688aebd1f13` (PR 208). Kit pin
v0.7.0-dev.7.0.20261225175549-88824a2d856c; relay release v1.0.0-dev.1. Since the pass at
`3d549ecbedc1` the driver changed its default release and docs/driver.md. No sudo, no
install; no other `warden-driver-qemu` on PATH; builds one at a time.

## Result: **pass**

`make test` and `make build` (`macos-any-60cf92f3ce01.md`) and `make assets` exit 0, then
every case of AGENTS.md, "Tests", the whole round again:

1. **Host.** doctor ends `ok`; qemu `beside warden`; setup prints its one line.
2. **Builds.** Direct boot, `FROM alpine:3.21` with COPY and HTTPS fetch (15 s, disk `[ok]`, 13
   signatures valid), ubuntu:24.04 prepared and built on with `--image`; image list and
   image verify exit 0; driver.json `beside-warden`.
3. **Ends**, below: nothing left after any.
4. **The suite.** `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"`: exit 0,
   16 s, 34 ok, `guest linux: pass`; skipped as not declared: ext, clean, shell, exited.
5. **Comparison** with the linked copy at the pin (its assets from `make relay-vm` and
   `tools/build-vm/build-initramfs.sh`, as at `3d549ecbedc1`): doctor, setup and image verify
   identical; image list differs by two vz rows, a vz binary being beside the pin's
   warden; the direct build differs in the output path.
6. **`make build-link`**: exit 0, 430 s, 04:13:11Z on, no other QEMU build running; below.
7. **The relay's release**, with none in the cache before: `Downloading relay 1.0.0-dev.1` in the
   first build only; `relay 1.0.0-dev.1 started: mode vm` and `<claim token>` in relay.log, no
   token; a local copy builds with `manifest` and with its right `sha256:`; a wrong one is
   refused with no QEMU started; the empty initramfs ends in under 1 s.
8. **Size**: 512 MiB and 4 CPUs by default; 1024 MiB and 2 CPUs when set; `relay_cpus = 32`
   builds on this Mac's 18 CPUs; 256 MiB and 33 CPUs refused with no QEMU started; 0 refused by
   doctor. From QEMU's command line and the relay's kernel.

```
## 7
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 10s; qemu command lines seen: 2
== dl2: exit 0 in 7s; qemu command lines seen: 2
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
== dl1-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 932 B audited
  SIGNATURES: ✅ All 7 signatures valid
claim token placeholder: 1
token=<claim token
== dl2-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 932 B audited
  SIGNATURES: ✅ All 7 signatures valid
claim token placeholder: 1
token=<claim token
-m 4096 -m 512 -smp 4 
== local: exit 0 in 7s; qemu command lines seen: 2
== right: exit 0 in 7s; qemu command lines seen: 2
== wrong: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
== empty: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay exited before it was claimed: the relay VM stopped (QEMU exit status 1): qemu-system-aarch64: could not load initrd '$TMPDIR/warden-qemu-eiln16d9-2517604435/relay-initramfs'; its console is in ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/out/empty/relay.log
## 8
== size: exit 0 in 7s; qemu command lines seen: 2
-m 1024 -m 4096 -smp 2 -smp 4 
sized build ok
== lowmem: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/cfg/lowmem.toml [driver.qemu] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
== cpu33: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/cfg/cpu33.toml [driver.qemu] relay_cpus: 33 is more than the 32 CPUs that the qemu driver gives a relay VM
  To fix: set it to 32 or less
== cpu32: exit 0 in 14s; qemu command lines seen: 2
-m 4096 -m 512 -smp 32 -smp 4 
sized build ok
== cpu0: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/cfg/cpu0.toml [driver.qemu] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
dl1: relay 1.0.0-dev.1 started: mode vm; placeholders 1; raw tokens 0; Brought up 1 node, 4 CPUs /524288K available 
dl2: relay 1.0.0-dev.1 started: mode vm; placeholders 1; raw tokens 0; Brought up 1 node, 4 CPUs /524288K available 
local: relay 1.0.0-dev.1 started: mode vm; placeholders 1; raw tokens 0; Brought up 1 node, 4 CPUs /524288K available 
right: relay 1.0.0-dev.1 started: mode vm; placeholders 1; raw tokens 0; Brought up 1 node, 4 CPUs /524288K available 
size: relay 1.0.0-dev.1 started: mode vm; placeholders 1; raw tokens 0; Brought up 1 node, 2 CPUs /1048576K available 
cpu32: relay 1.0.0-dev.1 started: mode vm; placeholders 1; raw tokens 0; Brought up 1 node, 32 CPUs /524288K available 
```

## Case 3, the ends

```
== int: warden 22345 driver 22353 work dir warden-qemu-2slus14e-815558043 qemu before 22354 22357 
   warden exit 130
   +3 s: driver | qemu | temp 
warden: build interrupted
== term: warden 22388 driver 22396 work dir warden-qemu-zrtogak3-3542723916 qemu before 22397 22400 
   warden exit 1
   +3 s: driver | qemu | temp 
warden: build terminated (SIGTERM)
== kill9warden: warden 22436 driver 22444 work dir warden-qemu-9kjxdq7b-3686415309 qemu before 22446 22449 
   warden exit 137
   +3 s: driver | qemu | temp 
== kill9driver: warden 22480 driver 22488 work dir warden-qemu-85o4rglp-793068780 qemu before 22489 22492 
   warden exit 1
   +3 s: driver | qemu | temp 
Removing the build's QEMU, process 22489 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-85o4rglp-793068780
warden: build FAILED
[warden] ERROR: build failed: lost the connection to the relay
== stophold: warden 22529 driver 22537 work dir warden-qemu-aywnp5dn-3615519015 qemu before 22538 22541 
   driver group 22537, holder 22558 in group 22537
   warden exit 137
   +3 s: driver 22537 TN  | qemu 22538 22541 | temp warden-qemu-aywnp5dn-3615519015 
   clean 1 exit 0
Removing the build's driver, process 22537 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/qemu-relay-vm/dist/warden-driver-qemu)
Removing the build's QEMU, process 22541 (/opt/homebrew/bin/qemu-system-aarch64)
Removing the build's QEMU, process 22538 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-aywnp5dn-3615519015
Removed 6 resource(s).
   clean 2 exit 0
Nothing to clean.
   after clean: driver | qemu | temp 
== keep: warden exit 0
[warden] --keep-vms: left $TMPDIR/warden-qemu-m76btj9w-2002817085
   after: driver | qemu | temp warden-qemu-m76btj9w-2002817085 
   clean exit 0: Nothing to clean.
   after clean: driver | qemu | temp warden-qemu-m76btj9w-2002817085 
   kept: relay-contents relay-initramfs relay-kernel 
```

The kept directory was removed by hand afterwards.

## Case 6, build-link

```
   5 1 cached : pass
   5 1 direct : pass
   5 1 from-path : pass
   5 1 image : pass
 243 2 cached : pass
 243 2 direct : pass
 243 2 from-path : pass
 243 2 image : pass
  26 2 upstream-allow : pass
   3 3 cached : pass
   2 3 direct : pass
   3 3 from-path : pass
   3 3 image : pass
   1 4 cached : not applicable:
   1 4 direct : not applicable:
   1 4 from-path : not applicable:
   1 4 image : not applicable:
   9 refuse - : pass
```

(`4`: not applicable, by construction, DRV-80.) "build guest unresponsive (no heartbeat for
30s)" is in no log of the round. Evidence kept: `~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/bl`.

## Network state

```
### net before 04:10:50Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
### net after 04:20:21Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
