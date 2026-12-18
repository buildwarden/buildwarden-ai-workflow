# build-link-qemu: validate/macos-qemu at buildwarden-driver-qemu 1790bca20772

Session `macbook.attended-20261218T202658Z` (attended), worker
`host:macos-qemu/macbook.attended-20261218T202658Z`, 2026-12-18 12:27 to 12:55 PST.
A rerun after the fail at `bc01499c86f1` (`macos-qemu-bc01499c86f1.md`), whose two
defects were the direct-boot initramfs's missing `chmod` (direct cases 1 to 3 never
ran) and the shared default MAC `52:54:00:12:34:56` that made the probe drop the
relay's ARP replies.

Mac, Apple silicon (arm64), macOS 27.2.1 (26B131), QEMU 11.1.1 from Homebrew
(`/opt/homebrew/bin/qemu-system-aarch64`). Images: the cached `alpine_3_21.qcow2`
(sha256 `ebaef97d702d123dd0a0cf4baf878d27ce02074529fcf01e5aa87bd866ba2848`, Alpine
Linux v3.21, kernel 6.12.3-0-virt); the program's `image.qcow2` (sha256
`2abbf10e3665...`) over `base.qcow2`, a copy of it (a chain of two); the direct-boot
assets from `make assets` (guest kernel 6.12.120-0-virt, initramfs sha256
`d5ef01db9244...`); `ubuntu_24_04.qcow2` for the repository's case 2.

Result: **pass**. Both defects are gone: every direct line runs and passes, and
`on the link only the relay answers ARP` passes in all four configurations
(direct, cached, image, from-path). `make build-link` exits 0: 432 pass, 60
relay-side, 4 not applicable, 0 fail. The repository's cases 1 to 5 pass.

## Worktrees and heads

- `.scratch/buildwarden/buildwarden-driver-qemu/build-link-qemu`, detached at
  `origin/feat/build-link-qemu` = `1790bca20772a1179c42e5575b76e8876bad3921`
  (`e3313cf` "Run build-link's probe on direct boot, and see the relay's ARP
  answers"; `1790bca` "Judge build-link's ARP sweep by the address answered"), clean.
  Kit pin `github.com/buildwarden/buildwarden v0.7.0-dev.6.0.20261217222548-3f4b578ec7ca`.
- `.scratch/buildwarden/buildwarden/build-link-qemu` at
  `7910f74d437a0dc588a45d27b8d6ba53bc3bf6bd`: against `origin/program/componentization`
  only `docs/development/bootstrap.md` (2 lines, the mapping rows); nothing to run.

Before: `pgrep -fl qemu-system` and `pgrep -fl warden` print nothing; `which -a
warden warden-driver-qemu`: not found; `$TMPDIR` 49 characters. finch's VM
(Virtualization.framework, pid 30725) ran throughout and was left running.

`W` = the driver worktree, `C` = `.scratch/c-qemu` (deleted at the end).

## Build

```
cd W; make test            # exit 0
ok  .../cmd/warden-driver-qemu   0.215s
ok  .../internal/qemu            (cached)
ok  .../tools/build-link         0.618s
ok  .../tools/build-vm           (cached)
cd W; make build           # exit 0
cd W; make assets          # exit 0 (... cp tools/build-vm/output/link-channel dist/build-vm-initramfs.cpio.gz.link-channel)
```

## Case 6 / the design's cases: make build-link

```
cd W; make build-link      # exit 0, 12:28:01 to 12:42:50
build-link: evidence in W/dist/build-link-evidence/20261218T202802Z
# host: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
# qemu: QEMU emulator version 11.1.1
# build A's link 100.127.255.252/30; the host's listeners on ports 50583 (on the link) and 50586 (through the relay) of [127.0.0.1 10.0.0.27] [::1 fe80::1%lo0 ... utun7]
# direct guest: linux, kernel 6.12.120-0-virt
1 direct https fetch : pass
1 direct http fetch : pass
1 direct name : pass
1 direct control plane : pass
1 direct the ledger verifies and records both fetches, each its own channel (it records no name lookup or control-plane request) : pass
2 direct the guest has one network interface with a link : pass
2 direct the guest's devices are its disks, its seed, that NIC and the entropy source alone : pass
2 direct the guest mounts no host file system (9p, virtiofs) : pass
2 direct on the link only the relay answers ARP : pass
2 direct on the link no IPv6 answers but the guest's own : pass
    IPv6 is off on eth0
2 direct via relay build B claim port 10.0.2.2:50587 : pass
2 direct via relay build B relay 100.127.255.249:80 / :443 / :8300 / :8301 : pass
2 direct via relay build B guest 100.127.255.250:80 : pass
2 direct the host's listeners receive nothing, but on a relay-side address : pass
2 direct while both run, no socket file is in either work directory, and each QEMU alone holds its end of its pair : pass
3 direct build A sees nothing build B wrote before it started : pass
3 direct build 2 sees nothing of build 1, kept (--keep-vms) : pass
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
1 cached https fetch / http fetch / name / control plane / the ledger verifies ... : pass (5 lines)
2 cached ... on the link only the relay answers ARP : pass
2 cached ... (every other case 2 line) : pass
3 cached build A sees nothing build B wrote before it started : pass
3 cached build 2 sees nothing of build 1, kept (--keep-vms) : pass
3 cached the cached image is unchanged (warden image verify) : pass
4 cached each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
# image guest: Alpine Linux v3.21, kernel 6.12.3-0-virt
(the same lines as cached, all pass, with)
2 image on the link only the relay answers ARP : pass
3 image the image file and its base are unchanged : pass
4 image each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
# from-path guest: Alpine Linux v3.21, kernel 6.12.3-0-virt
(the same lines as image, all pass, with)
2 from-path on the link only the relay answers ARP : pass
3 from-path the image file and its base are unchanged : pass
4 from-path each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
```

Verdict lines tallied from the output: 432 `pass`, 60 `relay-side` (the host's
loopback 10.0.2.2, LAN 10.0.0.27, IPv6 link-local addresses, router and metadata
through the relay, each `relay-side: http 502`, in each configuration), 4 `not
applicable`, 0 `fail` (`grep -c ': fail'` prints 0).

The ARP fix, in each build A's probe result (`warden.log` of 010-direct, 018-cached,
059-image, 067-from-path), identical in all four:
`"relay_mac":"52:54:00:12:34:56","arp":{"100.127.255.253":["52:54:00:12:34:56"]}`:
the relay's address answered, by one MAC, and no other swept address answered.
Both QEMUs still keep QEMU's default MAC (`011-ps-both.log`: `virtio-net-pci` with no
`mac=`), as the design's "Built, after macos-qemu's fail" says.

