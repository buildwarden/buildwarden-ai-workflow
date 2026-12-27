# explicit-build-input: validate/macos-qemu at driver-qemu 230d77fbd265, buildwarden 22f95f5b8d33

Session `macbook.attended-20261227T203409Z`, 2026-12-27 20:51 to 21:05Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max (18 CPUs), macOS 27.2.1, darwin/arm64. Worktrees detached and clean
at the pushed heads, which had not moved at the end: buildwarden-driver-qemu `230d77fbd265f14b5116c4dd3843ee05c6054583`
(PR 8) and buildwarden `22f95f5b8d33fe2429e4bcf396938223f26db017` (PR 219), which is the kit pin too. No sudo, no install.
QEMU from Homebrew with HVF; no other `warden-driver-qemu` on PATH; builds one at a time.

## Result: pass

Every case of AGENTS.md, "Tests", 10 included, and of the design's `macos-qemu` list; none left out.

1. **Host.** doctor ends `ok`; qemu `beside warden`; setup prints its one line.
2. **Builds**, each printing its `input:` line. Direct boot (7 signatures valid); alpine:3.21 and
   ubuntu:24.04 prepared and built on with `--script` and `--image` on the file `image prepare` prints,
   the script fetching a file of the context and an HTTPS page (disk `[ok]`, 13 valid each); image
   list and image verify exit 0; driver.json `beside-warden`. `--dockerfile`, and nothing named in a
   directory with a `Dockerfile` and a `build.sh`: exit 1, no QEMU, no output directory.
   **The old copy compiled into `warden`**: direct boot and the alpine build pass, the same refusals.
3. **Ends**, on the second run, below: SIGINT exit 130, SIGTERM 1, warden killed 137, driver killed 1,
   driver stopped and warden killed: `clean` removes the driver, both QEMUs and the directory, a
   second removes nothing; `--keep-vms` leaves its directory, which clean leaves too.
4. **The suite**, `--guest linux`: exit 0, 35 ok; skipped as not declared: ext, clean, shell, exited.
5. **Comparison** with the linked copy at the pin: doctor, setup, image verify and the direct build's
   output identical; image list differs by two vz rows, a vz binary being beside the pin's warden.
   The pin's VM files came from `make relay-vm` and `tools/build-vm/build-initramfs.sh`.
6. **`make build-link`**: exit 0, 306 s: 785 pass, 0 fail, 3 not applicable; `from-path` is gone.
7. **The relay's release**: `Downloading` in the first build only; no token in relay.log; `manifest`
   and the right `sha256:` build; a wrong one is refused with no QEMU; the empty initramfs ends in
   under 1 s.
8. **Size**: 512 MiB and 4 CPUs by default; 1024 and 2 when set; 32 CPUs builds; 256 MiB and 33 CPUs
   refused with no QEMU; 0 refused by doctor.
9. **One file**: every part as AGENTS.md has it. `make test-assets` exit 0.
10. **The release's file**, artifact `release` of dry run 52167560082, whose head is 230d77fbd265:
    `driver-release check` exit 0, `describe was run`; the static tier exit 0, 21 ok; installed alone,
    with no `go` on PATH, doctor `ok` and both builds pass (7 and 13 valid), driver.json naming that
    file, version `0.0.0-dryrun`. SHA-256
    7d09c6ab7d762aa10afe5248d040f69b4af6ca6fed037897c87e616bcbc016d2.

Case 3's first run is not counted: a directory kept by an earlier round's `--keep-vms` was still in
`$TMPDIR`, and the session's script took it for the build's own, so three checks looked at the wrong
one. The script now leaves out what was there before, and the whole case ran again.

