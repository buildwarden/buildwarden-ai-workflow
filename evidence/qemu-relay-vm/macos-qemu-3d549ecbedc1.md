# qemu-relay-vm: validate/macos-qemu at driver-qemu 3d549ecbedc1, buildwarden 48a0133a7dfb

Session `macbook.attended-20261225T200009Z`, 2026-12-25 20:02 to 20:16Z, in the Claude desktop app over
Remote Control; nothing needed Jeff. Mac, Apple M5 Max (18 CPUs), macOS 27.2.1
(26B131), QEMU 11.2.0 from Homebrew with HVF. Worktrees detached and clean at
the pushed heads, which had not moved at the end: buildwarden-driver-qemu
`3d549ecbedc18ac65c7144eb59acad254151e370` (PR 4), buildwarden
`48a0133a7dfbe01e9ce25dd84f4d606b4a70fd7f` (PR 208, docs only). Kit pin
v0.7.0-dev.7.0.20261225175549-88824a2d856c. Unprivileged, no install; no other
`warden-driver-qemu` on PATH; builds one at a time; `caffeinate -i -s`.

## Result: **pass**

`make test`, `make build` (in `macos-any-3d549ecbedc1.md`) and `make assets`
exit 0, then every case of AGENTS.md, "Tests":

1. **Host.** doctor exit 0, ends `ok`; `driver list` has qemu `beside warden`;
   setup prints its one line.
2. **Builds.** Direct boot, exit 0, inspect valid (7 signatures), driver.json
   `beside-warden`. `FROM alpine:3.21` with COPY and HTTPS fetch, exit 0, 14 s;
   `inspect --verify-disks`: disk `[ok]`, 13 signatures valid. `image prepare
   ubuntu:24.04` and a build with `--image` on it, exit 0. `image list` exit 0.
   `image verify`: see the note below.
3. **Ends**, below: nothing left after any.
4. **The suite.** `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest
   linux"`, both tiers: exit 0, 17 s, 34 ok, `guest linux: pass`; skipped as not
   declared by the driver: ext, clean, shell, exited.
5. **Comparison** with the linked copy at the pin: doctor and setup identical.
   `image list` differs by two vz rows, as a vz binary is beside the pin's warden
   (it finds `~/.cache/warden/images`). The direct build differs by the output path
   and the linked copy's two `hashing ... (first use or changed)` lines.
6. **`make build-link`**, below: exit 0, no line fails.
7. **The relay's release.** No `relay` folder in the cache before. The first
   default build says `Downloading relay 0.1.0-dev.3 from ...`, the second does
   not; both inspect valid; relay.log has `relay 0.1.0-dev.3 started: mode vm`
   and `warden.claim_token=<claim token>`, no token. A local copy of the release
   with `relay_verify = "manifest"`, and with its right `sha256:`, build. A wrong
   `sha256:` and an empty initramfs, below.
8. **The relay VM's size**, from its QEMU's command line and its kernel's log:

| Setting | QEMU | The relay's kernel | Build |
|---|---|---|---|
| none | `-m 512 -smp 4` | 524288K, 4 CPUs | exit 0, 7 to 9 s |
| `relay_memory_mb = 1024`, `relay_cpus = 2` | `-m 1024 -smp 2` | 1048576K, 2 CPUs | exit 0, 7 s |
| `relay_cpus = 32` | `-m 512 -smp 32` | 32 CPUs brought up | exit 0, 13 s |
| `relay_memory_mb = 256` | none started | | refused, exit 1 |
| `relay_cpus = 33` | none started | | refused, exit 1 |
| `relay_cpus = 0` | | | doctor refuses, exit 1 |

HVF ran 32 vCPUs on this Mac's 18 CPUs. "None started" is from sampling the
process table every 0.2 s through the run.

The refusals:

```
[wrong]
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/rel has SHA-256 649496d83c194c23f451dfbf306880164e0612da1530353211c76c6907e96a75, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
[empty]
[warden] ERROR: the relay exited before it was claimed: the relay VM stopped (QEMU exit status 1): qemu-system-aarch64: could not load initrd '/var/folders/4m/c4_8507d2_34mhx8_l_29f8w0000gn/T/warden-qemu-6xgwck09-2839712770/relay-initramfs'; its console is in ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/out/empty/relay.log
[lowmem]
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/cfg/lowmem.toml [driver.qemu] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 0.1.0-dev.3 from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.3/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
[cpu33]
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/cfg/cpu33.toml [driver.qemu] relay_cpus: 33 is more than the 32 CPUs that the qemu driver gives a relay VM
  To fix: set it to 32 or less
[cpu0]
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/cfg/cpu0.toml [driver.qemu] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
```

The empty initramfs ended the build in under 1 s, QEMU itself refusing the file.

## Case 3, the ends

