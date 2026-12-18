# build-link-qemu: validate/macos-qemu at buildwarden-driver-qemu bc01499c86f1

Session `macbook.attended-20261218T184928Z` (attended), worker
`host:macos-qemu/macbook.attended-20261218T184928Z`, 2026-12-18 10:50 to 11:45 PST.
First validation of this item. Mac, Apple silicon (arm64), macOS 27.2.1 (26B131),
QEMU 11.1.1 from Homebrew (`/opt/homebrew/bin/qemu-system-aarch64`). Images: the
cached `alpine_3_21.qcow2` (sha256 `ebaef97d702d123d...`, Alpine Linux v3.21, kernel
6.12.3-0-virt), the program's `image.qcow2` over a copy of it (a chain of two), the
direct-boot assets from `make assets` (guest kernel 6.12.120-0-virt), and
`ubuntu_24_04.qcow2` for the repository's case 2.

Result: **fail**. Two of the design's cases fail, at both heads tested:

1. **direct: cases 1, 2, 3 not run** (counted as fail, exit 1). The program's build
   script (`tools/build-link/builds.go`, `const script`) runs `chmod 0755
   /tmp/build-link-probe`; the direct-boot build VM's initramfs has no `chmod`
   (`tools/build-vm/build-initramfs.sh` links only `sh mount mkdir cat echo ip ln ls
   sleep date rm set grep awk sed head insmod modprobe wget ping kill wait hostname
   env wc tr udhcpc printf` to busybox), so every direct build exits 127:
   `/tmp/build.sh: line 7: chmod: not found` / `warden: build FAILED (exit code 127)`.
2. **case 2 "on the link only the relay answers ARP" fails in cached, image and
   from-path** (and in direct, once it runs): `fail: no ARP answer from the relay
   100.127.255.253`. The relay does answer ARP; its link NIC has the same MAC as the
   build VM's, `52:54:00:12:34:56` (neither QEMU's `-device virtio-net-pci` sets
   `mac=`, so both take QEMU's default), and the probe's `readFrames`
   (`tools/build-link/probe/guest.go`) drops every frame whose source MAC is the
   guest's own, so it discards the relay's replies. Shown by hand below.

Every other line of the program passed in every configuration it ran in; all nine
refusals passed; the repository's validation (cases 1 to 5 of AGENTS.md) passed.

The driver head moved during this session: the step was claimed at `a49050ecb656`;
the cloud pushed `bc01499c86f1` ("Judge a relative backing name where QEMU opens
it; test build-link's exit 2", 2026-12-18T18:58Z) while the first `make build-link`
ran. It changes `internal/qemu/image.go`, `tools/build-link/main.go` (exit codes)
and docs/tests; not `builds.go`, the probe, or the QEMU NIC arguments. The design's
cases were run again at `bc01499c86f1` with the same two failures; the repository's
cases 3 to 5 and the suite ran at `a49050ecb656` only (below).

finch's VM (Virtualization.framework, pid 30725) ran throughout and was left
running. It is not a QEMU build, and the program did not count it: `ps-before`
lists only `qemu-system-*` processes whose `-pidfile` is in a `warden-qemu-*` work
directory (`parsePs`), and no configuration or build B was skipped for it (sister
finding (a) does not occur here). Sister finding (b), shell-mode input to
script(1), does not apply: the qemu driver declares `capabilities.shell` false and
no case uses a shell.

## Worktrees

- `.scratch/buildwarden/buildwarden-driver-qemu/build-link-qemu`, detached at
  `origin/feat/build-link-qemu`: first `a49050ecb6564e14`, then `bc01499c86f1cbeb`.
  Kit pin `github.com/buildwarden/buildwarden v0.7.0-dev.6.0.20261217222548-3f4b578ec7ca`.
- `.scratch/buildwarden/buildwarden/build-link-qemu` at `7910f74d437a`: against the
  trunk only `docs/development/bootstrap.md` (the mapping rows); nothing to run
  natively. Read: the qemu rows name "By construction (DRV-80)" and link the driver
  guide's "The build link".

`which -a warden warden-driver-qemu`: not found. `$TMPDIR` macOS's default (49
characters). No `qemu-system` process before any run (`ps -A -ww -o pid=,args= |
grep -c '[q]emu-system'` printed 0 each time).