```
build: exit 0 in 4s
help: exit 0 in 1s
conf: exit 0 in 8s
live: exit 0 in 17s
test: exit 0 in 57s
driver-container-build: exit 0 in 1s
driver-container-test: exit 0 in 58s
driver-qemu-build: exit 0 in 3s
driver-qemu-test: exit 0 in 4s
driver-container-test.log: ok 4, fail 0, cached 0
driver-qemu-test.log: ok 6, fail 0, cached 0
test.log: ok 39, fail 0, cached 0
test-assets 0
~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/explicit-build-input/dist:
total 113984
-rwxr-xr-x@ 1 jeff  staff  18901074 Dec 27 12:39 warden
-rwxr-xr-x@ 1 jeff  staff  39455186 Dec 27 12:39 warden-driver-qemu

~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/explicit-build-input/internal/qemu/guestfiles:
total 48632
-rw-r--r--@ 1 jeff  staff      533 Dec 27 12:34 embedded.go
-rw-r--r--@ 1 jeff  staff     1767 Dec 27 12:34 embedded_test.go
-rw-r--r--@ 1 jeff  staff     1467 Dec 27 12:34 guestfiles.go
-rw-r--r--@ 1 jeff  staff  3365181 Dec 27 12:39 initramfs.cpio.gz
-rw-r--r--@ 1 jeff  staff       22 Dec 27 12:39 link-channel
-rw-r--r--@ 1 jeff  staff      211 Dec 27 12:34 stub.go
-rw-r--r--@ 1 jeff  staff      421 Dec 27 12:34 stub_test.go
-rwxr-xr-x@ 1 jeff  staff  9695744 Dec 27 12:39 vmlinuz
-rwxr-xr-x@ 1 jeff  staff  5898402 Dec 27 12:39 warden-io-linux
-rwxr-xr-x@ 1 jeff  staff  5903872 Dec 27 12:39 warden-io-windows.exe
Sun Dec 27 20:51:06 UTC 2026
######## a
## 1
== doctor: exit 0 in 0s; qemu command lines seen: 0
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok
== list: exit 0 in 0s; qemu command lines seen: 0
qemu           ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/explicit-build-input/dist/warden-driver-qemu  beside warden
== setup: exit 0 in 0s; qemu command lines seen: 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
## 7
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 9s; qemu command lines seen: 2
== dl2: exit 0 in 7s; qemu command lines seen: 2
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
== dl1-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 908 B audited
  SIGNATURES: ✅ All 7 signatures valid
relay 1.0.0-dev.1 started: mode vm
claim token placeholder: 1
token=<claim token
== dl2-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 908 B audited
  SIGNATURES: ✅ All 7 signatures valid
relay 1.0.0-dev.1 started: mode vm
claim token placeholder: 1
token=<claim token
-m 4096 -m 512 -smp 4 
== local: exit 0 in 7s; qemu command lines seen: 2
== right: exit 0 in 7s; qemu command lines seen: 2
== wrong: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-qemu/ebi/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
== empty: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay exited before it was claimed: the relay VM stopped (QEMU exit status 1): qemu-system-aarch64: could not load initrd '$TMPDIR/warden-qemu-vbu7t67v-831913668/relay-initramfs'; its console is in ~/buildwarden-loop/.scratch/c-macos-qemu/ebi/out/empty/relay.log
## 8
== size: exit 0 in 7s; qemu command lines seen: 2
-m 1024 -m 4096 -smp 2 -smp 4 
sized build ok
== lowmem: exit 1 in 1s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/ebi/cfg/lowmem.toml [driver.qemu] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
== cpu33: exit 1 in 0s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/ebi/cfg/cpu33.toml [driver.qemu] relay_cpus: 33 is more than the 32 CPUs that the qemu driver gives a relay VM
  To fix: set it to 32 or less
== cpu32: exit 0 in 13s; qemu command lines seen: 2
-m 4096 -m 512 -smp 32 -smp 4 
sized build ok
== cpu0: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/ebi/cfg/cpu0.toml [driver.qemu] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
## 2
== w-direct: exit 0 in 1s; qemu command lines seen: 2
[warden] input: script cases/direct/build.sh (--script)
direct-boot build ok
== w-direct-i: exit 0 in 0s; qemu command lines seen: 0
  SIGNATURES: ✅ All 7 signatures valid
{
  "name": "qemu",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/explicit-build-input/dist/warden-driver-qemu",
  "sha256": "021f0e8547ecb0e1dd473ecf5a32191cd57f130688842f290ad1b3e3dae9d1f5",
  "found": "beside-warden",
  "shadowed": [
    {
      "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/explicit-build-input/dist/warden",
      "found": "linked"
    }
  ]
}
== w-prep: exit 0 in 0s; qemu command lines seen: 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Base image ready: ~/Library/Caches/warden/images/alpine_3_21.qcow2
== w-alpine: exit 0 in 15s; qemu command lines seen: 2
[warden] input: script cases/cf/build.sh in ~/Library/Caches/warden/images/alpine_3_21.qcow2 (--script, --image)
hello from the COPY
image build ok in Alpine Linux v3.21
== w-alpine-i: exit 0 in 0s; qemu command lines seen: 0
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local  [ok]
✅ CONTEXT GET /hello.txt (20 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: ✅ All 13 signatures valid
== prepu: exit 0 in 0s; qemu command lines seen: 0
Base image ready: ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
== w-ubuntu: exit 0 in 12s; qemu command lines seen: 2
[warden] input: script cases/cf/build.sh in ~/Library/Caches/warden/images/ubuntu_24_04.qcow2 (--script, --image)
hello from the COPY
image build ok in Ubuntu 24.04.5 LTS
== ubuntu-i: exit 0 in 0s; qemu command lines seen: 0
    disk     ubuntu_24_04.qcow2  588.0 MB  sha256:50e24e1fb79e  url https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-arm64.img  [ok]
  SIGNATURES: ✅ All 13 signatures valid
== ilist: exit 0 in 0s; qemu command lines seen: 0
qemu    linux    ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    linux    ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    windows  ~/Library/Caches/warden/images/windows-arm64.qcow2
== iver: exit 0 in 7s; qemu command lines seen: 0
## the old copy compiled into warden
== k-direct: exit 0 in 8s; qemu command lines seen: 2
[warden] input: script cases/direct/build.sh (--script)
direct-boot build ok
== k-direct-i: exit 0 in 0s; qemu command lines seen: 0
  SIGNATURES: ✅ All 7 signatures valid
{
  "name": "qemu",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden/explicit-build-input/dist/warden",
  "sha256": "477086a7c94c7799efa5c17dfbbca090988762744b42631b3d2fa0e303fddd8a",
  "found": "linked",
  "shadowed": []
}
== k-prep: exit 0 in 0s; qemu command lines seen: 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Base image ready: ~/Library/Caches/warden/images/alpine_3_21.qcow2
== k-alpine: exit 0 in 22s; qemu command lines seen: 2
[warden] input: script cases/cf/build.sh in ~/Library/Caches/warden/images/alpine_3_21.qcow2 (--script, --image)
hello from the COPY
image build ok in Alpine Linux v3.21
== k-alpine-i: exit 0 in 0s; qemu command lines seen: 0
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local  [ok]
✅ CONTEXT GET /hello.txt (20 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: ✅ All 13 signatures valid
## refusals
== w-df: exit 1 in 0s; qemu command lines seen: 0
== ../../w-none: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: cases/noinput/Dockerfile (--dockerfile) is a Containerfile, which builds only in a container, and this build runs in vm:linux/arm64 (the driver's first)
  To fix: use --guest container:linux and drop --driver, or name a script with --script or in [build.driver.qemu] of warden.toml
no output directory
[warden] ERROR: nothing names what to build in vm:linux/arm64
  To fix: name a script with --script, WARDEN_SCRIPT, or script in [build], [build.guest.linux] or [build.driver.qemu] of warden.toml; to build a Dockerfile, use --guest container:linux --dockerfile Dockerfile and drop --driver
no output directory
== k-df: exit 1 in 0s; qemu command lines seen: 0
== ../../k-none: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: cases/noinput/Dockerfile (--dockerfile) is a Containerfile, which builds only in a container, and this build runs in vm:linux/arm64 (the driver's first)
  To fix: use --guest container:linux and drop --driver, or name a script with --script or in [build.driver.qemu] of warden.toml
no output directory
[warden] ERROR: nothing names what to build in vm:linux/arm64
  To fix: name a script with --script, WARDEN_SCRIPT, or script in [build], [build.guest.linux] or [build.driver.qemu] of warden.toml; to build a Dockerfile, use --guest container:linux --dockerfile Dockerfile and drop --driver
no output directory
## 5
== cmp-w-list: exit 0 in 0s; qemu command lines seen: 0
qemu           ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/explicit-build-input/dist/warden-driver-qemu  beside warden
== cmp-w-doctor: exit 0 in 0s; qemu command lines seen: 0
== cmp-w-setup: exit 0 in 0s; qemu command lines seen: 0
== cmp-w-ilist: exit 0 in 0s; qemu command lines seen: 0
== cmp-w-iver: exit 0 in 6s; qemu command lines seen: 0
== cmp-w-direct: exit 0 in 1s; qemu command lines seen: 2
== cmp-k-list: exit 0 in 0s; qemu command lines seen: 0
qemu           (linked into warden)                                                                                             linked
== cmp-k-doctor: exit 0 in 0s; qemu command lines seen: 0
== cmp-k-setup: exit 0 in 0s; qemu command lines seen: 0
== cmp-k-ilist: exit 0 in 0s; qemu command lines seen: 0
== cmp-k-iver: exit 0 in 6s; qemu command lines seen: 0
== cmp-k-direct: exit 0 in 9s; qemu command lines seen: 2
--- diff doctor
--- diff setup
--- diff ilist
0a1,2
> vz      macos    ~/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
> vz      macos    ~/.cache/warden/images/macos-a139c218a2010753  older   UniversalMac_27.2_26B123_Restore.ipsw
--- diff iver
--- diff direct
Sun Dec 27 20:53:25 UTC 2026
######## ends
== int: warden 60124 driver 60132 work dir warden-qemu-guo24rlw-4207014661 qemu before 60133 60136 
   warden exit 130
   +3 s: driver | qemu | temp warden-qemu-kbwtfc7j-656871907 
warden: build interrupted
== term: warden 60169 driver 60177 work dir warden-qemu-kbwtfc7j-656871907 qemu before 
   warden exit 1
   +3 s: driver | qemu | temp warden-qemu-kbwtfc7j-656871907 
warden: build terminated (SIGTERM)
== kill9warden: warden 60212 driver 60220 work dir warden-qemu-1163ngee-1165289170 qemu before 60221 60224 
   warden exit 137
   +3 s: driver | qemu | temp warden-qemu-kbwtfc7j-656871907 
== kill9driver: warden 60266 driver 60274 work dir warden-qemu-8wc71uxv-3200176200 qemu before 60275 60278 
   warden exit 1
   +3 s: driver | qemu | temp warden-qemu-kbwtfc7j-656871907 
Removing the build's QEMU, process 60275 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-8wc71uxv-3200176200
warden: build FAILED
[warden] ERROR: build failed: lost the connection to the relay
== stophold: warden 60310 driver 60318 work dir warden-qemu-kbwtfc7j-656871907 qemu before 
   driver group 60318, holder 60341 in group 60318
   warden exit 137
   +3 s: driver 60318 TN  | qemu | temp warden-qemu-kbwtfc7j-656871907 warden-qemu-w6m8d2jz-323717400 
   clean 1 exit 0
Removing the build's driver, process 60318 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/explicit-build-input/dist/warden-driver-qemu)
Removing the build's QEMU, process 60322 (/opt/homebrew/bin/qemu-system-aarch64)
Removing the build's QEMU, process 60319 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-w6m8d2jz-323717400
Removed 6 resource(s).
   clean 2 exit 0
Nothing to clean.
   after clean: driver | qemu | temp warden-qemu-kbwtfc7j-656871907 
== keep: warden exit 0
[warden] --keep-vms: left $TMPDIR/warden-qemu-u2h1gtgj-2286854504
   after: driver | qemu 60409 | temp warden-qemu-kbwtfc7j-656871907 warden-qemu-u2h1gtgj-2286854504 
   clean exit 0: Nothing to clean.
   after clean: driver | qemu 60425 | temp warden-qemu-kbwtfc7j-656871907 warden-qemu-u2h1gtgj-2286854504 
ls: $TMPDIR/warden-qemu-kbwtfc7j-656871907
warden-qemu-u2h1gtgj-2286854504: No such file or directory
   kept: 
Sun Dec 27 20:53:49 UTC 2026
######## onefile
source tree above: none listed before this line
guest files: 
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  vmlinuz
7505fdeee9f471b45f83a72e1475a6baa1c8b1ea26ab269162268722824723ae  initramfs.cpio.gz
7924c6234c601da2caa6471762311546b6cfdb7285be82daff37de8d03f0ab5b  warden-io-linux
021f0e8547ecb0e1dd473ecf5a32191cd57f130688842f290ad1b3e3dae9d1f5  <scratch>/qone.z7HZ/d/warden-driver-qemu
doctor 0: ok
## 9a
go on PATH: none; driver: <scratch>/qone.z7HZ/d/warden-driver-qemu
== direct1: exit 0 in 1s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:7505fdeee9f4  local
  "path": "<scratch>/qone.z7HZ/d/warden-driver-qemu",  "sha256": "021f0e8547ecb0e1dd473ecf5a32191cd57f130688842f290ad1b3e3dae9d1f5",  "found": "PATH",      "path": "<scratch>/qone.z7HZ/w/warden",      "found": "linked"
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
7505fdeee9f471b45f83a72e1475a6baa1c8b1ea26ab269162268722824723ae  build-vm-initramfs.cpio.gz
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  build-vm-vmlinuz
== from1: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "<scratch>/qone.z7HZ/d/warden-driver-qemu",  "sha256": "021f0e8547ecb0e1dd473ecf5a32191cd57f130688842f290ad1b3e3dae9d1f5",  "found": "PATH",      "path": "<scratch>/qone.z7HZ/w/warden",      "found": "linked"
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso 
   seed seed.iso
   seed seed.iso
7924c6234c601da2caa6471762311546b6cfdb7285be82daff37de8d03f0ab5b  x-from1/warden-io
driver dir: warden-driver-qemu 
## 9b
<scratch>/qone.z7HZ/junk:
d
go.mod

<scratch>/qone.z7HZ/junk/d:
build-vm-initramfs.cpio.gz
build-vm-initramfs.cpio.gz.link-channel
build-vm-vmlinuz
warden-driver-qemu
warden-io-linux-arm64
go on PATH: none; driver: <scratch>/qone.z7HZ/junk/d/warden-driver-qemu
== junk-direct: exit 0 in 2s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:7505fdeee9f4  local
  "path": "<scratch>/qone.z7HZ/junk/d/warden-driver-qemu",  "sha256": "021f0e8547ecb0e1dd473ecf5a32191cd57f130688842f290ad1b3e3dae9d1f5",  "found": "PATH",      "path": "<scratch>/qone.z7HZ/w/warden",      "found": "linked"
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
== junk-from: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "<scratch>/qone.z7HZ/junk/d/warden-driver-qemu",  "sha256": "021f0e8547ecb0e1dd473ecf5a32191cd57f130688842f290ad1b3e3dae9d1f5",  "found": "PATH",      "path": "<scratch>/qone.z7HZ/w/warden",      "found": "linked"
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso 
   seed seed.iso
   seed seed.iso
7924c6234c601da2caa6471762311546b6cfdb7285be82daff37de8d03f0ab5b  x-junk-from/warden-io
## 9c
PATH has no driver here: exit 0
image verify 0; lines naming a work directory: 0
[warden] hashing alpine_3_21.qcow2 (197.5 MiB)...
[warden] hashing windows-arm64-20261120T160921Z-vars.fd (64.0 MiB)...
[warden] hashing windows-arm64-20261120T160921Z.qcow2 (2.2 GiB)...
[warden] hashing windows-arm64-20261120T224235Z-vars.fd (64.0 MiB)...
[warden] hashing windows-arm64-20261120T224235Z.qcow2 (1.9 GiB)...
[warden] hashing ubuntu_24_04.qcow2 (588.0 MiB)...
[warden] hashing windows-arm64-vars.fd (64.0 MiB)...
[warden] hashing windows-arm64.qcow2 (11.9 GiB)...
[warden] hashing initramfs.cpio.gz (3.2 MiB)...
[warden] hashing vmlinuz (9.2 MiB)...
[warden] hashing initramfs.cpio.gz (3.2 MiB)...
[warden] hashing vmlinuz (9.2 MiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing build-vm-initramfs.cpio.gz (3.2 MiB)...
[warden] hashing build-vm-vmlinuz (9.2 MiB)...
[warden] hashing initramfs.cpio.gz (3.2 MiB)...
[warden] hashing vmlinuz (9.2 MiB)...
qemu    ok       ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T160921Z-vars.fd
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T160921Z.qcow2
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T224235Z-vars.fd
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T224235Z.qcow2
qemu    ok       ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    ok       ~/Library/Caches/warden/images/windows-arm64-vars.fd
qemu    ok       ~/Library/Caches/warden/images/windows-arm64.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-release/tools/build-vm/output/initramfs.cpio.gz
qemu    ok       ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-release/tools/relay-vm/output/vmlinuz
qemu    ok       ~/buildwarden-loop/.scratch/buildwarden/buildwarden/explicit-build-input/tools/build-vm/output/initramfs.cpio.gz
qemu    ok       ~/buildwarden-loop/.scratch/buildwarden/buildwarden/explicit-build-input/tools/relay-vm/output/vmlinuz
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/drl/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/drl2/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/bl2/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/blt/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/cases/extract-qemu/linked/dist/build-vm-initramfs.cpio.gz
qemu    ok       ~/buildwarden-loop/.scratch/cases/extract-qemu/linked/dist/build-vm-vmlinuz
qemu    ok       ~/src/buildwarden-native/tools/build-vm/output/initramfs.cpio.gz
qemu    ok       ~/src/buildwarden-native/tools/relay-vm/output/vmlinuz
## 9d
plain go build 0
doctor 1
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: not found
[warden] driver qemu: this warden-driver-qemu was built without its guest files
[warden] ERROR: this warden-driver-qemu was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-qemu, which embeds them
build direct 1
[warden] ERROR: this warden-driver-qemu was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-qemu, which embeds them
build cf 1
[warden] ERROR: this warden-driver-qemu was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-qemu, which embeds them
qemu processes seen: 0
work dirs left: warden-qemu-kbwtfc7j-656871907 warden-qemu-u2h1gtgj-2286854504 
copies in <scratch>/qone.z7HZ
Sun Dec 27 20:54:34 UTC 2026
conformance 0
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[linux]: exited (DRV-48): capabilities.exited is false
guest linux: pass
guest windows: not selected
ok 35
Sun Dec 27 20:54:49 UTC 2026
build-link 0 in 306s
   3 not applicable
 785 pass
### net before 20:51:06Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 20:59:55Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
Sun Dec 27 20:59:55 UTC 2026
```

