# extract-qemu: validate/macos-qemu at buildwarden-driver-qemu 96c5e23918bd

Session `macbook.attended-20261217T230655Z` (attended), worker
`host:macos-qemu/macbook.attended-20261217T230655Z`, 2026-12-17 15:18 to 16:05
PST. Mac, Apple silicon (arm64), QEMU from Homebrew (`/opt/homebrew/bin/qemu-system-aarch64`).
Worktrees, detached at the pushed heads build and review passed at:

- `.scratch/buildwarden/buildwarden-driver-qemu/extract-qemu` at
  `origin/feat/extract-qemu` = `96c5e23918bd` ("Move the kit pin to buildwarden 3f4b578e");
  kit pin `github.com/buildwarden/buildwarden v0.7.0-dev.6.0.20261217222548-3f4b578ec7ca`.
- `.scratch/buildwarden/buildwarden/extract-qemu` at `origin/feat/extract-qemu` =
  `74f6729ddc12` (comments and docs only; nothing to run natively).

Commands run from the loop checkout's root unless `cd W` is shown; `W` stands for
the driver worktree, `C` for `.scratch/cases-extract-qemu`. No `warden` or
`warden-driver-qemu` on `PATH` (`which -a`: not found). `$TMPDIR` is macOS's
default, `/var/folders/4m/c4_8507d2_34mhx8_l_29f8w0000gn/T/` (49 characters).

Result: **fail**. Case 4: the lifecycle tier fails every case that opens the
relay tunnel, now with `connection refused`: the suite puts the driver's
temporary root in `$TMPDIR/driver-conformance-<n>/tmp`, and with a temporary
root that long the qemu driver's builds never reach the relay. `dist/warden`
alone fails the same way with `TMPDIR` set to a path of that length, and so does
the linked copy in `warden` at the same pin: the defect was there before the
move. With a short `TMPDIR` the whole suite passes. Cases 1, 2 and 5 as
expected; case 3 as expected except one step that macOS does not allow as
written (3e, below).

## Repository's validation

```
cd W; make test                      # exit 0
ok  github.com/buildwarden/buildwarden-driver-qemu/cmd/warden-driver-qemu  0.289s
ok  github.com/buildwarden/buildwarden-driver-qemu/internal/qemu           12.725s
ok  github.com/buildwarden/buildwarden-driver-qemu/tools/build-vm          0.238s

cd W; make clean; make build         # exit 0
  dist/warden-driver-qemu, dist/warden (pin), warden-relay-linux-arm64,
  warden-io-linux-arm64, warden-io-windows-arm64.exe

cd W; make assets                    # exit 0 (relay VM rebuilt from the new pin's tools/relay-vm)
  Base:          Alpine 3.21 minirootfs + iptables + linux-virt modules
  busybox-static-1.37.0-r15.apk: OK
  Build VM initramfs: 3.2M
  cp ... dist/relay-vm-vmlinuz, relay-vm-initramfs.cpio.gz, build-vm-vmlinuz,
     build-vm-initramfs.cpio.gz, build-vm-initramfs.cpio.gz.link-channel
```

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
W/dist/warden build --driver qemu -o C/out/direct --timeout 15m C/direct   # exit 0 (8 s)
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

W/dist/warden image verify --driver qemu  # exit 0, 14 entries ok, none otherwise
```

## Case 3: ends — as expected, but for 3e's run process (not possible on macOS as written)

`C/slow/build.sh` prints `slow build started` and sleeps 600 s. Each subcase
started `W/dist/warden build --driver qemu [flags] -o C/out/<name> --timeout 15m
C/slow` in the background, waited for `slow build started` in its log, took
warden's PID, the driver's (`pgrep -P <warden> -f warden-driver-qemu`) and the
work directory (`$TMPDIR/warden-qemu-*`), and listed `ps -A -ww -o pid,args`
lines with `qemu-system` naming that work directory: two each time (relay and
build VM). "After" is 3 s after the end: `ps -A -ww -o pid,args` lines naming the
work directory, and `$TMPDIR/warden-qemu-*`. (The helper first matched the
work directory with `$TMPDIR`'s doubled slash and found no QEMU; it was changed
to match the directory's base name and the SIGINT subcase rerun: 3a is the rerun.)

```
3a  kill -INT <warden>                   # warden exit 130
    Interrupted, cleaning up... (press ctrl+c again to force)
    warden: build interrupted
    before: qemu-system-aarch64 pids 89798, 89818; after: 0 naming warden-qemu-othzxsqr-4105037377;
    temp root: no warden-qemu-*; driver gone

3b  kill -TERM <warden>                  # warden exit 1
    warden: build terminated (SIGTERM)
    before: 89856, 89877; after: 0; temp root: none; driver gone