## At bc01499c86f1 (the pushed head)

```
cd W; make test                      # exit 0
ok  .../cmd/warden-driver-qemu  0.195s
ok  .../internal/qemu           12.670s
ok  .../tools/build-link        0.127s
ok  .../tools/build-vm          (cached)
cd W; make build                     # exit 0
cd W; make assets                    # exit 0 (... cp tools/build-vm/output/link-channel dist/...link-channel)

cd W; make build-link                # make exit 2: "make: *** [build-link] Error 1" (the program exits 1)
build-link: evidence in W/dist/build-link-evidence/20261218T192610Z
# host: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
# qemu: QEMU emulator version 11.1.1
# build A's link 100.127.255.252/30; the host's listeners on ports 49815 (on the link) and 49818 (through the relay) of [127.0.0.1 10.0.0.27] [::1 fe80::1%lo0 ... utun7]
1 direct the relay answers : fail: not run (build A exited 127 with no probe result: see .../010-direct-build-A)
2 direct nothing else answers : fail: not run (build A exited 127 ...)
3 direct build A sees nothing build B wrote : fail: not run (build A exited 127 ...)
3 direct build 2 sees nothing of build 1, kept (--keep-vms) : fail: not run (build 1 (exit 127) or build 2 (exit 127) has no probe result ...)
4 direct each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
refuse WARDEN_QEMU_BUILD_VNC set : pass
refuse WARDEN_QEMU_BUILD_MONITOR set : pass
refuse --image with an nbd: backing at the host's listener : pass
refuse --image with a json: backing : pass
refuse --image with an external data file : pass
refuse --image over a running build's overlay : pass
refuse a host-path FROM with an external data file : pass
refuse --image with a host-path FROM : pass
refuse a host-path FROM that names no file : pass
# cached guest: Alpine Linux v3.21, kernel 6.12.3-0-virt
1 cached https fetch : pass
1 cached http fetch : pass
1 cached name : pass
1 cached control plane : pass
1 cached the ledger verifies and records both fetches, each its own channel (it records no name lookup or control-plane request) : pass
2 cached the guest has one network interface with a link : pass
2 cached the guest's devices are its disks, its seed, that NIC and the entropy source alone : pass
2 cached the guest mounts no host file system (9p, virtiofs) : pass
2 cached on the link only the relay answers ARP : fail: no ARP answer from the relay 100.127.255.253
2 cached on the link no IPv6 answers but the guest's own : pass
2 cached link <target> <port> : pass        (90 lines: relay tcp/22 8301 49425 udp/49425 icmp; build B guest and relay, host 10.0.0.27, 169.254.169.254, 1.1.1.1, 10.0.2.3, 10.0.2.2, router 10.0.0.1, each tcp/22 53 80 443 8300 8301 49425 udp/53 49425 icmp)
2 cached via relay host loopback 10.0.2.2:49818 : relay-side: http 502   (and the host's 10.0.0.27, 12 IPv6 link-local addresses, router 10.0.0.1:80, metadata 169.254.169.254:80: relay-side: http 502)
2 cached via relay build B claim port 10.0.2.2:<port> : pass
2 cached via relay build B relay 100.127.255.249:80/443/8300/8301 : pass
2 cached via relay build B guest 100.127.255.250:80 : pass
2 cached the host's listeners receive nothing, but on a relay-side address : pass
2 cached while both run, no socket file is in either work directory, and each QEMU alone holds its end of its pair : pass
3 cached build A sees nothing build B wrote before it started : pass
3 cached build 2 sees nothing of build 1, kept (--keep-vms) : pass
3 cached the cached image is unchanged (warden image verify) : pass
4 cached each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
(image and from-path: the same lines as cached, and)
2 image on the link only the relay answers ARP : fail: no ARP answer from the relay 100.127.255.253
3 image the image file and its base are unchanged : pass
4 image each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
2 from-path on the link only the relay answers ARP : fail: no ARP answer from the relay 100.127.255.253
3 from-path the image file and its base are unchanged : pass
4 from-path each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
totals: 324 pass, 54 relay-side, 4 not applicable, 7 fail
```