Case 3, second run:

```
there before: warden-qemu-kbwtfc7j-656871907 warden-qemu-u2h1gtgj-2286854504 
== int: warden 62287 driver 62295 work dir warden-qemu-lhqk3b9y-1387745917 qemu before 62296 62299 
   warden exit 130
   +3 s: driver | qemu | temp 
warden: build interrupted
== term: warden 62334 driver 62342 work dir warden-qemu-llxgd3ea-49475357 qemu before 62343 62346 
   warden exit 1
   +3 s: driver | qemu | temp 
warden: build terminated (SIGTERM)
== kill9warden: warden 62386 driver 62394 work dir warden-qemu-yd06ngy4-1918363444 qemu before 62395 62398 
   warden exit 137
   +3 s: driver | qemu | temp 
== kill9driver: warden 62433 driver 62441 work dir warden-qemu-5wtxfkl1-2006254123 qemu before 62442 62445 
   warden exit 1
   +3 s: driver | qemu | temp 
Removing the build's QEMU, process 62442 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-5wtxfkl1-2006254123
warden: build FAILED
[warden] ERROR: build failed: lost the connection to the relay
== stophold: warden 62482 driver 62490 work dir warden-qemu-eoy35g27-903121512 qemu before 62491 62499 
   driver group 62490, holder 62518 in group 62490
   warden exit 137
   +3 s: driver 62490 TN  | qemu 62491 62499 | temp warden-qemu-eoy35g27-903121512 
   clean 1 exit 0
Removing the build's driver, process 62490 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/explicit-build-input/dist/warden-driver-qemu)
Removing the build's QEMU, process 62499 (/opt/homebrew/bin/qemu-system-aarch64)
Removing the build's QEMU, process 62491 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-eoy35g27-903121512
Removed 6 resource(s).
   clean 2 exit 0
Nothing to clean.
   after clean: driver | qemu | temp 
== keep: warden exit 0
[warden] --keep-vms: left $TMPDIR/warden-qemu-t4uk4u58-3312742022
   after: driver | qemu | temp warden-qemu-t4uk4u58-3312742022 
   clean exit 0: Nothing to clean.
   after clean: driver | qemu | temp warden-qemu-t4uk4u58-3312742022 
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
```