3c  kill -9 <warden>                     # warden exit 137
    driver gone after ~2 s by itself; before: 89921, 89936; after: 0; temp root: none

3d  kill -9 <driver>                     # warden exit 1
    Removing the build's QEMU, process 90004 (/opt/homebrew/bin/qemu-system-aarch64)
    Removing the build's QEMU, process 89984 (/opt/homebrew/bin/qemu-system-aarch64)
    Removing /var/folders/.../T/warden-qemu-62vpfxpg-604322195
    [warden] warning: the driver's teardown failed: driver defect: the driver "qemu" (...) ended with neither stopped nor failed
    warden: build FAILED
    [warden] ERROR: build failed: lost the connection to the relay
    after: 0; temp root: none
```

The warning and the ERROR in 3d are warden's report of a driver killed with
SIGKILL, which the case causes.

```
3e  kill -STOP <driver>; kill -9 <warden>   # warden exit 137
    driver 90052: gone 3 s later (ps -p prints nothing); qemu naming the work dir: 2
    W/dist/warden clean --driver qemu       # exit 0
    Cleaning up after build tkrjbaqt (qemu)
    Removing the build's QEMU, process 90073 (/opt/homebrew/bin/qemu-system-aarch64)
    Removing the build's QEMU, process 90053 (/opt/homebrew/bin/qemu-system-aarch64)
    Removing /var/folders/.../T/warden-qemu-tkrjbaqt-1552447118
    Cleaning up after build 2kl0ovl1 (qemu)
    Removed 5 resource(s).
    after: 0; temp root: none
    W/dist/warden clean --driver qemu       # exit 0
    Nothing to clean.
```

The stopped driver does not survive warden's death on macOS, so clean finds
no run process to kill. Rerun, with stats:

```
    driver 90152: PPID 90145 (warden), PGID 90152 (its own group), STAT T after kill -STOP
    kill -9 <warden>; ps -o pid=,ppid=,stat= -p 90152 at +1..+5 s: nothing
    W/dist/warden clean --driver qemu       # exit 0
    Removing the build's QEMU, process 90173 (...); Removing the build's QEMU, process 90153 (...)
    Removing /var/folders/.../T/warden-qemu-o2nsca4j-3714961470
    Removed 4 resource(s).
    W/dist/warden clean --driver qemu       # exit 0
    Nothing to clean.
```

The driver leads its own process group. When warden dies, that group is
orphaned while it has a stopped member, and POSIX has the kernel send it
SIGHUP and SIGCONT. The driver ends on the SIGHUP and leaves both QEMUs and the
work directory, and clean removes them. So the "kills the run process" part of
3e cannot be set up on macOS with `kill -STOP` as the case is written. The rest
of 3e showed what the design expects: clean removes both QEMUs and the work
directory, and a second clean removes 0. This is a matter for the case's
wording, not a driver result.

```
3f  W/dist/warden build --driver qemu --keep-vms -o C/out/keep --timeout 10m C/direct   # exit 0
    [warden] --keep-vms: left /var/folders/.../T/warden-qemu-i8r7c4j2-170224854
    warden: build SUCCEEDED
    qemu-system processes: 0
    W/dist/warden clean --driver qemu       # exit 0
    Nothing to clean.
    $TMPDIR/warden-qemu-i8r7c4j2-170224854 still there (kept), qemu-system: 0
```

## Case 4: the suite — FAIL

```
cd W; make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"
                                          # exit 2 (make: *** [driver-conformance] Error 1), 15:19 to 15:41
go tool driver-conformance --driver dist/warden-driver-qemu --guest linux
run: full; guests linux
static: every check ok; skip relay shapes (no compatible entry), relay keys refused
  (lists none), ext with no request (ext not listed)
ok   lifecycle[linux]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
FAIL lifecycle[linux]: sequence (DRV-16, ...): opening the tunnel at 127.0.0.1:51085: relaycfg: relay at 127.0.0.1:51085 never accepted the tunnel: context deadline exceeded (last error: dial tcp 127.0.0.1:51085: connect: connection refused)
FAIL lifecycle[linux]: success, inputs, failure, diagnostics, two at once, keep: the same error
FAIL lifecycle[linux]: stop, end of input, orphaned, kill: after environment: the same error
ok   lifecycle[linux]: reap (DRV-24)
skip lifecycle[linux]: clean (not listed), shell (capabilities.shell false), exited (capabilities.exited false)
ok   lifecycle[linux]: doctor (DRV-25)
guest linux: fail

cd W; make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux --smoke --tier lifecycle"
                                          # exit 2