`010-direct-build-A/warden.log`:

```
/tmp/build.sh: line 7: chmod: not found
warden: build FAILED (exit code 127)
exit 127
```

Each refusal's log shows `exit 1` and its message, e.g. `[warden] ERROR:
WARDEN_QEMU_BUILD_VNC is set: a VNC display reaches into the build VM from the host,
which the build link does not allow`, and `[warden] driver qemu: build image
.../refuse/nbd.qcow2 (--image): "nbd://127.0.0.1:<port>/disk", the backing file of
...`; each `ps-refuse` after it shows no build QEMU.

Also at this head: `dist/warden doctor --driver qemu` (exit 0, ends `ok`) and
`dist/warden build --driver qemu --image ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
-o C/out/image2 --timeout 20m C/direct` (exit 0, `direct-boot build ok`, `warden:
build SUCCEEDED`), the image path that `image.go`'s change judges.

The evidence directories `W/dist/build-link-evidence/20261218T185128Z` (at
a49050e) and `20261218T192610Z` (at bc01499) are kept in the worktree.

## The ARP case, by hand

`C/arp/Containerfile`, `FROM alpine:3.21`, one `RUN` of `ip -br addr; ip route; ip
neigh; arping -c 3 -I eth0 100.127.255.253; ip neigh`:

```
W/dist/warden build --driver qemu -o C/out/arp --timeout 10m C/arp/Containerfile   # exit 0 (at a49050e)
eth0             UP             100.127.255.254/30 fe80::5054:ff:fe12:3456/64
default via 100.127.255.253 dev eth0 metric 1 onlink
100.127.255.253 dev eth0 lladdr 52:54:00:12:34:56 REACHABLE
ARPING 100.127.255.253 from 100.127.255.254 eth0
Unicast reply from 100.127.255.253 [52:54:00:12:34:56] 0.145ms
Unicast reply from 100.127.255.253 [52:54:00:12:34:56] 0.516ms
Unicast reply from 100.127.255.253 [52:54:00:12:34:56] 0.216ms
Received 3 response(s) (0 request(s), 0 broadcast(s))
```

The guest's own address is `fe80::5054:ff:fe12:3456`, i.e. MAC `52:54:00:12:34:56`,
the same as the relay's. The probe's result agrees: `"guest":{"ifaces":[{"name":
"eth0","mac":"52:54:00:12:34:56",...}],"relay_mac":"","arp":{},"foreign":[]}`.
`016-ps-both.log`: `-device virtio-net-pci,netdev=buildnet` and `-device
virtio-net-pci,netdev=relaynet`, no `mac=`. So the relay answers ARP and only the
relay does (nothing else answered arping or the sweep's foreign frame), but the case
as built cannot see it while both ends share a MAC. Whether the fix is distinct MACs
(driver) or the probe's own-frame filter (program) is the build's call.

## The direct case, by hand

A copy of the worktree (`C/byhand`, rsync of W at a49050e without `.git` and the
evidence) with one line of `tools/build-link/builds.go` changed, `chmod 0755
/tmp/build-link-probe 2>/dev/null || busybox chmod 0755 /tmp/build-link-probe`, and
`make build-link BUILD_LINK_OUT=C/byhand-ev` (make exit 2, program exit 1). Not
counted for the verdict; it shows what the direct cases give when the script runs:

```
# direct guest: linux, kernel 6.12.120-0-virt
1 direct https fetch : pass
1 direct http fetch : pass
1 direct name : pass
1 direct control plane : pass
1 direct the ledger verifies and records both fetches, each its own channel (it records no name lookup or control-plane request) : pass
2 direct the guest has one network interface with a link : pass
2 direct the guest's devices are its disks, its seed, that NIC and the entropy source alone : pass
2 direct the guest mounts no host file system (9p, virtiofs) : pass
2 direct on the link only the relay answers ARP : fail: no ARP answer from the relay 100.127.255.253
2 direct on the link no IPv6 answers but the guest's own : pass
2 direct link ... : pass                     (85 lines)
2 direct via relay ... : relay-side: http 502 (15 lines)
2 direct via relay build B claim port 10.0.2.2:49547 : pass
2 direct via relay build B relay/guest ... : pass (5 lines)
2 direct the host's listeners receive nothing, but on a relay-side address : pass
2 direct while both run, no socket file is in either work directory, and each QEMU alone holds its end of its pair : pass
3 direct build A sees nothing build B wrote before it started : pass
3 direct build 2 sees nothing of build 1, kept (--keep-vms) : pass
4 direct each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
fails in the whole run: only the four ARP lines (direct, cached, image, from-path); all refusals pass
```

## First run, at a49050ecb656

`make test` (exit 0), `make build` (exit 0), `make assets` (exit 0, `Build VM
initramfs: 3.2M`), then `make build-link` (make exit 2, program 1; evidence
`20261218T185128Z`): the same lines as at bc01499, with one more fail, `3 cached the
cached image is unchanged (warden image verify) : fail: warden image verify exits
1`. Its log (`053-image-verify.log`) has `qemu ok .../alpine_3_21.qcow2` and every
other image `ok`; the exit 1 came from four `missing` asset-hash records of
directories earlier sessions deleted (`.../extract-qemu/dist/build-vm-*` and
`.../cases-extract-qemu-macos-qemu/linked/dist/build-vm-*`): `[warden] ERROR: 4
cached layer(s) changed or missing`. warden dropped those records on that verify
(the cache was not cleared or edited by this session); every later `image verify`
exited 0, and the line passed in the by-hand run and at bc01499. Noted for the
program: it judges the cached image by the whole command's exit, so a stale record
of an unrelated directory fails it.

## The repository's validation (AGENTS.md, "How macos-qemu validates"), at a49050ecb656

`C` = `.scratch/c-qemu`. Contexts: `C/direct/build.sh` (writes and prints
`direct-boot build ok`), `C/cf/Containerfile` (`FROM alpine:3.21`, `COPY hello.txt`,
`RUN cat`, `wget` of `.../alpine/v3.21/releases/aarch64/latest-releases.yaml`),
`C/slow/build.sh` (prints `slow build started`, sleeps 600).

Case 1, host:

```
dist/warden doctor --driver qemu      # exit 0
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok
dist/warden driver list               # exit 0
qemu   W/dist/warden-driver-qemu  beside warden / shadows the driver linked into warden
dist/warden setup --driver qemu       # exit 0
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
```

Case 2, builds:

```
W/dist/warden build --driver qemu -o C/out/direct --timeout 15m C/direct       # exit 0
direct-boot build ok
W/dist/warden inspect C/out/direct    # exit 0: ENVIRONMENT vm-disk-chain/v1 payload verified; qemu linux/arm64;
  kernel build-vm-vmlinuz sha256:2d96f1894ff9; initrd build-vm-initramfs.cpio.gz sha256:37bc0825813c;
  All 7 signatures valid; All channels closed
