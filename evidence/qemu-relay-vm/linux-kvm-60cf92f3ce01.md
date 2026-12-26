# qemu-relay-vm: validate/linux-kvm at buildwarden-driver-qemu 60cf92f3ce01

Machine linux-amd64-tester1 (host `buildwarden-linux-kvm-tester1`, DigitalOcean
Droplet, 2 vCPU Intel Cascade Lake, 8 GB, Ubuntu 24.04, Linux 6.8.0-155-generic, KVM,
QEMU 8.2.2), session `linux-amd64-tester1.attended-20261226T034620Z` (worker
`host:linux-kvm/linux-amd64-tester1.attended-20261226T034620Z`), 2026-12-26, 03:46 to
04:20 UTC. The coordinator asked for the run; Jeff was not at the machine.

Verdict: **pass**. Every linux-kvm case (AGENTS.md 1 to 4 and 6 to 8) passed, with the
relay release now v1.0.0-dev.1. The method is that of `linux-kvm-3d549ecbedc1.md`, with
the two commands that earlier round corrected used from the start.

## Set-up

- buildwarden/buildwarden-driver-qemu `feat/qemu-relay-vm` at
  60cf92f3ce01dcc1e68aca52f58cd286a225756f (PR 4). Since 3d549ec, its one commit, "Pin the
  relay release v1.0.0-dev.1 as the default", changes `defaultRelaySource` in
  `internal/qemu/relay.go` and `docs/driver.md`.
- buildwarden/buildwarden `feat/qemu-relay-vm` at
  955c5e2ced36bfe69f7cb906cad19688aebd1f13 (PR 208). Docs only, so no case runs it.
- The kit pin is unchanged. Both heads were unchanged on the remote at the end.
- Loop `origin/main` 03e0830; `wf gate` exit 0.
- Everything ran as jeff; nothing ran as root.
- `warden clean --cache` was not run.
- `~/.cache/warden/relay` was moved aside before case 7 and put back after it. It held the
  container relay 0.1.0-dev.2 and the qemu relay 0.1.0-dev.3, and now also holds
  1.0.0-dev.1.
- The `--keep-vms` directory was removed by hand afterwards.
- `GOFLAGS=-count=1 make test`, `make build`, `make assets`: each exit 0. The five
  packages were ok.
- The release was fetched with `gh release download v1.0.0-dev.1`, to use as a local
  `relay_source`. Its `linux-vm` entries state `memory_mib: 512`.
- Logs: `.scratch/session-qrv/logs/`. Build-link evidence: `.scratch/session-qrv/bl/`.

## Results

1. **Host.** `doctor --driver qemu` exit 0, ending `ok`. `driver list` shows `qemu ...
   beside warden`. `setup --driver qemu` prints its one line. **pass**
