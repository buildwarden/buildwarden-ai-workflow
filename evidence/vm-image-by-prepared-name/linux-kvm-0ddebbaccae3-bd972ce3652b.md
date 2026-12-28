# vm-image-by-prepared-name: validate/linux-kvm at buildwarden 0ddebbaccae3, driver-qemu bd972ce3652b

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-28 06:40 to 07:22Z, on
`buildwarden-linux-kvm-tester1`: Ubuntu 24.04, Linux 6.8.0-155, x86-64, 2 vCPU, 8 GB, KVM, QEMU
8.2.2, Go 1.27.5.

Heads, each worktree detached and clean:
- buildwarden `0ddebbaccae3` (PR 222);
- buildwarden-driver-qemu `bd972ce3652b` (PR 9), whose kit pin is
  `v0.7.0-dev.10.0.20261228061344-0ddebbaccae3`, so its `make build` makes `dist/warden` at
  0ddebbac.

CI was green at both heads. What ran as root: only case 11's firmware step, `sudo unshare -m` to
mount an empty directory over `/usr/share/ovmf` and `/usr/share/OVMF` in a private mount namespace,
and inside it the build itself ran as jeff (`sudo -u jeff`). Nothing installed. Logs:
`.scratch/session-vip/logs`, build link `.scratch/session-vip/bl` (on the machine).

## Result: pass

### The driver's AGENTS.md cases at bd972ce, every one but 5 and 10

`make build` exit 0; `GOFLAGS=-count=1 make test` exit 0, 7 packages ok.

| Case | Seen |
|---|---|
| 1 host | doctor `ok`; driver list `qemu dev .../dist/warden-driver-qemu beside warden`; setup exit 0 |
| 2 builds | direct-boot `--script` SUCCEEDED, inspect 7 valid; `image prepare --driver qemu alpine:3.21` then `--image` on its file with a script that runs `warden-io fetch` and an HTTPS fetch: SUCCEEDED, `hello-copy`, `fetched-https`, `--verify-disks` 13 valid; the same in `ubuntu_24_04.qcow2`, 13 valid. `image list`, `image verify` exit 0; each driver.json names `dist/warden-driver-qemu`. `--dockerfile` and nothing named (a directory with a Dockerfile and a build.sh) each exit 1 with their errors, 0 QEMUs (sampled every 0.2 s), no output directory |
| 3 ends | SIGINT 130, SIGTERM 1, kill -9 warden (137), kill -9 driver (1, driver defect), STOP driver then kill warden, clean removes the 2 QEMUs and the work dir (5 resources), second clean 0; `--keep-vms` leaves its work dir, which clean keeps (removed by hand, as in the earlier rounds). After each: 0 QEMUs naming a work dir, 0 driver processes |
| 4 suite | `make driver-conformance DRIVER_CONFORMANCE_FLAGS=--guest linux`, both tiers: exit 0, `ok static: images by name (DRV-87)` among the static checks, guest linux pass; skips only ext, clean, shell, exited (not listed or false) |
| 6 build link | `make build-link`, no sudo, no other QEMU, 06:47 to 06:56Z: exit 0, 995 lines pass, 3 not applicable (case 4 `by construction`), 0 fail |
| 7 relay release | cache moved aside: first build `Downloading relay 1.0.0-dev.1`, second not; inspect passes on both; relay.log `started: mode vm`, `<claim token>` and no token; a local copy with `manifest` builds; a wrong `sha256:` refused in 0 s with 0 QEMUs; an empty initramfs ends in 4 s, `the relay VM stopped` with its console's lines. Cache put back: 3 entries |
| 8 relay size | default `-m 512 -smp 1`, 1024/2 `-m 1024 -smp 2`, both builds pass; 256 MiB and 33 CPUs refused with 0 QEMUs; `relay_cpus = 0` refused by doctor |
| 9 one file | no go on PATH: doctor ok; direct boot and `--image` alpine pass (7 and 13 valid), driver.json names the copy, its directory one file. Digests match `internal/qemu/guestfiles`: vmlinuz c45fdd18, initramfs bda507da (direct record), warden-io-linux f5e0ac97 (seed). The same with the junk files and a go.mod above. `image verify` exit 0, names no work dir. A plain `go build` is refused by doctor and by a build, `built without its guest files`, 0 QEMUs |
| 11 images by name | below |

### Case 11, with `XDG_CACHE_HOME` a new directory for each part