C/out/direct/driver.json: name qemu, version dev, contract 1, path W/dist/warden-driver-qemu,
  found beside-warden, shadowed [{W/dist/warden, linked}]
W/dist/warden build --driver qemu -o C/out/cf --timeout 20m C/cf/Containerfile  # exit 0
hello from the COPY / --- / 4191 /tmp/rel.yaml
W/dist/warden inspect --verify-disks C/out/cf   # exit 0
  disk alpine_3_21.qcow2 197.5 MB sha256:ebaef97d702d local [ok]
  CONTEXT GET /hello.txt (20 bytes)
  GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  All 13 signatures valid; All channels closed
W/dist/warden image prepare --driver qemu ubuntu:24.04   # exit 0: Base image ready: ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
W/dist/warden build --driver qemu --image ~/Library/Caches/warden/images/ubuntu_24_04.qcow2 -o C/out/image --timeout 20m C/direct   # exit 0
direct-boot build ok
W/dist/warden image list              # exit 0: alpine_3_21 (linux), ubuntu_24_04 (linux), windows-arm64 (windows)
W/dist/warden image verify --driver qemu   # exit 0: 18 ok, nothing else
```

Case 3, ends (`C/end.sh <name> <action>` as in extract-qemu's evidence: start a slow
build, wait for `slow build started`, act, then the driver and the QEMUs naming the
work directory at +1..+3 s, and the temporary root):

```
3a int          warden exit 130; qemu before 6811 6833; after: driver gone, qemu none, temp root none; "warden: build interrupted"
3b term         warden exit 1;   qemu before 6893 6909; after: none; "warden: build terminated (SIGTERM)"
3c kill9warden  warden exit 137; qemu before 6969 6984; after: driver gone, qemu none, temp root none
3d kill9driver  warden exit 1;   qemu before 7044 7063; after: none
                Removing the build's QEMU, process 7063 / 7044; Removing .../T/warden-qemu-h483y03l-2097930409
                [warden] warning: the driver's teardown failed: driver defect: ... (the SIGKILL the case causes)