The chmod fix: `010-direct-build-A/warden.log` ends `exit 0` with the probe's result;
no `chmod: not found`.

The known side issue occurred and did not fail the line: `056-image-verify.log`
records `exit 1` for `warden image verify`, from five `missing` asset-hash records
of the previous session's deleted scratch (`.scratch/c-qemu/byhand-ev/images/image.qcow2`,
`.scratch/c-qemu/byhand/dist/build-vm-*`, `.scratch/c-qemu/linked/dist/build-vm-*`):
`[warden] ERROR: 5 cached layer(s) changed or missing`, while its own line reads
`qemu ok /Users/jeff/Library/Caches/warden/images/alpine_3_21.qcow2`; the program
now judges that line (design, "Built: case 3 judges the cached image by its own
line"), and `3 cached the cached image is unchanged (warden image verify) : pass`.
No rerun was needed. Every later `image verify` here exited 0.

The evidence directory `W/dist/build-link-evidence/20261218T202802Z` is kept in the
worktree.

## The repository's validation (AGENTS.md, "How macos-qemu validates"), at 1790bca20772

Contexts: `C/direct/build.sh` (writes and prints `direct-boot build ok`),
`C/cf/Containerfile` (`FROM alpine:3.21`, `COPY hello.txt`, `RUN cat`, `wget` of
`https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml`),
`C/slow/build.sh` (prints `slow build started`, sleeps 600).

Case 1, host:

```
W/dist/warden doctor --driver qemu      # exit 0
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok
W/dist/warden driver list               # exit 0
qemu            W/dist/warden-driver-qemu  beside warden
                  shadows the driver linked into warden
W/dist/warden setup --driver qemu       # exit 0
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
```

Case 2, builds:

```
W/dist/warden build --driver qemu -o C/out/direct --timeout 15m C/direct          # exit 0
direct-boot build ok
warden: build SUCCEEDED
W/dist/warden inspect C/out/direct       # exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:d5ef01db9244  local
  SIGNATURES: All 7 signatures valid; COMPLETENESS: All channels closed
C/out/direct/driver.json: name qemu, version dev, contract 1, path W/dist/warden-driver-qemu,
  found beside-warden, shadowed [{W/dist/warden, linked}]
W/dist/warden build --driver qemu -o C/out/cf --timeout 20m C/cf/Containerfile     # exit 0
hello from the COPY / --- / 4191 /tmp/rel.yaml
W/dist/warden inspect --verify-disks C/out/cf   # exit 0
  disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local  [ok]
  CONTEXT GET /hello.txt (20 bytes)
  GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: All 13 signatures valid; COMPLETENESS: All channels closed
W/dist/warden image prepare --driver qemu ubuntu:24.04   # exit 0
Base image ready: /Users/jeff/Library/Caches/warden/images/ubuntu_24_04.qcow2
W/dist/warden build --driver qemu --image ~/Library/Caches/warden/images/ubuntu_24_04.qcow2 -o C/out/image --timeout 20m C/direct   # exit 0
direct-boot build ok
W/dist/warden image list                 # exit 0
qemu    linux    .../alpine_3_21.qcow2
qemu    linux    .../ubuntu_24_04.qcow2
qemu    windows  .../windows-arm64.qcow2
W/dist/warden image verify --driver qemu # exit 0: 17 ok, nothing else
```

Case 3, ends (`C/end.sh <name> <action>`, as in extract-qemu's evidence: a slow build
in the background, wait for `slow build started`, act, then the driver and the QEMUs
naming the work directory at +1..+3 s, then `$TMPDIR/warden-qemu-*`):

```
3a int          kill -INT warden; warden exit 130; qemu before 26963 26997; +1..+3 s: driver gone, qemu none; temp root none
                Interrupted, cleaning up... / warden: build interrupted
3b term         kill -TERM warden; warden exit 1; qemu before 27064 27096; +1..+3 s: none; temp root none
                warden: build terminated (SIGTERM)
3c kill9warden  kill -9 warden; warden exit 137; qemu before 27165 27197; +1..+3 s: driver gone, qemu none; temp root none
3d kill9driver  kill -9 driver; warden exit 1; qemu before 27266 27300; +1..+3 s: qemu none; temp root none
                Removing the build's QEMU, process 27300 / 27266; Removing $TMPDIR/warden-qemu-3bmhyu6z-2416863839
                [warden] warning: the driver's teardown failed: driver defect: ... ended with neither stopped nor failed
                (warden's report of the SIGKILL the case causes, as in earlier runs)
3e stopkill     driver stat 27373 27367 27373 T; kill -9 warden; warden exit 137; +1..+3 s: driver gone (SIGHUP to the
                orphaned group, as in earlier runs), qemu 27374 27401 remain, work dir remains
                W/dist/warden clean --driver qemu   # exit 0
                Removing the build's QEMU, process 27401 / 27374; Removing $TMPDIR/warden-qemu-oflievi3-3037708889; Removed 5 resource(s).
                after: qemu none, temp root none; second clean # exit 0: Nothing to clean.
3e' stophold    holder 27541 (ppid 27477, pgid 27487 = the driver's) S; driver 27487 T; warden exit 137;
                +1..+3 s: driver 27487 T, qemu 27488 27520
                clean # exit 0: Removing the build's driver, process 27487 (W/dist/warden-driver-qemu); QEMU 27520, 27488;
                Removing $TMPDIR/warden-qemu-k7jphw7w-474721825; Removed 5 resource(s).
                after: driver, qemu, temp root none; second clean # exit 0: Nothing to clean.
3f keep         build --keep-vms C/direct # exit 0: --keep-vms: left $TMPDIR/warden-qemu-h07scw3c-2461608489; qemu none
                clean # exit 0: Nothing to clean.; the kept directory remains (then deleted by hand)
```

Case 4, the suite:

```
make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"   # exit 0, 12:45:46 to 12:47:42
ok static: listed key in another letter case, reap with config gone, probes, guests, unlisted commands,
   contract version, invalid request, reap of an unknown build, run with no start, image-list and doctor
skip static: relay shapes (no compatible entry), relay keys refused (lists none), ext with no request (not listed)
ok lifecycle[linux]: probe, sequence, success, inputs, failure, stop, end of input, orphaned, kill, reap,
   diagnostics, two at once, keep, doctor
skip lifecycle[linux]: clean (not listed), shell (capabilities.shell false), exited (capabilities.exited false)
guest linux: pass
```

No `FAIL` line; afterwards no `driver-conformance-*` or `warden-qemu-*` in `$TMPDIR`.

Case 5, comparison with `C/linked/dist/warden` (`go -C W build -o C/linked/dist/warden
github.com/buildwarden/buildwarden/cmd/warden`, exit 0; W/dist's assets, warden-io and
warden-relay beside it, no driver binary):

```
driver list: qemu  (linked into warden)  linked
doctor --driver qemu:  linked 0, binary 0; diff exit 0
setup --driver qemu:   linked 0, binary 0; diff exit 0
image list:            linked 0, binary 0; diff exit 0
direct build C/direct: linked 0, binary 0; diff: only the linked copy's two
  "hashing build-vm-vmlinuz / build-vm-initramfs.cpio.gz (first use or changed)" lines and the output path
image verify --driver qemu: linked 0, binary 0; diff exit 0 (19 ok)
```

The binary's refusals (VNC, monitor, backing chain) are shown by the `refuse` lines above.

## Left behind

None started by this step. `W/dist/warden clean --driver qemu`: `Nothing to clean.`;
`pgrep -fl 'qemu-system|warden|build-link|time.sleep'` prints nothing; `$TMPDIR` holds
no `warden-qemu-*` or `driver-conformance-*` (3f's kept directory deleted). `C`
(`.scratch/c-qemu`) deleted. The worktree's `dist/build-link-evidence/` is kept, as the
repository asks. finch's VM (pid 30725) untouched. The asset-hash cache now holds
entries for `C/linked/dist`, deleted, so a later `warden image verify --driver qemu`
may report them `missing` (exit 1) once, as here and at the earlier run.