ok   lifecycle[linux]: probe
FAIL lifecycle[linux]: sequence, success, stop, kill: ... connect: connection refused (the same error)
guest linux: fail
```

The morning's run at 4aa7676 failed with `i/o timeout` (connect accepted, no
answer: the 16-character token), which the new pin's 64-hex token fixes. The
symptom now is `connection refused`. During the smoke run the driver's work
directory, `$TMPDIR/driver-conformance-572061559/tmp/warden-qemu-maknsqbe-2764276711`
(114 characters), held only `relay-initrd`. No `qemu-system-*` process
was ever seen in `ps -A -ww` while the cases ran.

The cause, reproduced without the suite: the temporary root's length. The
driver's relay network socket is `<work dir>/vlan.sock`
(`internal/qemu/driver.go:126`). Under the suite's root that path is about 124
characters, more than the 104 bytes macOS allows a unix socket path. Under the
default `$TMPDIR` it is about 90.

```
TMPDIR=$TMPDIR/driver-conformance-0000000000/tmp W/dist/warden build --driver qemu -o C/out/longtmp --timeout 4m C/direct
                                          # exit 1
[warden] starting relay...
warden: build FAILED
[warden] ERROR: connecting to relay: relaycfg: relay at 127.0.0.1:58773 never accepted the tunnel: context deadline exceeded (last error: dial tcp 127.0.0.1:58773: connect: connection refused)

the same with --verbose                   # exit 1
init: keys from /proc/cmdline: warden.net warden.claim_token
init: build-if=eth0 up; the relay addresses it from the claim
warden: build FAILED   (the same ERROR)
  where the default TMPDIR's verbose build goes on with
  init: nat-if=eth1 ... / init: ready; relay awaiting claim on :8301 / relay: claimed ... SUCCEEDED

qemu-system-aarch64 -machine none -display none -nodefaults -netdev stream,id=b,server=on,addr.type=unix,addr.path=<125-character path>
  keeps running with no error, and no socket appears at the path or at its 103-character prefix (stopped with kill)

cd W; TMPDIR=/tmp/cq make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux --smoke --tier lifecycle"
                                          # exit 0
ok   lifecycle[linux]: probe, sequence, success, stop, kill
guest linux: pass

cd W; TMPDIR=/tmp/cq make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"
                                          # exit 0, 15:54 to 15:56
static: as above
ok   lifecycle[linux]: probe, sequence, success, inputs, failure, stop, end of input,
     orphaned, kill, reap, diagnostics, two at once, keep, doctor
skip lifecycle[linux]: clean (not listed), shell, exited
guest linux: pass
```

`TMPDIR=/tmp/cq` is a diagnostic, not the case: with the default temporary
root the case fails. The linked copy has the same defect (below, case 5), so it
predates the move. The driver repository's trunk holds no driver to compare.
`driver/qemu/driver.go:121` in buildwarden's frozen copy makes the same
`vlan.sock` path.

## Case 5: comparison with the linked copy — as expected

`C/linked/dist/warden`: warden at the same pin (`go -C W build -o
C/linked/dist/warden github.com/buildwarden/buildwarden/cmd/warden`, with cgo),
with W/dist's boot assets and guest binaries beside it and no driver binary.

```
C/linked/dist/warden driver list          # exit 0
qemu            (linked into warden)  linked
C/linked/dist/warden doctor --driver qemu # exit 0: the same five lines as case 1, ending ok
C/linked/dist/warden setup --driver qemu  # exit 0: the same line as case 1
C/linked/dist/warden image list           # exit 0: the same three lines as case 2
C/linked/dist/warden image verify --driver qemu   # exit 0: 14 ok, as case 2
C/linked/dist/warden build --driver qemu -o C/out/direct-linked --timeout 10m C/direct   # exit 0
[warden] hashing build-vm-vmlinuz (9.2 MiB, first use or changed)...
[warden] hashing build-vm-initramfs.cpio.gz (3.2 MiB, first use or changed)...
direct-boot build ok
warden: build SUCCEEDED

TMPDIR=$TMPDIR/driver-conformance-0000000000/tmp C/linked/dist/warden build --driver qemu -o C/out/longtmp-linked --timeout 4m C/direct
                                          # exit 1
warden: build FAILED
[warden] ERROR: connecting to relay: relaycfg: relay at 127.0.0.1:59646 never accepted the tunnel: context deadline exceeded (last error: dial tcp 127.0.0.1:59646: connect: connection refused)
```

Apart from the last build, the only differences are `driver list`'s line and
the hashing lines, which come from the linked build's own asset-hash cache.
"What a user sees" lists both.

## Left behind

None. `C`, `/tmp/cq`, `$TMPDIR/driver-conformance-0000000000` and the kept work
directory `$TMPDIR/warden-qemu-i8r7c4j2-170224854` were deleted at the end. No
`qemu-system-*`, `warden`, driver, relay or `driver-conformance` process
remained.