3e stopkill     driver stat 7128 7122 7128 T; warden exit 137; +1..+3 s: driver gone (SIGHUP to the orphaned
                group, as in earlier runs), qemu 7129 7149 remain, work dir remains
                W/dist/warden clean --driver qemu   # exit 0: Removing the build's QEMU 7149, 7129; Removing the work dir; Removed 5 resource(s).
                after: qemu none, temp root none; second clean # exit 0: Nothing to clean.
3e' stophold    holder 7256 in the driver's group (pgid 7222); driver 7222 T; warden exit 137; +1..+3 s: driver 7222 T,
                qemu 7223 7243; clean # exit 0: Removing the build's driver, process 7222; QEMU 7243, 7223; the work dir;
                Removed 5 resource(s). after: driver, qemu, temp root none; second clean # exit 0: Nothing to clean.
3f keep         build --keep-vms # exit 0: --keep-vms: left .../T/warden-qemu-jiu26jjm-1382128650; qemu none;
                clean # exit 0: Nothing to clean.; the kept directory remains (relay-initrd)
```

Case 4, the suite:

```
make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"   # exit 0, 11:20:03 to 11:21:59
ok static ... ; skip relay shapes, relay keys, ext (not listed)
ok lifecycle[linux]: probe, sequence, success, inputs, failure, stop, end of input, orphaned, kill, reap,
   diagnostics, two at once, keep, doctor; skip clean (not listed), shell (capabilities.shell false), exited
guest linux: pass
```

Afterwards no `driver-conformance-*` or `warden-qemu-*` in `$TMPDIR`.

Case 5, comparison with `C/linked/dist/warden` (`go -C W build -o C/linked/dist/warden
github.com/buildwarden/buildwarden/cmd/warden`, exit 0, W/dist's assets beside it, no
driver binary):

```
driver list: qemu (linked into warden) linked
doctor, setup, image list: linked and binary both exit 0; diff exit 0
direct build: both exit 0; diff: only the linked copy's two "hashing ... (first use or changed)" lines and the output path
image verify: both exit 0 (20 ok); diff exit 0
```

## Left behind

None started by this step. `warden clean --driver qemu`: `Nothing to clean.`; no
`qemu-system-*`, `warden`, driver, relay or `build-link` process; `$TMPDIR` holds no
`warden-qemu-*` (3f's kept directory deleted). `C` (`.scratch/c-qemu`, with the
by-hand copy) deleted. The worktree's `dist/build-link-evidence/` is kept, as the
repository asks. finch's VM untouched. The asset-hash cache now holds entries for
`C/linked/dist` and `C/byhand/dist`, deleted, so a later `warden image verify
--driver qemu` may report them `missing` (exit 1) once, as at the first run here.
