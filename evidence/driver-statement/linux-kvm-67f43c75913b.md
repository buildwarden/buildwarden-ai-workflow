# driver-statement: validate/linux-kvm

Machine `linux-amd64-tester1` (host `buildwarden-linux-kvm-tester1`): Ubuntu 24.04 on x86-64,
Linux 6.8.0-155-generic, KVM, QEMU 8.2.2, 2 vCPUs, 8 GB. Session
`linux-amd64-tester1.attended-20261226T210957Z`, 2026-12-26 21:10 to 21:40 UTC.

## Heads

Every case below ran at the heads the build and review marks name:

- buildwarden/buildwarden `feat/driver-statement` 67f43c75913b88577f657231869b2ff367099da0
- buildwarden/buildwarden-driver-container `feat/driver-statement` 56d2c17009151de95cf167afb312796946666e27
- buildwarden/buildwarden-driver-qemu `feat/driver-statement` 2fd9e18015ca3d862b07874db71f9623ae59def0
  (go.mod pins the kit at buildwarden's 67f43c7)

The worktrees were clean, detached at `origin/feat/driver-statement`. Everything was built
from the driver-qemu worktree (`dist/warden`, `dist/warden-driver-qemu`). No other
`warden-driver-qemu` or `warden` is on `PATH`. Nothing ran as root.

## Scope

The design's "Tests" for `linux-kvm` are `describe`'s output, `make driver-conformance`
and one Linux build with qemu. On top of those I ran the qemu driver's own linux-kvm list
in its AGENTS.md: cases 1 to 4 and 6 to 8.

- **Not run:** case 5. It is `macos-qemu`'s. Windows guests are not natively validated
  (`qemu-windows-guests`).
- The container driver has no linux-kvm cases. Its profile's native hosts are macos-finch
  and macos-any, and container-any covers its build. Here it was only built, as the kit
  that `dist/warden` links.

## Build

`GOFLAGS=-count=1 make test`, `make build` and `make assets` each exited 0. All five
packages were ok.

## describe (the design)

`dist/warden-driver-qemu describe` exited 0:

```
{"spec_version":[1],"name":"qemu","version":"dev","vendor":"buildwarden","bug_url":"https://github.com/buildwarden/buildwarden-driver-qemu/issues/new","host":"linux/amd64","guests":["vm:linux/amd64","vm:windows/amd64"],"external":{"executables":["qemu-system-x86_64","qemu-img"],"instructions":"https://github.com/buildwarden/buildwarden-driver-qemu/blob/main/docs/installation.md"},"commands":["run","reap","doctor","image-prepare","image-list","image-verify"],"capabilities":{"shell":false,"keep":"stopped","exited":false,"containerfile":"translate","image_os":["linux","windows"],"default_image_os":"linux","relay_shapes":["linux-vm/v1"]}, ... "ext":[]}
```

The full output is in `logs/describe.log`.

- `contract`, `guest_os` and `capabilities.vm` are gone. `spec_version`, `host` (this
  machine's platform), `guests` and `external` are present.
- `containerfile` stays, as the design keeps it.
- The guests are stated with no Windows exception, as finding f1 notes for a Windows build.

## A driver built before this change (the design)

The trunk driver was built from `origin/program/componentization` 9fb4917, with
`make build`, exit 0. Its `describe` still gives `"contract":[1]`, `vm`, `guest_os`.

It was copied beside this head's `dist/warden` in a scratch directory. A direct build then
exited 1:

```
[warden] ERROR: driver defect: the driver "qemu" (.../session-dst/old/warden-driver-qemu) describe: does not match the contract's schema: ...
- at '': missing properties 'spec_version', 'host', 'guests'
  This is a bug in the driver "qemu" (...); report it to whoever provides it
```

The error names the driver's file and the missing `spec_version`. `driver list` with it
showed `qemu ... beside warden, shadows the driver linked into warden`. The worktree was
removed afterwards.

## The qemu driver's cases

1. **Host.**
   - `dist/warden doctor --driver qemu` exited 0 and ended `ok`.
   - `driver list` shows `qemu dist/warden-driver-qemu beside warden`. The command
     exits 0. Its last line says the default container driver isn't found, which is
     expected on this checkout.
   - `setup --driver qemu` printed its one line: "--driver qemu needs no host setup;
     prepare a base image with 'warden image prepare'".
2. **Builds** (the design's Linux build).
   - Direct boot, `build --driver qemu --script build.sh`: SUCCEEDED in 13 s. `inspect`
     found all 7 signatures valid.
   - `FROM alpine:3.21` with a `COPY` and an HTTPS fetch: SUCCEEDED in 32 s, and the
     output has `hello-copy` and `fetched-https`. `inspect --verify-disks` found all 13
     signatures valid.
   - `image prepare --driver qemu ubuntu:24.04` exited 0 (already in the cache).
   - `--image ~/.cache/warden/images/ubuntu_24_04.qcow2` with the direct script:
     SUCCEEDED, the guest printing `Linux version 6.8.0-155-generic`. `inspect` passed.
   - `image list --driver qemu` lists both qemu images. `image verify --driver qemu`
     exited 0 with 6 `ok`.
   - Every build's `driver.json` has `"found": "beside-warden"` and keeps
     `"contract": 1`, as decided.
3. **Ends.** `slow/build.sh` is a 90 s sleep, and each end was sent after
   `started-long-step`.

   | End | Exit | After |
   |---|---|---|
   | SIGINT | 130 | 0 QEMUs, no work dir, no driver |
   | SIGTERM | 1 | 0 QEMUs, no work dir, no driver |
   | `kill -9` warden | 137 | the driver stopped both QEMUs itself: 0 QEMUs, no work dir, no driver |
   | `kill -9` driver | 1 | warden reaped both QEMUs: 0 left, no work dir |

   - The `kill -9` driver run also printed "warning: the driver's teardown failed: ...
     ended with neither stopped nor failed" and "lost the connection to the relay".
   - `kill -STOP` driver plus `kill -9` warden left 2 QEMUs and the work dir. The first
     `clean --driver qemu` printed `Removing the build's QEMU` twice and `Removing
     /tmp/warden-qemu-...`, then "Removed 5 resource(s)", leaving 0 QEMUs. The second
     printed "Nothing to clean.".
   - `--keep-vms` ended with "left /tmp/warden-qemu-ae7zq3rb-...", exit 0 and 0 QEMUs
     (keep: stopped). `clean --driver qemu` printed "Nothing to clean." and left it. I
     removed it by hand afterwards.
   - The first try's `clean` had no `--driver`, so it went to the default container
     driver and wasn't the case. I reran keep and clean with `--driver qemu`.
4. **The suite** (the design). `make driver-conformance
   DRIVER_CONFORMANCE_FLAGS="--guest linux"` ran both tiers ("run: full; guests linux")
   and exited 0 in 171 s.
   - 35 `ok`, 0 FAIL, "guest linux: pass", "guest windows: not selected".
   - That includes the new `static: statement (DRV-36, DRV-37)`, `static: describe
     (DRV-36)` and `static: capabilities (DRV-37)`.
   - The skips are clean, shell, exited and ext, each not listed or false in describe.
6. **The build link.** `make build-link BUILD_LINK_OUT=.scratch/session-dst/bl` (no sudo,
   0 QEMUs before) ran from 21:23:22 to 21:35:18 and exited 0.
   - 1,318 `: pass` lines, and none fail or not run.
   - The host's public address has its lines, `direct link host <host public address>
     tcp/22, /53, /80 ...: pass`. The address itself is left out here.
   - The evidence directory is `.scratch/session-dst/bl/`.
7. **The relay's release.** `~/.cache/warden/relay` was moved aside first, and nothing else
   in the cache was cleared.
   - The first build said `Downloading relay 1.0.0-dev.1 from
     https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/` and
     SUCCEEDED in 17 s. The second did not download and SUCCEEDED. Both `inspect`s found 7
     valid.
   - `relay.log`: `relay 1.0.0-dev.1 started: mode vm, claim address 10.0.2.15:8301, build
     interface eth0`, with `<claim token>` twice.
   - I checked the token in the two case 8 builds, reading each 64-character
     `warden.claim_token` from the relay QEMU's command line. It appears 0 times in their
     `relay.log`, `build-output.log` and warden's output. The saved `ps` captures were
     redacted afterwards.
   - A local copy of the release with `relay_verify = "manifest"` SUCCEEDED, and inspect
     passed.
   - A wrong `sha256:` was refused in 0 s ("has SHA-256 39adc3f0...00ed, not the
     0000..."), with at most 0 QEMUs.
   - A copy with an empty initramfs exited 1 in 3 s: "the relay VM stopped (it powered
     off): [ 2.18...] ... Kernel panic - not syncing: VFS: Unable to mount root fs ...;
     its console is in .../o7e/relay.log".
   - Afterwards the downloaded entry was set aside and the original
     `~/.cache/warden/relay` put back: 3 entries, as found.
8. **The relay VM's size**, from the relay QEMU's command line during a build:
   - Default: `-m 512 -smp 1`. That is the release's 512 MiB, and min(4, ceil(2/2)) = 1
     CPU. SUCCEEDED.
   - `relay_memory_mb = 1024`, `relay_cpus = 2`: `-m 1024 -smp 2`. SUCCEEDED.
   - `relay_memory_mb = 256`: refused ("below the floor of 512 MiB, which the relay release
     1.0.0-dev.1 ... states"), with 0 QEMUs.
   - `relay_cpus = 33`: refused ("more than the 32 CPUs"), with 0 QEMUs.
   - `relay_cpus = 0`: `doctor` exited 1 ("below the floor of 1").

## End state

- No `qemu-system-*`, no `warden-qemu-*` and no driver process is left.
- The relay cache is as found. Logs are in `.scratch/session-dst/logs/`.
