# round-qemu: validate/linux-kvm at buildwarden-driver-qemu ee809407b136 (PR 12)

Session `linux-amd64-tester1.attended-20261226T223641Z`, run unattended on the coordinator's request, 2027-01-01
16:13 to 16:46Z, on `buildwarden-linux-kvm-tester1`: Ubuntu 24.04 on x86-64, Linux 6.8.0-155, 2 vCPU, 8 GB, KVM,
QEMU 8.2.2, OVMF in /usr/share/ovmf and /usr/share/OVMF, go1.27.5, no `mtools` on `PATH`. The head is
`ee809407b136e1e5b11f062abfe3cc4931efd85d`, in a detached, clean worktree, still the branch's head at the end
(`git ls-remote`). No other `warden-driver-qemu` on `PATH`. Linux guests only, as AGENTS.md says.

- `GOFLAGS=-count=1 make test` exit 0, then `make build` exit 0.
- `dist/warden` is warden at the kit pin `v0.7.0-dev.11` (the module `go.mod` requires); its `--version` says `dev`,
  as `make build` stamps none. The released `warden` 0.7.0-dev.11 (the release's linux_amd64 archive, sha256
  `b8bc53a0…2ae3f8` as in its `checksums.txt`; `warden --version`: `warden version 0.7.0-dev.11`) also ran the
  release's file (case 9, last part).
- Relay `1.0.0-dev.2`: each of the 45 `relay.log`s of this round with a start line says `relay 1.0.0-dev.2 started:
  mode vm`. Each first download printed `Downloading relay 1.0.0-dev.2 from
  https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/` (cases 6, 9, 10).
- The release's file: the artifact `release` of the dry run 53152913540 at this head, as the coordinator named
  (`gh run download 53152913540 -n release -D release`, `chmod +x`). `warden-driver-qemu-linux-amd64` sha256
  `2b61fb6c…3d724c9f`.

What ran as root: only case 10's last part, `sudo unshare -m` to bind an empty directory over `/usr/share/ovmf` and
`/usr/share/OVMF` in a private mount namespace, then the build as jeff. Nothing on the host changed. Scripts and
logs: `.scratch/session-rqm` (on the machine).

## Result: pass