2. **Builds.**
   - Direct boot: SUCCEEDED in 12 s, inspect 7 valid.
   - `FROM alpine:3.21` with `COPY` and an HTTPS fetch: SUCCEEDED in 30 s. `inspect
     --verify-disks`: 13 valid, and `alpine_3_21.qcow2 195.5 MB sha256:1c05f6081be5 [ok]`.
   - `image prepare --driver qemu ubuntu:24.04` exit 0, the image already cached. `build
     --image ~/.cache/warden/images/ubuntu_24_04.qcow2`: SUCCEEDED, with the guest's `Linux
     version 6.8.0-155-generic`, inspect 7 valid.
   - `image list` lists both images. `image verify --driver qemu` exit 0, every entry `ok`.
   - Each `driver.json` names `qemu`, beside warden.
   - **pass**
3. **Ends**, on a 90-second direct-boot build, each with 2 QEMUs and a work directory
   before the end.
   - SIGINT: exit 130. SIGTERM: exit 1.
   - warden killed: exit 137, and the driver stopped both QEMUs.
   - Driver killed: exit 1, and warden reaped both QEMUs.
   - Driver stopped and warden killed: both QEMUs and the work directory stayed.
     `clean --driver qemu` printed `Removing the build's QEMU` twice and `Removing
     /tmp/warden-qemu-...`, and a second clean printed `Nothing to clean.`.
   - `--keep-vms`: `left /tmp/warden-qemu-8h8ezifo-...`. `clean --driver qemu` printed
     `Nothing to clean.` and left it.
   - After each end there was no `qemu-system-*` naming a work directory, no
     `warden-qemu-*` (but the kept one) and no driver process.
   - Note on the stopped driver. At 3d549ec, that clean also listed `Removing the build's
     driver, process ...`. In this round's two tries (the run, and one repeat with `ps -p`
     on the driver before the clean), the stopped driver was already gone when clean ran,
     so clean listed only the QEMUs and the directory.
     - The likeliest cause is the kernel. Killing warden leaves the driver's process group
       orphaned with a stopped member, and the kernel then sends that group SIGHUP and
       SIGCONT. This was not checked further.
     - This head changes only the relay's URL. In both rounds nothing was left after the
       clean, which is what the case checks.
   - **pass**
4. **The suite.** `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"`: exit 0
   in 166 s, 34 `ok`, `guest linux: pass`. The skips are those of the driver's capabilities
   (ext, clean, shell, exited). **pass**
6. **`make build-link`**, in full, 03:58:46 to 04:10:37 UTC: **exit 0**.
   - 1,318 pass, 0 fail, and 4 not applicable (case 4, DRV-80, one per configuration).
   - Lines per configuration: direct 322, cached (`FROM alpine:3.21`) 323, image 323,
     from-path 323, upstream-allow 27.
   - No build guest became unresponsive: no file in the logs or evidence holds
     `unresponsive` or `no heartbeat`.
   - Refused, through the relay: the host's loopback, the metadata address and the LAN.
     The public address has its line: `via relay host, not a private address, so carried
     and recorded, 146.190.57.230:34167 : pass`.
   - This machine's `wfc0u` to `wfc15u` taps (100.64.88.x/30, left by an earlier
     firecracker-driver round) are still present, and are also carried, as in the earlier
     round.
   - **pass**
7. **The relay's release.**
   - With no relay in the cache, the first direct build printed `Downloading relay 1.0.0-dev.1
     from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/`
     and SUCCEEDED. The second printed no such line and SUCCEEDED. Both inspects: 7 valid.
   - `relay.log`: `relay 1.0.0-dev.1 started: mode vm, claim address 10.0.2.15:8301, build
     interface eth0`, and `claim_token=<claim token>` twice. No `relay.log` holds a hex
     token.
   - Local copy with `relay_verify = "manifest"`: SUCCEEDED, inspect valid.
   - `relay_verify = "sha256:000…0"`: exit 1, `the relay's manifest from ... has SHA-256
     39adc3f0…00ed, not the 0000…`, with a fix. 0 QEMUs were sampled.
   - Empty `linux-vm_amd64_initramfs`: exit 1 in 3 s, `the relay exited before it was
     claimed: the relay VM stopped (it powered off): ... No filesystem could mount root ...;
     its console is in .../o7e/relay.log`.
   - **pass**
8. **The relay VM's size**, from `ps` during a 90-second build:
   - Default: relay `-m 512 -smp 1`, the build VM `-m 4096 -smp 4`. SUCCEEDED.
   - `relay_memory_mb = 1024`, `relay_cpus = 2`: `-m 1024 -smp 2`, SUCCEEDED.
   - `relay_memory_mb = 256`: refused, `below the floor of 512 MiB, which the relay release
     1.0.0-dev.1 ... states for linux-vm`, with 0 QEMUs.
   - `relay_cpus = 33`: refused, with 0 QEMUs.
   - `relay_cpus = 0`: refused by `doctor`, `below the floor of 1`.
   - **pass**
