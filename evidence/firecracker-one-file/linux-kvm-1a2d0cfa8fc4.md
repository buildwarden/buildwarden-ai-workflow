# firecracker-one-file: validate/linux-kvm

- **Machine:** `linux-amd64-tester1` (host `buildwarden-linux-kvm-tester1`), Ubuntu 24.04 on
  x86-64, Linux 6.8.0-155-generic, KVM, Firecracker v1.18.0, 2 vCPUs, 8 GB.
- **Session:** `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-27 02:04 to 03:05 UTC.
- **Head:** buildwarden/buildwarden-driver-firecracker `feat/firecracker-one-file` at
  `1a2d0cfa8fc4915eae169d845a73af45ddac591b` (PR 6), the head the build and review marks
  name, unchanged at the end. Its kit pin is buildwarden `529d25b22543`.
- **Worktree:** clean and detached at the head. It was still clean after `make build`, so
  the kernel config now goes to `output/`, as the note says.
- **Build:**
  - `GOFLAGS=-count=1 make test`: exit 0, five packages ok, including
    `internal/firecracker/guestfiles` and `tools/firecracker-vm`.
  - `make build`: exit 0. It took 02:04:40 to 02:20:11 (15.5 min, 2 vCPUs) and compiled
    Linux 6.1.191 from cdn.kernel.org.
  - `dist/` holds only `warden` and `warden-driver-firecracker` (66.3 MB).
- **What ran as root:** each `setup`, `doctor` as root, `dist/build-link`, and the service
  restart at the end. Everything else ran as jeff.
- **Start state:**
  - `warden-firecracker.service` active, 16 slots, 64 `wfc` links.
  - firewalld inactive and disabled.
  - 0 firecracker processes.

Every case of AGENTS.md ran, 1 to 11.

## Results

1. **Setup and doctor.** `sudo dist/warden setup --driver firecracker --slots 2`: exit 0,
   "slots numbered 2 and up removed: 14", 8 `wfc` links left.
   - `doctor` ends `ok` both as root and as the user.
   - `driver list`: `firecracker dist/warden-driver-firecracker beside warden`.
2. **Builds.**
   - Direct boot: SUCCEEDED in 8 s, 7 valid.
   - Ubuntu 24.04 with COPY and HTTPS: SUCCEEDED in 29 s, with `hello-copy` and
     `fetched-https`. `inspect --verify-disks` found 13 valid, the disk `[ok]`.
   - `image prepare`, `image list` and `image verify`: each exit 0, every entry `ok`.
3. **Ends.**
   - SIGINT: exit 130.
   - SIGTERM: exit 1.
   - VMMs killed (`pkill -9 -x firecracker`): exit 1, "the relay VM stopped (firecracker
     signal: killed)".
   - `kill -9` warden: exit 137, and the driver tore down by itself.
   - `kill -9` driver: exit 1, and warden reaped.
   - After each of these: 0 firecracker, 0 driver, an empty work root.
   - **STOP the driver, then kill warden.** The stopped driver was gone at once, and both
     VMMs within 1 s. The work directory stayed.
     - `clean --driver firecracker` removed it: "Removed firecracker work dir ...",
       "Removed 3 resource(s)", the other two being an earlier killed build's leftovers.
     - A second clean printed "Nothing to clean.".
     - I repeated this twice at the head (`c3-stop-rep1`, `-rep2`), with the driver in
       state `Tl` before warden's kill. It also happened once at the merge base 05db28a
       (`c3-stop-repmb`), with the same outcome: the driver gone, 0 VMMs after 1 s, and
       `clean` removing the work dir (2 resources).
     - So the case's "clean kills the run process and the VMMs" had nothing left to kill.
       The cause is not this item, since the merge base behaves the same. The last round
       (firecracker-relay-vm at 2aad888, kit v0.7.0-dev.8) did see the stopped driver and
       2 VMMs alive, and clean removed 5.
     - Judged by its purpose (an abandoned build leaves nothing after `clean`), the case
       holds. Its wording may want the same correction `--keep-vms` got.
   - **`--keep-vms` on a direct build that finishes.**
     - The first try (`c3-keep`) left 1 firecracker and the work dir, and clean removed 2.
     - The repeat (`c3-keep2`) said "left the relay VM running ... (pid 2534780)". After
       the driver ended, `pgrep -x firecracker` gave `2534780` alone, and `relay.console`
       was in the work dir.
     - `clean --driver firecracker` gave "Killed 1 VMM(s) on firecracker slot 0", "Removed
       firecracker work dir", "Removed 2 resource(s)", then 0 firecracker and an empty work
       root.
     - The same misleading line as before is still printed: "left the build VM running on
       slot 0 (pid 2534786)", though that VMM has already ended.
4. **The suite.** `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--base-image
   ubuntu:24.04 --exit-script $S/exit.sh"`, with `exit.sh` being `reboot -f`: exit 0 in
   433 s.
   - 37 `ok`, `guest linux: pass`.
   - Skipped: ext (not listed) and shell (false).
