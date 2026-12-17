# extract-qemu: validate/macos-qemu at buildwarden-driver-qemu 4aa7676b511d

Session `macbook.20261217T124005Z` (unattended), worker
`host:macos-qemu/macbook.20261217T124005Z`, 2026-12-17. Mac, Apple silicon
(arm64). Worktree `.scratch/buildwarden/buildwarden-driver-qemu/extract-qemu`,
detached at `origin/feat/extract-qemu` = `4aa7676` ("Let builds run where the
driver looks no processes up"), the head build and review passed at. Kit pin
`github.com/buildwarden/buildwarden v0.7.0-dev.6.0.20261216204359-af0dc4b547d9`.
Every command is run from the loop checkout's root; `W` below stands for
`.scratch/buildwarden/buildwarden-driver-qemu/extract-qemu`.

Result: **fail**. Case 4: the conformance suite's lifecycle tier fails every
case that opens the relay tunnel (`relay at 127.0.0.1:<port> never accepted
the tunnel`), twice, the second time on a quiet machine, while `dist/warden`
builds with the same driver binary succeed before, between and after. Cases
1, 2 and 5 showed what the design expects; case 3 could not run in this
session (see below).

## Repository's validation

```
make -C W test                       # exit 0
ok  github.com/buildwarden/buildwarden-driver-qemu/cmd/warden-driver-qemu  0.232s
ok  github.com/buildwarden/buildwarden-driver-qemu/internal/qemu           23.854s
ok  github.com/buildwarden/buildwarden-driver-qemu/tools/build-vm          0.168s

make -C W build                      # exit 0
  dist/warden-driver-qemu, dist/warden (pin), warden-relay-linux-arm64,
  warden-io-linux-arm64, warden-io-windows-arm64.exe

make -C W assets                     # exit 0 (fresh worktree: relay VM built from the pin's tools/relay-vm)
  Base: Alpine 3.21 minirootfs + iptables + linux-virt modules
  busybox-static-1.37.0-r15.apk: OK
  Build VM initramfs: 3.2M
  cp ... dist/relay-vm-vmlinuz, relay-vm-initramfs.cpio.gz, build-vm-vmlinuz,
     build-vm-initramfs.cpio.gz, build-vm-initramfs.cpio.gz.link-channel
```

## Case 1: host — as expected

```
W/dist/warden doctor --driver qemu   # exit 0
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok

W/dist/warden driver list            # exit 0
qemu   .../extract-qemu/dist/warden-driver-qemu   beside warden
         shadows the driver linked into warden

W/dist/warden setup --driver qemu    # exit 0
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
```

## Case 2: builds — as expected

Contexts under `.scratch/cases/extract-qemu/`. `direct/build.sh` writes and
prints a line; `cf/Containerfile` is `FROM alpine:3.21`, `COPY hello.txt`, and
`wget` of `https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml`.

A first direct-boot run had `uname` in the script, which the busybox build VM
does not have (`/tmp/build.sh: line 3: uname: not found`, exit 127): the
script's fault, not the driver's; the line was removed and the build rerun.

```
W/dist/warden build --driver qemu -o .scratch/cases/extract-qemu/out/direct --timeout 15m .scratch/cases/extract-qemu/direct
                                     # exit 0
direct-boot build ok
warden: build SUCCEEDED

W/dist/warden inspect .scratch/cases/extract-qemu/out/direct   # exit 0
ENVIRONMENT vm-disk-chain/v1 payload verified; qemu linux/arm64
kernel build-vm-vmlinuz sha256:2d96f1894ff9; initrd build-vm-initramfs.cpio.gz sha256:6f2cadfd9470
SIGNATURES: All 7 signatures valid; COMPLETENESS: All channels closed

out/direct/driver.json: "name": "qemu", "version": "dev", "contract": 1,
  "path": ".../extract-qemu/dist/warden-driver-qemu",
  "sha256": "97f25610219636944fff4dd21183d27f5c764217ff956e322a15d96531092e54",
  "found": "beside-warden", "shadowed": [{".../dist/warden", "found": "linked"}]

W/dist/warden build --driver qemu -o .scratch/cases/extract-qemu/out/cf --timeout 20m .scratch/cases/extract-qemu/cf/Containerfile
                                     # exit 0
hello from the COPY
---
warden: build SUCCEEDED

W/dist/warden inspect --verify-disks .scratch/cases/extract-qemu/out/cf   # exit 0
disk alpine_3_21.qcow2 197.5 MB sha256:ebaef97d702d local [ok]
CONTEXT GET /hello.txt (20 bytes)
GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
SIGNATURES: All 13 signatures valid; COMPLETENESS: All channels closed

W/dist/warden image prepare --driver qemu ubuntu:24.04   # exit 0 (image already in the cache)
Base image ready: ~/Library/Caches/warden/images/ubuntu_24_04.qcow2

W/dist/warden build --driver qemu --image ~/Library/Caches/warden/images/ubuntu_24_04.qcow2 -o .scratch/cases/extract-qemu/out/image --timeout 20m .scratch/cases/extract-qemu/direct
                                     # exit 0
direct-boot build ok
warden: build SUCCEEDED

W/dist/warden image list             # exit 0
qemu    linux    ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    linux    ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    windows  ~/Library/Caches/warden/images/windows-arm64.qcow2

W/dist/warden image verify --driver qemu   # exit 0
qemu ok for every entry (12), among them ubuntu_24_04.qcow2, alpine_3_21.qcow2
and W/dist/build-vm-initramfs.cpio.gz, W/dist/build-vm-vmlinuz
```

## Case 3: ends — not run

Not run: the unattended allowlist (`native/settings.native.json`) has no
`kill` and no `ps`, so this session can neither send SIGINT, SIGTERM, SIGKILL
or SIGSTOP to warden or the driver nor list `qemu-system-*` processes, and
`native-run.sh` does not take them. Not a result either way.

## Case 4: the suite — FAIL

```
make -C W driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"
                                     # exit 2 (make: *** [driver-conformance] Error 1), 04:47 to about 05:40
go tool driver-conformance --driver dist/warden-driver-qemu --guest linux
run: full; guests linux
static: every check ok; skip relay shapes (no compatible entry), relay keys
  refused (lists none), ext with no request (ext not listed)
ok   lifecycle[linux]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
FAIL lifecycle[linux]: sequence (DRV-16, ...): opening the tunnel at 127.0.0.1:49793: relaycfg: relay at 127.0.0.1:49793 never accepted the tunnel: context deadline exceeded (last error: read tcp 127.0.0.1:49805->127.0.0.1:49793: i/o timeout)
FAIL lifecycle[linux]: success, inputs, failure, diagnostics, two at once, keep: the same error
FAIL lifecycle[linux]: stop, end of input, orphaned, kill: after environment: the same error
ok   lifecycle[linux]: reap (DRV-24)
skip lifecycle[linux]: clean (not listed), shell (capabilities.shell false), exited (capabilities.exited false)
ok   lifecycle[linux]: doctor (DRV-25)
guest linux: fail
```

A finch VM on the same Mac lost its loopback SSH forward during that run (the
macos-finch evidence of extract-container), so the tier was rerun alone,
after a direct-boot build that succeeded:

```
W/dist/warden build --driver qemu -o .scratch/cases/extract-qemu/out/direct2 --timeout 10m .scratch/cases/extract-qemu/direct
                                     # exit 0, build SUCCEEDED

make -C W driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux --smoke --tier lifecycle"
                                     # exit 2
ok   lifecycle[linux]: probe
FAIL lifecycle[linux]: sequence: opening the tunnel at 127.0.0.1:49962: relaycfg: relay at 127.0.0.1:49962 never accepted the tunnel: context deadline exceeded (last error: read tcp 127.0.0.1:49977->127.0.0.1:49962: i/o timeout)
FAIL lifecycle[linux]: success, stop, kill: the same error
guest linux: fail
```

What is known of the cause, without code read for it: the TCP connect to the
claim address succeeds (QEMU's host forward accepts) and the relay behind it
never answers the tunnel's upgrade request (`relaycfg.OpenTunnel`: 15 s read
deadline per attempt, retried until the claim deadline). `dist/warden` builds
with this driver binary open the same relay's tunnel and succeed. The driver
repository's trunk holds no driver yet, so there is no trunk to compare.

This matches the queued idea `suite-claim-token-relay-vm`: the suite's
lifecycle tier sends a 16-character claim token that `tools/relay-vm`'s init
refuses (it requires 64 lowercase hex digits), so no driver that boots that
relay VM can pass the tier; warden's own token passes, as the builds here
show. Matching symptoms, not verified by reading the relay's log.

## Case 5: comparison with the linked copy — as expected

`.scratch/cases/extract-qemu/linked/dist/warden`: warden at the same pin
(`go -C W build -o ... github.com/buildwarden/buildwarden/cmd/warden`, with
cgo, where `make build` sets `CGO_ENABLED=0`), with the boot assets and guest
binaries of `W/dist` beside it and no driver binary.

```
linked/dist/warden driver list       # exit 0
qemu   (linked into warden)  linked
linked/dist/warden doctor --driver qemu   # exit 0: the same six lines as case 1, ending ok
linked/dist/warden setup --driver qemu    # exit 0: the same line as case 1
linked/dist/warden image list             # exit 0: the same three lines as case 2
linked/dist/warden image verify --driver qemu   # exit 0: the same 12 ok lines as case 2
linked/dist/warden build --driver qemu -o .scratch/cases/extract-qemu/out/direct-linked --timeout 10m .scratch/cases/extract-qemu/direct
                                     # exit 0
[warden] hashing build-vm-vmlinuz (9.2 MiB, first use or changed)...
[warden] hashing build-vm-initramfs.cpio.gz (3.2 MiB, first use or changed)...
direct-boot build ok
warden: build SUCCEEDED
```

The only difference is `driver list`'s line, which "What a user sees" lists.
