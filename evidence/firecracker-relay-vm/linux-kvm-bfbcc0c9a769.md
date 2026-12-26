# firecracker-relay-vm: validate/linux-kvm at buildwarden-driver-firecracker bfbcc0c9a769

Machine linux-amd64-tester1 (host `buildwarden-linux-kvm-tester1`, DigitalOcean
Droplet, 2 vCPU Intel Cascade Lake, 8 GB, Ubuntu 24.04, Linux 6.8.0-155-generic, KVM,
Firecracker v1.18.0 at `/usr/local/bin/firecracker`). Session
`linux-amd64-tester1.attended-20261226T181426Z`, worker
`host:linux-kvm/linux-amd64-tester1.attended-20261226T181426Z`, 2026-12-26, 18:14 to 19:24
UTC. The coordinator asked for the run, for the item's thread; Jeff was not at the
machine. sudo was used under Jeff's standing word for this machine (2026-12-22).

Verdict: **pass**. Cases 1 to 10 of AGENTS.md all pass, case 3 by its wording at bfbcc0c.

## Heads

- **Every case ran at 2aad888d71f34e1e6a924e69c230deabe1427dc5** (PR 4, draft). The
  worktree is `.scratch/buildwarden/buildwarden-driver-firecracker/firecracker-relay-vm`,
  detached and clean, apart from `tools/firecracker-vm/kernel.config`, which `make assets`
  rewrote and which was checked out again at the end.
- **The step is marked at bfbcc0c9a76918f15a733f2165b8b011348bdb65.**
  - The item's thread pushed it, by way of 2c49e7e, after this round reported the
    `--keep-vms` finding (below).
  - `git diff --stat 2aad888 bfbcc0c` changes only `AGENTS.md` (14 lines) and
    `docs/driver.md` (11 lines).
  - The profile at bfbcc0c lists both under `native.unaffected.linux-kvm` (`[docs/, ...,
    AGENTS.md, ...]`), so the 2aad888 results stand.
  - Case 3 is judged against bfbcc0c's corrected wording. `origin/feat/firecracker-relay-vm`
    was at bfbcc0c when the step was marked.
- Kit pin `github.com/buildwarden/buildwarden v0.7.0-dev.8` (6835c2b).

## Set-up

- Loop at `origin/main` 03e0830, then `make build`. `wf gate` exit 0.
- Before the round:
  - `warden-firecracker.service` was active, running `/usr/local/libexec/buildwarden/warden
    setup --driver firecracker --slots 16`: 64 `wfc*` links.
  - firewalld was installed, inactive and disabled; ufw was active.
  - No firecracker process and no `/tmp/warden-firecracker-*`.
- `GOFLAGS=-count=1 make test` passed: 4 packages ok. `make build` and `make assets` (the
  6.1.191 kernel and the build initramfs) both exited 0.
- Run as root: `setup`, doctor as root, `sudo dist/build-link`, the service restart, and the
  `kill` of a stopped process's parent where noted. Everything else ran as jeff.
- Scratch: `.scratch/session-fcr`, with the logs in `logs/` and the build-link evidence in
  `bl/`. Not pushed.

## Results

1. **Setup and doctor.**
   - `sudo dist/warden setup --driver firecracker --slots 2`: exit 0, `slots numbered 2
     and up removed: 14`, leaving 8 `wfc*` links (2 slots).
   - `doctor --driver firecracker`: exit 0, ending `ok`, both as root and as jeff.
   - `driver list`: `firecracker .../dist/warden-driver-firecracker beside warden`.
   - **pass**
2. **Builds.**
   - Direct boot: SUCCEEDED in 8 s; inspect 7 valid, channels closed.
   - `FROM ubuntu:24.04` with `COPY hello.txt` and `curl https://example.com/`: SUCCEEDED
     in 58 s, with `hello-copy` and `fetched-https` in the output. `inspect --verify-disks`:
     `ubuntu_24_04-8b30889c4dd7.raw 3.5 GB ... [ok]`, 13 valid.
   - `image prepare --driver firecracker`: `Base image ready:
     ~/.cache/warden/firecracker/images/ubuntu_24_04-8b30889c4dd7.raw`.
   - `image list` lists it. `image verify` exit 0, with 3 entries `ok`: the image,
     `firecracker-build-initramfs.cpio.gz` and `firecracker-vmlinux`.
   - **pass**
