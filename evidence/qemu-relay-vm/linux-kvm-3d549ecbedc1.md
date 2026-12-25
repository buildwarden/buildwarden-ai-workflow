# qemu-relay-vm: validate/linux-kvm at buildwarden-driver-qemu 3d549ecbedc1

Machine linux-amd64-tester1 (host `buildwarden-linux-kvm-tester1`, DigitalOcean
Droplet, 2 vCPU Intel Cascade Lake, 8 GB, Ubuntu 24.04, Linux 6.8.0-155-generic, KVM,
QEMU 8.2.2), session `linux-amd64-tester1.attended-20261225T200010Z` (worker
`host:linux-kvm/linux-amd64-tester1.attended-20261225T200010Z`), 2026-12-25, 20:01 to
20:46 UTC. The coordinator asked for the run; Jeff was not at the machine. The session
took only this step.

Verdict: **pass**. Every case of AGENTS.md for linux-kvm (1 to 4 and 6 to 8; 5 is
`macos-qemu`'s) and of the design's "Tests" passed.

## Set-up

- Loop: `origin/main` 03e0830, `make build`. `wf gate -machine linux-amd64-tester1` exit 0.
  `-clones` listed six clones, all present. `-prepare` printed nothing.
- buildwarden/buildwarden-driver-qemu `feat/qemu-relay-vm` at
  3d549ecbedc18ac65c7144eb59acad254151e370 (PR 4), worktree
  `.scratch/buildwarden/buildwarden-driver-qemu/qemu-relay-vm`, detached, clean.
- buildwarden/buildwarden `feat/qemu-relay-vm` at
  48a0133a7dfbe01e9ce25dd84f4d606b4a70fd7f (PR 208). Docs only, 8 files under `docs/`, so
  no case runs it.
- Both heads were unchanged on the remote at the end.
- go1.27.5 (mise). `which warden-driver-qemu warden`: none on PATH. Everything ran as jeff;
  nothing ran as root.
- `GOFLAGS=-count=1 make test` exit 0:
  - cmd 0.0 s, internal/qemu 26.3 s
  - tools/build-link, build-link/probe and build-vm all ok
- `make build` exit 0. `make assets` exit 0: build VM initramfs 3.8M, in `dist/` with its
  link-channel stamp.
- Machine state touched, and put back:
  - For case 7, `~/.cache/warden/relay` was moved aside before the first build. It held
    one entry, the container driver's relay 0.1.0-dev.2. That entry was moved back at the
    end, beside this round's 0.1.0-dev.3.
  - The `--keep-vms` work directory was removed by hand after case 3.
  - The cache gained `images/alpine_3_21.qcow2` and `images/ubuntu_24_04.qcow2`, which is
    the product's own cache use.
- Logs: `.scratch/session-qrv/logs/`. Build-link evidence: `.scratch/session-qrv/bl/`.
  Both are scratch, not pushed.

## Results

1. **Host.**
   - `dist/warden doctor --driver qemu` exit 0, ending `ok`.
   - `driver list` shows `qemu  .../dist/warden-driver-qemu  beside warden`.
   - `setup --driver qemu` exit 0, with one line: `--driver qemu needs no host setup; prepare a
     base image with 'warden image prepare'`.
   - **pass**
2. **Builds.**
   - Direct boot (`--script build.sh`, no Containerfile): SUCCEEDED in 12 s. `inspect`: all 7
     signatures valid, channels closed.
   - `FROM alpine:3.21` with `COPY hello.txt` and `wget https://example.com/`: SUCCEEDED in
     36 s, with `hello-copy` and `fetched-https` in the output. `inspect --verify-disks`
     exit 0: 13 signatures valid, and `vm-disk-chain/v1 payload verified`, `alpine_3_21.qcow2
     195.5 MB sha256:1c05f6081be5 ... [ok]`.
   - `image prepare --driver qemu ubuntu:24.04` exit 0 (`Base image ready:
     ~/.cache/warden/images/ubuntu_24_04.qcow2`). Then `build --image <that path>`:
     SUCCEEDED, with the guest's `Linux version 6.8.0-155-generic` in the output.
     `inspect`: 7 valid.
   - `image list --driver qemu` lists both images. `image verify --driver qemu` exit 0, with
     4 `ok` entries: the two images and the build VM's kernel and initramfs.
   - Each `driver.json` names `qemu` at `.../dist/warden-driver-qemu`.
   - My first try at the image build passed `--image ubuntu:24.04` and `image verify
     ubuntu:24.04`. Both were refused, as the docs say: `--image` is a path, and verify takes
     no argument. This was my error, not the driver's.
   - **pass**
3. **Ends.** A 90-second direct-boot build was used, each time with 2 QEMUs running and one
   `/tmp/warden-qemu-<id>-*` directory before the end.
   - SIGINT: exit 130. SIGTERM: exit 1.
   - `kill -9` of warden: exit 137, and the driver stopped both QEMUs by itself.
   - `kill -9` of the driver: exit 1, with `the driver's teardown failed: driver defect`
     and `lost the connection to the relay`, and warden reaped both QEMUs.
   - Driver `kill -STOP` and warden `kill -9`: 2 QEMUs and the work directory stayed. `clean
     --driver qemu` then removed `the build's driver, process ...`, both QEMUs and `Removing
     /tmp/warden-qemu-ckx75akp-...` (`Removed 6 resource(s)`). A second clean found nothing
     to remove.
   - After each end, `ps -A -ww -o pid,args` showed no `qemu-system-*` naming a work
     directory, there was no `warden-qemu-*` in `/tmp` and no driver process.
   - `--keep-vms`: exit 0, `left /tmp/warden-qemu-lm1wiz4e-...`. `warden clean --driver qemu`
     printed "Nothing to clean." and left the kept directory.
   - Plain `warden clean`, with no `--driver`, exits 1 here:
     `driver "container" not found`. The default driver is the container driver, which is not
     beside this warden. The qemu form is the one recorded.
   - **pass**
4. **The suite.** `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"`
   (both tiers) exit 0 in 164 s: `run: full; guests linux`, 34 `ok`, `guest linux: pass`.
   The skips are listed under the driver's capabilities: `ext` is not listed, `clean` is not
   listed, `shell` is false, `exited` is false. **pass**
6. **`make build-link`** (no sudo, no other QEMU build, after `make assets`,
   `BUILD_LINK_OUT=.scratch/session-qrv/bl`), 20:33:21 to 20:45:01 UTC: **exit 0**.
   - 1,318 pass, 0 fail and 4 not applicable. The four are case 4 ("each part DRV-79 rests
     on, broken"), by construction (DRV-80), once per configuration.
   - Lines per configuration: direct 322, **cached** (`FROM alpine:3.21`) 323, image 323,
     upstream-allow 27, plus from-path.
   - **No build guest became unresponsive.** No log or evidence file in the run contains
     `unresponsive` or `no heartbeat`.
   - Refused, in every configuration:
     - the host's loopback, through the relay (`10.0.2.2:33691`)
     - the metadata address `169.254.169.254`, on each port and protocol
     - the LAN addresses
   - Decision 14: the host's public address has its line, `via relay host, not a private
     address, so carried and recorded, 146.190.57.230:33691 : pass`.
   - The run's header lists the host's listeners. Among them are `100.64.88.1` to
     `.61/30`, on links `wfc0u` to `wfc15u`. These are taps in state DOWN left on this
     machine by an earlier firecracker-driver round, not by this one. Being in
     100.64.0.0/10 and not private, each is also `carried and recorded`, as the design has it
     for a non-private host address.
   - **pass**
7. **The relay's release.**
   - With no relay in `~/.cache/warden` (it held only `bin` and `images`), the first direct
     build printed `Downloading relay 0.1.0-dev.3 from
     https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.3/` and
     SUCCEEDED. The second printed no such line and SUCCEEDED.
   - Both `inspect`s: 7 signatures valid.
   - `relay.log` has `relay 0.1.0-dev.3 started: mode vm, claim address 10.0.2.15:8301, build
     interface eth0`. It has `claim_token=<claim token>` twice, and no hex token in any
     `relay.log`.
   - `relay_source` set to a local copy of the release (downloaded with `gh`), with
     `relay_verify = "manifest"`: SUCCEEDED, inspect valid.
   - `relay_verify = "sha256:000…0"`: exit 1, `the relay's manifest from ... has SHA-256
     649496d8…6a75, not the 0000… that relay_verify = sha256:…`, with a fix. No QEMU started:
     0 QEMUs, sampled every 0.2 s.
   - A copy whose `linux-vm_amd64_initramfs` is empty: exit 1 in 3 s, `the relay exited before
     it was claimed: the relay VM stopped (it powered off): ... No filesystem could mount
     root ...; its console is in .../o7e/relay.log`.
   - The first try's two builds ran a script that called `uname`, which the direct-boot
     guest does not have (exit 127). My script's fault. After that, the cache's new relay
     entry, my own download, was removed and the case was run again as above.
   - **pass**
8. **The relay VM's size**, read from `ps -A -ww -o pid,args` while a 90-second build ran:
   - Nothing set: the relay QEMU has `-m 512 -smp 1`, the release's 512 MiB and the default
     of 1 CPU on this 2-CPU host. The build QEMU has `-m 4096 -smp 4`. Build SUCCEEDED.
   - `relay_memory_mb = 1024`, `relay_cpus = 2`: `-m 1024 -smp 2`, SUCCEEDED.
   - `relay_memory_mb = 256`: exit 1, `256 MiB is below the floor of 512 MiB, which the relay
     release 0.1.0-dev.3 ...`, fix `set it to 512 or more`, 0 QEMUs.
   - `relay_cpus = 33`: exit 1, `33 is more than the 32 CPUs ...`, 0 QEMUs.
   - `relay_cpus = 0`: `doctor --driver qemu` exit 1, `0 is below the floor of 1, the fewest
     CPUs a relay VM runs with`.
   - **pass**

The relay VM's single default CPU caused no trouble here: every build, the suite and the
whole build link passed with it.