```
== int: warden 68432 driver 68441 work dir warden-qemu-7g1ci446-3795176002 qemu before 68447 68450 
   warden exit 130
   +3 s: driver | qemu | temp 
warden: build interrupted
== term: warden 68485 driver 68493 work dir warden-qemu-zkgxm3x5-3621830416 qemu before 68496 68499 
   warden exit 1
   +3 s: driver | qemu | temp 
warden: build terminated (SIGTERM)
== kill9warden: warden 68535 driver 68543 work dir warden-qemu-cuv03o1f-4094639416 qemu before 68544 68547 
   warden exit 137
   +3 s: driver | qemu | temp 
== kill9driver: warden 68578 driver 68586 work dir warden-qemu-y78scumk-128610769 qemu before 68587 68590 
   warden exit 1
   +3 s: driver | qemu | temp 
Removing the build's QEMU, process 68587 (/opt/homebrew/bin/qemu-system-aarch64)
Removing /var/folders/4m/c4_8507d2_34mhx8_l_29f8w0000gn/T/warden-qemu-y78scumk-128610769
warden: build FAILED
== stophold: warden 68630 driver 68638 work dir warden-qemu-egrmcwdj-2631973893 qemu before 68639 68642 
   driver group 68638, holder 68661 in group 68638
   warden exit 137
   +3 s: driver 68638 TN  | qemu 68639 68642 | temp warden-qemu-egrmcwdj-2631973893 
   clean 1 exit 0
Removing the build's driver, process 68638 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/qemu-relay-vm/dist/warden-driver-qemu)
Removing the build's QEMU, process 68642 (/opt/homebrew/bin/qemu-system-aarch64)
Removing the build's QEMU, process 68639 (/opt/homebrew/bin/qemu-system-aarch64)
Removing /var/folders/4m/c4_8507d2_34mhx8_l_29f8w0000gn/T/warden-qemu-egrmcwdj-2631973893
Removed 6 resource(s).
   clean 2 exit 0
Nothing to clean.
   after clean: driver | qemu | temp 
== keep: warden exit 0
[warden] --keep-vms: left /var/folders/4m/c4_8507d2_34mhx8_l_29f8w0000gn/T/warden-qemu-7g5r0l1y-4085289146
   after: driver | qemu | temp warden-qemu-7g5r0l1y-4085289146 
   clean exit 0: Nothing to clean.
   after clean: driver | qemu | temp warden-qemu-7g5r0l1y-4085289146 
   kept: relay-contents relay-initramfs relay-kernel 
```

`stophold` is the stopped driver with `warden` killed; a second process in the
driver's group keeps macOS from ending the stopped group by itself. The kept
directory was removed by hand afterwards.

## Case 6, build-link, and the lost heartbeat seen in the cloud

`make build-link`, exit 0, 423 s, 20:08:19 to 20:15:22Z, no other QEMU build
running. Lines by case, configuration and result:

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
   1 4 cached : not applicable: by construction (DRV-80)
   1 4 direct : not applicable: by construction (DRV-80)
   1 4 from-path : not applicable: by construction (DRV-80)
   1 4 image : not applicable: by construction (DRV-80)
   9 refuse - : pass

refuse WARDEN_QEMU_BUILD_VNC set : pass
refuse WARDEN_QEMU_BUILD_MONITOR set : pass
refuse --image with an nbd: backing at the host's listener : pass
refuse --image with a json: backing : pass
refuse --image with an external data file : pass
refuse --image over a running build's overlay : pass
refuse a host-path FROM with an external data file : pass
refuse --image with a host-path FROM : pass
refuse a host-path FROM that names no file : pass
```

(`4`: not applicable, by construction, DRV-80.)

**"build guest unresponsive (no heartbeat for 30s)" did not occur**, in any
configuration: no such line in any log of the round. In build-link, nine builds
on the Alpine 3.21 image ran to their end and succeeded, three in each of cached,
image and from-path; the three B builds on it were held and then ended by the
program, as it means to (exit 130). The `FROM alpine:3.21` build of case 2 passed
too. This is with HVF, so it says nothing of the slow emulation it was seen under.

Kept: `~/buildwarden-loop/.scratch/c-macos-qemu/qrv/bl` (build-link's evidence),
and the round's logs beside it.

## Notes, none a fail of the change

- The first `image verify` exited 1 for 7 `missing` records of files that earlier
  items' worktrees held (`build-link-qemu`, `c-qemu`) and that are deleted; every
  record that exists was `ok`. It drops such records, and the next runs, the
  linked copy's and then this driver's, exited 0. Seen before, in
  `build-link-qemu/macos-qemu-bc01499c86f1.md`.
- AGENTS.md case 5 says the pin's `make assets` makes the linked copy's relay VM.
  buildwarden at the pin has no such target (`No rule to make target 'assets'`):
  it is `make relay-vm`, then `ARCH=aarch64 tools/build-vm/build-initramfs.sh`.
- AGENTS.md case 7 and docs/driver.md name the cache `~/.cache/warden`; on macOS
  it is `~/Library/Caches/warden`.

## Network state

```
### net before 20:08:02Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 20:15:22Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