5. **Comparison** against the linked copy at the pin 529d25b.
   - **The copy:** a buildwarden worktree at 529d25b, then `make build` and `make relay-vm
     ARCH=x86_64 NO_MODULES=1` (each exit 0), and the files of the case's names copied into
     its `dist/`.
   - **What was compared:** each warden's setup (`sudo ... --slots 2`), doctor, image
     list, image verify and a direct build, with paths, times, IDs and work dirs
     normalized.
   - **Every difference is one the case allows:**
     - setup's "slots numbered 2 and up removed: 0";
     - doctor's `guest files` line in place of `boot assets`, its `build link:` lines, the
       host firewall posture line and the final `ok`;
     - `image list` printing firecracker's line first;
     - `image verify`'s two extra kernel and initramfs lines.
   - Both direct builds SUCCEEDED, with the same output.
6. **The build link.** `make build-link` exit 0, then `sudo dist/build-link -out
   .scratch/session-fof/bl`: 02:41:55 to 02:48:27, exit 0.
   - 21 `pass`, 0 fail or not run.
   - Covered: 1 and 2 disk and direct, `2 upstream-allow`, 3 disk and direct, 4.1 to
     4.13 (4.13 is firewalld's trusted zone), and "end the host is left sound".
7. **The relay's release.** `~/.cache/warden/relay` was moved aside.
   - The first default direct build: `Downloading relay 1.0.0-dev.1`, SUCCEEDED in 9 s.
     The second did not download. Both had 7 valid.
   - `relay.log` has `relay 1.0.0-dev.1 started: mode vm` and `<claim token>` twice.
   - The token from `warden.claim_token=` in `relay.json` (64 characters, read while a
     build ran under `--tmpdir`) appears 0 times in `relay.log` and in the build's output.
     `relay.json` is mode 600, owned by jeff.
   - The clock: host `02:34:39.579Z` against the relay's `02:34:38.619Z`, 0.96 s.
   - The local release as `relay_source` with `relay_verify = "manifest"`: SUCCEEDED, 7
     valid.
   - A wrong `sha256:` was refused in 0 s, with at most 0 firecracker.
   - The original relay cache was put back, 3 entries.
8. **A relay VM that does not boot.** An empty `linux-vm_amd64_initramfs` ended the build
   in 2 s, exit 1.
   - The error: "the relay exited before it was claimed: the relay VM stopped (firecracker
     exit status 1): ... Cannot load initrd due to an invalid memory configuration ...; its
     console is in .../o8e/relay.log".
   - After it: 0 firecracker. The next default build had "starting relay on slot 0" and
     SUCCEEDED.
