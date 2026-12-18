# extract-qemu: validate/macos-qemu at buildwarden-driver-qemu d0671c52af26

Session `macbook.attended-20261217T230655Z` (attended), worker
`host:macos-qemu/macbook.attended-20261217T230655Z`, 2026-12-17 16:18 to 16:28
PST. Mac, Apple silicon (arm64), QEMU from Homebrew (`/opt/homebrew/bin/qemu-system-aarch64`).
The second run of this step in this session; the first, at `96c5e23918bd`, is
`macos-qemu-96c5e23918bd.md` (fail, case 4). Worktrees, detached at the pushed heads:

- `.scratch/buildwarden/buildwarden-driver-qemu/extract-qemu` at
  `origin/feat/extract-qemu` = `d0671c52af26` ("Keep a unix: VNC display's path the
  driver's working directory's"), after `cba305c` ("Reach the VMs' socket from the work
  directory, whatever its length"); kit pin unchanged,
  `github.com/buildwarden/buildwarden v0.7.0-dev.6.0.20261217222548-3f4b578ec7ca`.
  `git diff --stat 96c5e23918bd..HEAD`: docs/driver.md, internal/qemu/driver.go,
  internal/qemu/reap_test.go, internal/qemu/vm.go, internal/qemu/vm_test.go.
- `.scratch/buildwarden/buildwarden/extract-qemu` at `origin/feat/extract-qemu` =
  `74f6729ddc12` (unchanged; comments and docs only; nothing to run natively).

The design's macos-qemu cases (`extract-qemu.design.md`, Tests) and the driver's
`AGENTS.md` "How `macos-qemu` validates" are unchanged since the first run, case 3's
`kill -STOP` wording included. Commands run from the loop checkout's root unless
`cd W` is shown; `W` stands for the driver worktree, `C` for
`.scratch/cases-extract-qemu`. No `warden` or `warden-driver-qemu` on `PATH` (`which
-a`: not found). `$TMPDIR` is macOS's default (49 characters); no command but the
labelled diagnostic overrides it.

Result: **pass**. Case 4, the suite, passes under its own default temporary root
(`$TMPDIR/driver-conformance-<n>/tmp`), which failed at `96c5e23918bd`. Cases 1, 2,
3 and 5 as expected; 3e's "kills the run process" cannot be set up on macOS as
written, exactly as in the first run (below): a matter of the case's wording.

## Repository's validation

```
cd W; make test                      # exit 0
ok  github.com/buildwarden/buildwarden-driver-qemu/cmd/warden-driver-qemu  0.260s
ok  github.com/buildwarden/buildwarden-driver-qemu/internal/qemu           12.403s
ok  github.com/buildwarden/buildwarden-driver-qemu/tools/build-vm          (cached)

cd W; make clean; make build         # exit 0, exit 0
  dist/warden, warden-driver-qemu, warden-relay-linux-arm64,
  warden-io-linux-arm64, warden-io-windows-arm64.exe

cd W; make assets                    # exit 0
  Base:          Alpine 3.21 minirootfs + iptables + linux-virt modules
  busybox-static-1.37.0-r15.apk: OK
  Build VM initramfs: 3.2M
  cp ... dist/relay-vm-vmlinuz, relay-vm-initramfs.cpio.gz, build-vm-vmlinuz,
     build-vm-initramfs.cpio.gz, build-vm-initramfs.cpio.gz.link-channel
```

## Case 4: the suite — as expected (run first, default temporary root)

```
cd W; make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"
                                          # exit 0, 16:20:58 to 16:22:54; no TMPDIR override
go tool driver-conformance --driver dist/warden-driver-qemu --guest linux
run: full; guests linux
ok   static: describe, declarations, capabilities, undeclared argument, only the named file,
     tables it does not own, config file and key refused, a listed key in another letter case,
     reap with its config file gone, probes, guests, unlisted commands, contract version,
     invalid request, reap of an unknown build, run with no start, image-list and doctor
skip static: relay shapes (DRV-71): the driver declares no compatible entry
skip static: relay keys refused (...): the driver lists none of the relay's keys
skip static: ext with no request (DRV-34): ext is not listed
ok   lifecycle[linux]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[linux]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[linux]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[linux]: inputs, failure (DRV-45)
ok   lifecycle[linux]: stop (DRV-24, DRV-49)
ok   lifecycle[linux]: end of input (DRV-50, DRV-51)
ok   lifecycle[linux]: orphaned (DRV-51)
ok   lifecycle[linux]: kill (DRV-24, DRV-61, DRV-C10)
ok   lifecycle[linux]: reap (DRV-24)
ok   lifecycle[linux]: diagnostics, two at once (DRV-45)
skip lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
ok   lifecycle[linux]: keep (DRV-24, DRV-49)
skip lifecycle[linux]: shell (...): capabilities.shell is false
skip lifecycle[linux]: exited (DRV-48): capabilities.exited is false
ok   lifecycle[linux]: doctor (DRV-25)
guest linux: pass
guest windows: not selected
```

Both tiers (static and lifecycle) ran; flags `--guest linux`. Afterwards `$TMPDIR`
held no `driver-conformance-*` or `warden-qemu-*`, and no `qemu-system`, `warden` or
`driver-conformance` process ran.

Diagnostic, not the case: the first run's reproduction, a direct-boot build under a
temporary root as long as the suite's, with the moved driver and with the linked copy
(the frozen copy in buildwarden, which the item does not change).

```
LT=$TMPDIR/driver-conformance-0000000000/tmp
TMPDIR=$LT W/dist/warden build --driver qemu -o C/out/longtmp --timeout 4m C/direct     # exit 0
direct-boot build ok
warden: build SUCCEEDED (output: .scratch/cases-extract-qemu/out/longtmp)

TMPDIR=$LT C/linked/dist/warden build --driver qemu -o C/out/longtmp-linked --timeout 4m C/direct   # exit 1
warden: build FAILED
[warden] ERROR: connecting to relay: relaycfg: relay at 127.0.0.1:60684 never accepted the tunnel: context deadline exceeded (last error: dial tcp 127.0.0.1:60684: connect: connection refused)
```

The moved driver now works under the long root; the frozen linked copy still fails
there, as it did before the move (out of this item's scope).

## Case 1: host — as expected

```
cd W; dist/warden doctor --driver qemu    # exit 0
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok

cd W; dist/warden driver list             # exit 0
qemu   .../extract-qemu/dist/warden-driver-qemu   beside warden
         shadows the driver linked into warden

cd W; dist/warden setup --driver qemu     # exit 0
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
```

## Case 2: builds — as expected

`C/direct/build.sh` writes a line to /tmp and prints it; `C/cf/Containerfile` is
`FROM alpine:3.21`, `COPY hello.txt /hello.txt`, `RUN cat /hello.txt` and `wget`
of `https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml`.

```
W/dist/warden build --driver qemu -o C/out/direct --timeout 15m C/direct   # exit 0
direct-boot build ok
warden: build SUCCEEDED (output: .scratch/cases-extract-qemu/out/direct)

W/dist/warden inspect C/out/direct        # exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
  SIGNATURES: All 7 signatures valid
  COMPLETENESS: All channels closed

C/out/direct/driver.json: name qemu, version dev, contract 1,
  path .../extract-qemu/dist/warden-driver-qemu, found beside-warden,
  shadowed [{path .../extract-qemu/dist/warden, found linked}]

W/dist/warden build --driver qemu -o C/out/cf --timeout 20m C/cf/Containerfile   # exit 0
hello from the COPY
---
4191 /tmp/rel.yaml
warden: build SUCCEEDED (output: .scratch/cases-extract-qemu/out/cf)

W/dist/warden inspect --verify-disks C/out/cf   # exit 0
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local  [ok]
  CONTEXT GET /hello.txt (20 bytes)
  GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: All 13 signatures valid
  COMPLETENESS: All channels closed

W/dist/warden image prepare --driver qemu ubuntu:24.04   # exit 0
Base image ready: ~/Library/Caches/warden/images/ubuntu_24_04.qcow2

W/dist/warden build --driver qemu --image ~/Library/Caches/warden/images/ubuntu_24_04.qcow2 -o C/out/image --timeout 20m C/direct
                                          # exit 0
direct-boot build ok
warden: build SUCCEEDED (output: .scratch/cases-extract-qemu/out/image)

W/dist/warden image list                  # exit 0
qemu    linux    ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    linux    ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    windows  ~/Library/Caches/warden/images/windows-arm64.qcow2

W/dist/warden image verify --driver qemu  # exit 1 (first time)
qemu    missing  .../.scratch/cases-extract-qemu/linked/dist/build-vm-initramfs.cpio.gz
qemu    missing  .../.scratch/cases-extract-qemu/linked/dist/build-vm-vmlinuz
[warden] ERROR: 2 cached layer(s) changed or missing
  (the other 14 entries ok)
```

The two `missing` entries are the asset-hash cache's records of the first run's
case-5 linked copy, whose directory that run deleted at its end; they are not the
driver's assets. Once case 5 below had put the same files back at that path:

```
W/dist/warden image verify --driver qemu  # exit 0, 16 entries ok, none otherwise
```

## Case 3: ends — as expected, but for 3e's run process (not possible on macOS as written)

`C/slow/build.sh` prints `slow build started` and sleeps 600 s. `C/end.sh <name>
<action>` starts `W/dist/warden build --driver qemu -o C/out/<name> --timeout 15m
C/slow` in the background, waits for `slow build started` in its log, takes
warden's PID, the driver's (`pgrep -P <warden> -f warden-driver-qemu`) and the work
directory's base name (`$TMPDIR/warden-qemu-*`), lists the `qemu-system` PIDs whose
`ps -A -ww -o pid=,args=` line names it (two each time: relay and build VM), does the
action, waits for warden, then at +1, +2 and +3 s prints the driver (`ps -o pid=,stat=
-p`) and the QEMUs naming the work directory, and finally the temporary root's
`warden-qemu-*`.

```
3a  C/end.sh int int                      kill -INT <warden>; warden exit 130
    before qemu: 4864 4879; +1..+3 s: driver gone, qemu naming warden-qemu-mn9g6eot-303681496: none
    temp root: no warden-qemu-*
    Interrupted, cleaning up... (press ctrl+c again to force)
    warden: build interrupted

3b  C/end.sh term term                    kill -TERM <warden>; warden exit 1
    before qemu: 5019 5054; +1..+3 s: driver gone, qemu: none; temp root: none
    warden: build terminated (SIGTERM)

3c  C/end.sh kill9w kill9warden           kill -9 <warden>; warden exit 137
    before qemu: 5178 5218; +1 s: driver gone, qemu: none; temp root: none

3d  C/end.sh kill9d kill9driver           kill -9 <driver>; warden exit 1
    before qemu: 5293 5442; +1..+3 s: qemu: none; temp root: none
    Removing the build's QEMU, process 5442 (/opt/homebrew/bin/qemu-system-aarch64)
    Removing the build's QEMU, process 5293 (/opt/homebrew/bin/qemu-system-aarch64)
    Removing /var/folders/.../T/warden-qemu-8k56djih-1079241123
    [warden] warning: the driver's teardown failed: driver defect: the driver "qemu" (...) ended with neither stopped nor failed
    warden: build FAILED
    [warden] ERROR: build failed: lost the connection to the relay
```

The warning and the ERROR in 3d are warden's report of a driver killed with
SIGKILL, which the case causes (as in the first run).

```
3e  C/end.sh stopkill stopkill            kill -STOP <driver>; kill -9 <warden>; warden exit 137
    before qemu: 5512 5559
    driver stat: 5511 (pid) 5506 (ppid: warden) 5511 (pgid: its own) TN
    +1..+3 s: driver gone (ps -p prints nothing); qemu naming warden-qemu-bbo6fx6e-2720999837: 5512 5559
    temp root: .../T/warden-qemu-bbo6fx6e-2720999837
    W/dist/warden clean --driver qemu     # exit 0
    Cleaning up after build 1yvefrz6 (qemu)
    Cleaning up after build bbo6fx6e (qemu)
    Removing the build's QEMU, process 5559 (/opt/homebrew/bin/qemu-system-aarch64)
    Removing the build's QEMU, process 5512 (/opt/homebrew/bin/qemu-system-aarch64)
    Removing /var/folders/.../T/warden-qemu-bbo6fx6e-2720999837
    Removed 5 resource(s).
    after: qemu-system: none; ls -d $TMPDIR/warden-qemu-*: none
    W/dist/warden clean --driver qemu     # exit 0
    Nothing to clean.
```

As in the first run: the driver leads its own process group; when warden dies the
group is orphaned with a stopped member, and the kernel sends it SIGHUP and SIGCONT
(POSIX), so the driver ends and leaves both QEMUs and the work directory. Clean
then has no run process to kill, so the "kills the run process" part of 3e cannot
be set up on macOS with `kill -STOP` as the case is written; the design's wording
is unchanged since the first run. The rest of 3e showed what the design expects:
clean removes both QEMUs and the work directory, and a second clean removes 0.
(`Cleaning up after build 1yvefrz6` is 3c's build, whose state clean reaped with
nothing left to remove.)

```
3f  W/dist/warden build --driver qemu --keep-vms -o C/out/keep --timeout 10m C/direct   # exit 0
    [warden] --keep-vms: left /var/folders/.../T/warden-qemu-b4gnwci6-3124752273
    warden: build SUCCEEDED
    qemu-system processes: 0
    W/dist/warden clean --driver qemu     # exit 0
    Nothing to clean.
    ls -d $TMPDIR/warden-qemu-*: .../T/warden-qemu-b4gnwci6-3124752273 (kept, holds relay-initrd); qemu-system: 0
```

## Case 5: comparison with the linked copy — as expected

`C/linked/dist/warden`: warden at the same pin (`go -C W build -o
C/linked/dist/warden github.com/buildwarden/buildwarden/cmd/warden`, exit 0, with cgo),
with W/dist's boot assets and guest binaries beside it and no driver binary.

```
C/linked/dist/warden driver list          # exit 0
qemu            (linked into warden)  linked
C/linked/dist/warden doctor --driver qemu # exit 0: the same five lines as case 1, ending ok
C/linked/dist/warden setup --driver qemu  # exit 0: the same line as case 1
C/linked/dist/warden image list           # exit 0: the same three lines as case 2
C/linked/dist/warden build --driver qemu -o C/out/direct-linked --timeout 10m C/direct   # exit 0
[warden] hashing build-vm-vmlinuz (9.2 MiB, first use or changed)...
[warden] hashing build-vm-initramfs.cpio.gz (3.2 MiB, first use or changed)...
direct-boot build ok
warden: build SUCCEEDED
C/linked/dist/warden image verify --driver qemu   # exit 0: 16 ok, as W/dist/warden's rerun in case 2
```

The only differences are `driver list`'s line and the hashing lines, which come from
the linked build's own asset-hash entries. "What a user sees" lists both.

## Left behind

None. `C`, `$TMPDIR/driver-conformance-0000000000` and the kept work directory
`$TMPDIR/warden-qemu-b4gnwci6-3124752273` were deleted at the end. No
`qemu-system-*`, `warden`, driver, relay or `driver-conformance` process remained.
The asset-hash cache again holds entries for `C/linked/dist`, which is deleted, so a
later `warden image verify --driver qemu` lists those two as `missing` (exit 1) until
that path holds the files again; the cache was not cleared.