3. **Ends**, on a 90-second direct-boot build, each with 2 firecracker processes and one
   `/tmp/warden-firecracker-*` before the end.
   - SIGINT: exit 130. SIGTERM: exit 1.
   - VMMs killed (`pkill -9 -x firecracker`): exit 1, `the relay exited: the relay VM stopped
     (firecracker signal: killed)`.
   - warden `kill -9`: 137, and the driver tore down by itself.
   - Driver `kill -9`: exit 1, `driver defect: ...`, and warden reaped.
   - Driver `kill -STOP` and warden `kill -9`: the driver and 2 VMMs were alive and the work
     directory was there. `clean --driver firecracker` gave `Removed firecracker work dir:
     ...`, `Removed 5 resource(s)`; a second clean gave `Nothing to clean.`.
   - After each of these: 0 firecracker, 0 driver, 0 work directories.
   - **`--keep-vms`, on a build whose script finishes** (2aad888, checked against
     bfbcc0c's wording):
     - warden printed `left VMs running on slot 0 (relay 2224138, build 2224144)`.
     - Once it had ended, `pgrep -ax firecracker` listed only `2224138 ... --config-file
       .../relay.json`, the relay.
     - The work directory still held `relay.console` (with `relay.json`, `build.console`,
       `build.json`).
     - `clean --driver firecracker`: `Removed firecracker work dir: ...`, `Removed 2
       resource(s)`, after which there were 0 firecracker processes and 0 directories.
     - The build VM's console ends `done`, then `Kernel panic - not syncing: Attempted to
       kill init! exitcode=0x00000000` (Comm: warden-io), `Rebooting in 1 seconds..`, and
       `Firecracker exiting successfully. exit_code=0`.
     - A `FROM ubuntu:24.04` build kept the same way also left the relay alone.
     - The merge base 2f33fcd, with its Go relay, behaved the same:
       `logs/c3-keep-mergebase-build.console`.
   - **pass**
   - Recorded, as asked: warden prints `--keep-vms: left the build VM running on slot 0 (pid
     N)` when that VM has already ended or is about to. The line predates this change, at
     2f33fcd too. The item's thread is filing it as an idea.
   - At 2aad888 the case expected `pgrep` to list two, and this round reported that as a
     failing check. The item's thread corrected the wording (2c49e7e, then bfbcc0c).
4. **The suite.** `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--base-image
   ubuntu:24.04 --exit-script $S/exit.sh"`, where `exit.sh` is `reboot -f`, both tiers:
   - exit 0, 36 `ok`, `guest linux: pass`
   - skips: `ext` is not listed, and `capabilities.shell` is false
   - **pass**
5. **Comparison** with the pin's linked copy.
   - The copy is a buildwarden worktree at v0.7.0-dev.8: `make build` and `make relay-vm
     ARCH=x86_64 NO_MODULES=1`, each exit 0. Its `dist/` was given
     `firecracker-relay-initramfs.cpio.gz` and this repository's `firecracker-vmlinux`,
     build initramfs and `.link-channel`.
   - `driver list` there: `firecracker (linked into warden)`.
   - Every command exited 0 for both. Once timestamps are removed, they differ only by:
     - setup: the head's `slots numbered 2 and up removed: 0`
     - doctor: the head's `build link:` lines (slot interfaces, sysctls, addresses,
       firewalld, slot rules), its `host firewall posture` skip and its final `ok`
     - image list: firecracker's line first at the head
     - the build: the pin's two `hashing ... (first use or changed)` lines, because that
       warden had not seen those files, and `relay.log`, at the head only
   - image verify is identical, and the build's `build-output.log` is identical.
   - Every difference is in the allowed list, except the first-use hashing lines, which come
     from the cache.
   - **pass**
6. **The build link.** `make build-link` exit 0, then `sudo dist/build-link -out $S/bl`,
   19:12:36 to 19:19:03 UTC, on 2 slots with none in use and firewalld installed (inactive):
   - exit 0, **21 pass, 0 fail, nothing `not run`**
   - cases 1 to 3, disk and direct
   - `2 upstream-allow: the relay carries the metadata address it lists, and the host stays
     closed though it lists the host's private addresses : pass`
   - 4.1 to 4.13, the 13th being `wfc0u out of firewalld's trusted zone`
   - `end the host is left sound (warden setup, then sudo warden doctor) : pass`
   - **pass**