9. **The relay VM's size**, from `machine-config` in `relay.json`.
   - Default: `{vcpu_count: 1, mem_size_mib: 512}`, SUCCEEDED.
   - `relay_memory_mb = 1024`, `relay_cpus = 2`: `{2, 1024}`, SUCCEEDED.
   - 256 MiB and 33 CPUs: each refused with 0 firecracker started.
   - `relay_cpus = 0`: `doctor` exit 1, "below the floor of 1".
10. **Timing.** `time -p` of `warden build --driver firecracker --script build.sh` with a
    `build.sh` of `true`, on the same 2 slots. The merge base 05db28a worktree got `make
    build` (exit 0), then the head's three guest files under case 5's names in its `dist/`.
    `tools/firecracker-vm` differs only by `build-kernel.sh` writing its resolved config to
    `output/`, so it builds the same files. The merge base already runs the relay release,
    so no Go relay was needed.

    | | uncounted | run 1 | run 2 | run 3 | mean |
    |---|---|---|---|---|---|
    | merge base 05db28a | 7.48 s | 7.23 s | 7.20 s | 7.47 s | 7.30 s |
    | head 1a2d0cf | 7.68 s | 7.92 s | 7.79 s | 7.91 s | 7.87 s |

    The head is 0.57 s (7.8%) slower per build. The likely cost is writing the embedded
    42.7 MiB kernel and the initramfs into each build's work dir, mode 600, as case 7's
    listing shows.
11. **One file.**
    - **Setup:** the driver was copied alone into `<scratch>/fone/drv/`, and `warden` into
      `<scratch>/fone/wbin/`. `<scratch>` is this session's directory under
      `/tmp/claude-1000/`, with no `go.mod` or source tree above it.
    - **PATH:** the driver's directory first, then
      `/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin`. That has `firecracker` and no `go`.
    - **Doctor:** exit 0, with `ok guest files` and a final `ok`.
    - **The two builds:**
      - Direct: SUCCEEDED in 8 s, 7 valid.
      - Ubuntu 24.04: SUCCEEDED in 24 s, 13 valid.
      - Each `driver.json` names `<scratch>/fone/drv/warden-driver-firecracker`, and the
        directory holds that one file.
    - **The digests,** against `internal/firecracker/guestfiles/`:
      - `vmlinux` `679a866725ea929e...` is in both records;
      - `initramfs.cpio.gz` `7a7e4c80b164c899...` is in the direct one;
      - `warden-io` `623f58892659d7c2...` is in both seeds.
    - **Junk beside the driver, and a `go.mod` above it:**
      - Files containing `junk` beside the driver: `firecracker-vmlinux`,
        `firecracker-build-initramfs.cpio.gz`,
        `firecracker-build-initramfs.cpio.gz.link-channel` and `warden-io-linux-amd64`.
      - `<scratch>/fone/go.mod` declares buildwarden's module.
      - Both builds SUCCEEDED, with 7 and 13 valid and the same three digests. The junk was
        removed afterwards.
    - **`image verify --driver firecracker`:** exit 0, every entry `ok`, and no
      `warden-firecracker-` work dir named.
    - **A plain build:** `go build ./cmd/warden-driver-firecracker` exit 0, 14.0 MB, put
      first on `PATH`.
      - `doctor`: exit 1, with `FAIL guest files` "this warden-driver-firecracker was built
        without its guest files", "to fix: build it with 'make build' in
        buildwarden-driver-firecracker, which embeds them".
      - A build: exit 1 in 0 s with the same message and fix, and at most 0 firecracker.

## End state

- `sudo systemctl restart warden-firecracker.service` exited 0, leaving 64 `wfc` links (16
  slots), as found.
- `sudo dist/warden doctor --driver firecracker` ended `ok`, exit 0.
- firewalld is inactive and disabled.
- 0 firecracker processes, no work dirs. The relay cache is as found.
- The comparison worktrees stay as scratch: `buildwarden/pin-529d25b` and
  `buildwarden-driver-firecracker/fof-mergebase`.
- Logs are in `.scratch/session-fof/logs/`, and the build-link evidence in
  `.scratch/session-fof/bl/`.