Case 10:

```
total 237832
-rw-r--r--@ 1 jeff  staff       591 Dec 27 12:52 registry-entry-qemu-darwin-arm64.json
-rw-r--r--@ 1 jeff  staff       588 Dec 27 12:52 registry-entry-qemu-linux-amd64.json
-rw-r--r--@ 1 jeff  staff       589 Dec 27 12:52 registry-entry-qemu-linux-arm64.json
-rw-r--r--@ 1 jeff  staff    109624 Dec 27 12:52 third-party-licenses.txt
-rwxr-xr-x@ 1 jeff  staff  39471810 Dec 27 12:52 warden-driver-qemu-darwin-arm64
-rwxr-xr-x@ 1 jeff  staff  43359314 Dec 27 12:52 warden-driver-qemu-linux-amd64
-rwxr-xr-x@ 1 jeff  staff  38812330 Dec 27 12:52 warden-driver-qemu-linux-arm64
7d09c6ab7d762aa10afe5248d040f69b4af6ca6fed037897c87e616bcbc016d2  release/warden-driver-qemu-darwin-arm64
com.apple.provenance
Executable=~/buildwarden-loop/.scratch/c-macos-qemu/ebi/release/warden-driver-qemu-darwin-arm64
Identifier=a.out
Format=Mach-O thin (arm64)
CodeDirectory v=20400 size=306078 flags=0x20002(adhoc,linker-signed) hashes=9562+0 location=embedded
## check
~/buildwarden-loop/.scratch/c-macos-qemu/ebi/release/registry-entry-qemu-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
check exit 0
## static tier
static 0: ok 21
skip static: ext with no request (DRV-34): ext is not listed
go on PATH: none; driver <scratch>/qten.iVlB/d/warden-driver-qemu
doctor 0: ok
qemu           <scratch>/qten.iVlB/d/warden-driver-qemu  PATH
prepare 0
Base image ready: ~/Library/Caches/warden/images/alpine_3_21.qcow2
== ten-direct: exit 0 in 1s; direct-boot build ok warden: build SUCCEEDED (output: out/ten-direct) 
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
  "version": "0.0.0-dryrun",  "path": "<scratch>/qten.iVlB/d/warden-driver-qemu",  "sha256": "7d09c6ab7d762aa10afe5248d040f69b4af6ca6fed037897c87e616bcbc016d2",      "path": "<scratch>/qten.iVlB/w/warden",
== ten-from: exit 0 in 14s; image build ok in Alpine Linux v3.21 warden: build SUCCEEDED (output: out/ten-from) 
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
  "version": "0.0.0-dryrun",  "path": "<scratch>/qten.iVlB/d/warden-driver-qemu",  "sha256": "7d09c6ab7d762aa10afe5248d040f69b4af6ca6fed037897c87e616bcbc016d2",      "path": "<scratch>/qten.iVlB/w/warden",
driver dir: warden-driver-qemu
work dirs left: warden-qemu-kbwtfc7j-656871907 warden-qemu-u2h1gtgj-2286854504 
copies in <scratch>/qten.iVlB
```