| Part | Seen |
|---|---|
| `warden.toml` `image = "ubuntu:24.04"` | first: `image: ubuntu:24.04 is not prepared on this machine; preparing it now`, `downloading https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-amd64.img`, SUCCEEDED in 68 s with `hello-copy`, `fetched-https`. Second: `already prepared`, 0 `downloading` lines, SUCCEEDED in 46 s. `inspect --verify-disks`: 13 valid on both |
| `alpine:3.21 --no-auto-prepare` | exit 1, `the image alpine:3.21 (--image) is not prepared on this machine, and --no-auto-prepare is set`, fix `run warden image prepare --driver qemu alpine:3.21, or drop --no-auto-prepare`; no output dir, cache unchanged. That command, as printed: exit 0, downloads `generic_alpine-3.21.0-x86_64-uefi-cloudinit-r0.qcow2`. The same build: `already prepared`, SUCCEEDED |
| `debian:bookworm` | `downloading https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-generic-amd64.qcow2`, SUCCEEDED in 78 s, both lines. The redirect: cloud.debian.org answers `302` to `https://chuangtzu.ftp.acc.umu.se/images/cloud/bookworm/latest/debian-12-generic-amd64.qcow2` (1 redirect, https to https, `curl -sSIL` at 07:10Z), so the https-only rule held and was crossed once. The mirror is chosen per request; another may answer another time |
| `ubuntu:22.04` | `downloading https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-amd64.img`, SUCCEEDED in 89 s, both lines |
| refusals | `--image ubuntu`: `not specific enough`, fix `name ubuntu:22.04 or ubuntu:24.04`. `ubuntu:24.4`: `not one the qemu driver prepares, and there is no such file`, fix lists the four names `or correct the path`. `--guest windows --image ubuntu:24.04`: `not one the qemu driver prepares for a windows guest, and there is no such file`. Each exit 1 in 0 s, 0 QEMUs, 0 downloads, no output dir; the cache listing unchanged |
| a file by path | `--image <cache>/warden/images/ubuntu_24_04.qcow2`: SUCCEEDED, 0 `image:` lines |
| `--auto-update` | current image: `looking for a newer one`, `ubuntu:24.04 is the newest`, SUCCEEDED. With `https_proxy=http://127.0.0.1:9`: exit 1, `could not look for a newer ubuntu:24.04 at https://cloud-images.ubuntu.com/...: curl: (7) Failed to connect to 127.0.0.1 port 9`, fix `drop --auto-update, or auto_update in [vm]`. The same build without `--auto-update`: see the note below |
| two first builds at once | alpine:3.21 in a fresh cache: one `downloading` line (build a), build b says `another build or image prepare is preparing alpine:3.21; waiting for it`; both SUCCEEDED; one image |
| tools out of reach, image not prepared | `qemu-img` off PATH (a directory of links to `/usr/bin` without it): exit 1 in 0 s, `qemu-img is not on PATH`, 0 QEMUs, 0 downloads, no image. Firmware hidden: exit 1 in 0 s, `no UEFI firmware for x86_64 found (looked for ...)`, fix `apt install ovmf`, 0 QEMUs, 0 downloads, no image; the host's own firmware files untouched (4 and 7) |

Notes on two parts, neither a finding against the item:
- The proxy part. The first run set the proxy for the whole build without `--auto-update`, and that
  build stopped too, but on the relay: warden fetches `relay-release.json` from GitHub on every
  build, image prepared or not (`cannot download relay-release.json ... proxyconnect tcp`). The image
  side said `already prepared` and fetched nothing. So the part was run again with GitHub's hosts in
  `NO_PROXY`: `--auto-update` stops as above, and without it the build SUCCEEDED in 44 s. The case's
  wording reads as if the prepared image builds offline; it does, but the relay check is not offline.
- The firmware part. The first run hid only `/usr/share/OVMF`, and the build passed, because the
  driver looks first at `/usr/share/ovmf/OVMF.fd` (Ubuntu's `ovmf` package has both). Run again with
  both directories hidden: refused, as above.

Not run:
- case 5, which is macos-qemu's;
- case 10 and the release file: PR 9 has no `release` label;
- case 11's last part (the old copy's refusal), which is macos-qemu's;
- Windows guests.

## End state

- No QEMU and no `/tmp/warden-qemu-*` left; the case's image caches removed.
- The machine's own image cache is as found (`alpine_3_21`, `ubuntu_24_04`); the relay cache is at
  its 3 entries; the Firecracker service is active and was not touched by this round.
- The worktrees are clean.