| Case | Result |
|---|---|
| 1 Host | `doctor --driver qemu` exit 0, ends `ok`; `driver list`: `qemu dev .../round-qemu/dist/warden-driver-qemu beside warden`; `setup --driver qemu`: `--driver qemu needs no host setup; prepare a base image with 'warden image prepare'`. |
| 2 Builds | Direct boot SUCCEEDED, 7 signatures valid. `image prepare --driver qemu alpine:3.21` → `.../images/alpine_3_21.qcow2`; the build on it SUCCEEDED (`hello-copy`, `fetched-https`), `inspect --verify-disks` 13 valid. The same with `ubuntu:24.04` (`ubuntu_24_04.qcow2`): SUCCEEDED, 13 valid. `image list` and `image verify` exit 0. Each `driver.json` names `.../round-qemu/dist/warden-driver-qemu`. `--dockerfile` refused (`... is a Containerfile, which builds only in a container ...`) and nothing named in a directory with a `Dockerfile` and `build.sh` refused (`nothing names what to build in vm:linux/amd64`), each with no QEMU started and no output directory. |
| 3 Ends | SIGINT exit 130; SIGTERM 1; `kill -9` warden: the driver stopped both QEMUs; `kill -9` of the driver: warden reaped both (exit 1, `driver defect: ... ended with neither stopped nor failed`); driver stopped and warden killed: `clean --driver qemu` removed both QEMUs and the work dir (`Removed 5 resource(s).`), the second removed none; `--keep-vms` exit 0, then `clean` left the kept directory (removed by hand after). After each, no `qemu-system-*` naming a work directory, and no `warden-qemu-*` but the kept one. |
| 4 The suite | `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"` exit 0 in 184 s: 38 `ok`, `guest linux: pass`; skips: ext (not listed), clean (not listed), shell and exited (capabilities false). |
| 5 The build link | `make build-link BUILD_LINK_OUT=$S/bl`, no other QEMU build running: exit 0, 995 `pass`, none fail. The host's public address 146.190.57.230 has its lines, carried and recorded: `2 direct via relay host, not a private address, so carried and recorded, 146.190.57.230:46841 : pass`, and the same for `cached` and `image`. |
| 6 The relay's release | With `~/.cache/warden/relay` moved aside: the first build `Downloading relay 1.0.0-dev.2 ...`, the second not; both inspect valid; `relay.log` `relay 1.0.0-dev.2 started: mode vm`, `<claim token>` twice. A local copy of the release with `relay_verify = "manifest"` builds; a wrong `sha256:` refused (`has SHA-256 6b330e53…, not the 0000…`) with no QEMU. The copy with an empty initramfs: exit 1 in 4 s, `the relay VM stopped (it powered off)` with the console's last lines (`No filesystem could mount root ...`) and `its console is in .../o7e/relay.log`. The cache was put back. |
| 7 The relay VM's size | From the relay QEMU's command line while a build ran: default `-m 512 -smp 1`; `relay_memory_mb = 1024`, `relay_cpus = 2`: `-m 1024 -smp 2`, and the build passes. 256 MiB refused (`below the floor of 512 MiB, which the relay release 1.0.0-dev.2 ... states`), 33 refused (`more than the 32 CPUs that the qemu driver gives a relay VM`), each with no QEMU; `relay_cpus = 0` fails `doctor` (`below the floor of 1`). |
| 8 One file | The driver and warden each copied alone, no `go` on `PATH`: `doctor` ok; direct boot (7 valid) and the prepared `alpine:3.21` (13 valid) pass; `driver.json` names the copy; the directory holds one file. Digests: `vmlinuz` `c45fdd18…` and `initramfs.cpio.gz` `088384fa…` in the direct record, `warden-io-linux` `ace6d6c2…` in the other's seed, those of `internal/qemu/guestfiles/`. With the four junk files and a `go.mod` declaring buildwarden above: both pass, the same digests. `image verify` exit 0, no work directory named. Plain `go build`: `doctor` and a build refused with `this warden-driver-qemu was built without its guest files` and `To fix: build it with 'make build' ...`; no QEMU. |
| 9 A release's file | `go tool driver-release check release/registry-entry-qemu-linux-amd64.json release/warden-driver-qemu-linux-amd64`: `ok, the digest, the platform and the statement; describe was run`. Alone as `warden-driver-qemu`: static tier exit 0. First on `PATH`, `dist/warden` elsewhere, no `go`: `doctor` ok; `image prepare --driver qemu alpine:3.21`; direct boot (7 valid) and the `--image` build (13 valid, `fetched-https`) pass. Again with the released `warden` 0.7.0-dev.11, the relay cache moved aside: `Downloading relay 1.0.0-dev.2`, both SUCCEEDED, inspect valid; the cache put back. |
| 10 Images by name | `XDG_CACHE_HOME` a new directory. `image = "ubuntu:24.04"` in `warden.toml`: the first downloads (`noble-server-cloudimg-amd64.img`) and passes, the second `already prepared`, nothing downloaded; `inspect --verify-disks` passes on both. `alpine:3.21 --no-auto-prepare` refused, nothing made; the fix run as printed (`warden image prepare --driver qemu alpine:3.21`); the build then passes. `debian:bookworm` and `ubuntu:22.04` build once each. `ubuntu` (`not specific enough`), `ubuntu:24.4` and `--guest windows` refused, no QEMU, no download. A file by path builds with no `image:` line. `--auto-update`: `ubuntu:24.04 is the newest`, builds; with `https_proxy=http://127.0.0.1:9` and `NO_PROXY=github.com,.githubusercontent.com` it stops (`could not look for a newer ubuntu:24.04 ...`), and without `--auto-update` it passes. Two first builds of `alpine:3.21` at once: one download, the other `waiting for it`, both pass. Not prepared, `qemu-img` off `PATH`: refused (`qemu-img is not on PATH`); the firmware hidden: refused (`no UEFI firmware for x86_64 found ...`); neither downloads. |

## The end

No QEMU and no `warden-qemu-*` left; the relay cache and the machine's image cache as found (case 10 used its own).