7. **The relay's release.**
   - With `~/.cache/warden/relay` moved aside (it held 3 entries; the rest of the cache was
     untouched), the first default direct build was the round's first VM boot:
     `Downloading relay 1.0.0-dev.1 from
     https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/`,
     `starting relay on slot 0`, SUCCEEDED in 9 s.
   - The second build printed no download and SUCCEEDED. Both inspects: 7 valid.
   - `relay.log`: `relay 1.0.0-dev.1 started: mode vm, claim address 100.64.88.2:8301, build
     interface eth0`, and `<claim token>` twice.
   - The token (64 characters) was read from `relay.json` (mode 600, jeff) in
     `<--tmpdir>/warden-firecracker-*` while a build ran. It appears 0 times in that
     build's `relay.log` and 0 times in its output.
   - The clock, with `-v` and each line stamped with host UTC: `18:40:34.690Z | [relay]
     2026-12-26T18:40:33.646Z INFO relay 1.0.0-dev.1 started: mode vm`, which is 1.04 s.
   - A local copy (`gh release download v1.0.0-dev.1`) with `relay_verify = "manifest"`:
     SUCCEEDED.
   - `relay_verify = "sha256:000…0"`: exit 1, `has SHA-256 39adc3f0…00ed, not the 0000…`,
     and 0 firecracker processes were seen during it.
   - The cache was put back after the case.
   - **pass**
8. **A relay VM that does not boot**, from a copy with an empty
   `linux-vm_amd64_initramfs`:
   - exit 1 in 1 s: `the relay exited before it was claimed: the relay VM stopped
     (firecracker exit status 1): ... Running Firecracker v1.18.0 / ... Error with initrd
     initialization: Cannot load initrd due to an invalid memory configura... / ...
     Firecracker exiting with error. exit_code=1; its console is in .../o8e/relay.log`.
     Firecracker refuses the empty initrd before any kernel runs: the documented `(firecracker
     exit status 1)` form.
   - `pgrep -x firecracker` then found 0, and the next default build took `starting relay
     on slot 0` and SUCCEEDED.
   - **pass**
9. **The relay VM's size**, from `machine-config` in `relay.json` while a build ran:
   - Nothing set: `{'vcpu_count': 1, 'mem_size_mib': 512}`, SUCCEEDED.
   - `relay_memory_mb = 1024`, `relay_cpus = 2`: `{'vcpu_count': 2, 'mem_size_mib': 1024}`,
     SUCCEEDED.
   - 256 MiB: refused, `below the floor of 512 MiB, which the relay release 1.0.0-dev.1 ...`,
     with 0 VMMs.
   - 33 CPUs: refused, `more than the 32 CPUs that Firecracker gives a VM`, with 0 VMMs.
   - 0 CPUs: refused by `doctor`, `below the floor of 1`.
   - **pass**
10. **Timing**: `time -p` wall time of `warden build --driver firecracker --script build.sh`,
    `build.sh` being `true`, on the same 2 slots with nothing else running. One uncounted
    build of each came first.
    - The merge base 2f33fcd: a worktree at it, `make build` exit 0, with the head's
      `firecracker-vmlinux`, build initramfs and `.link-channel` (`tools/firecracker-vm`
      differs only by a comment), and case 5's Go relay initramfs.

    | | run 1 | run 2 | run 3 | mean | uncounted |
    |---|---|---|---|---|---|
    | merge base 2f33fcd (Go relay) | 6.49 s | 6.47 s | 6.71 s | 6.56 s | 6.47 s |
    | 2aad888 (relay 1.0.0-dev.1) | 7.31 s | 7.53 s | 7.18 s | 7.34 s | 7.32 s |

    Each build SUCCEEDED. The head is 0.78 s (12%) slower. This is evidence, with no limit.

## End state

- `sudo systemctl restart warden-firecracker.service`: `16 slot(s) for jeff`, `interfaces
  created: 56, verified: 8`, giving 64 `wfc*` links, as found.
- `sudo dist/warden doctor --driver firecracker` (2aad888): exit 0.
- firewalld inactive and disabled, as found.
- 0 firecracker processes and no `/tmp/warden-firecracker-*`.
- `~/.cache/warden/relay` holds its 3 entries.
- `kernel.config` checked out; the worktree is clean.
