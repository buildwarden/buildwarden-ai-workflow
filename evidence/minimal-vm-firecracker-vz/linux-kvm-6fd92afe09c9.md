# minimal-vm-firecracker-vz: validate/linux-kvm at buildwarden-relay 6fd92afe09c9

Machine linux-amd64-tester1 (host `buildwarden-linux-kvm-tester1`, DigitalOcean
Droplet, 2 vCPU Intel Cascade Lake, Ubuntu 24.04, Linux 6.8.0-155-generic, `/dev/kvm`),
session `linux-amd64-tester1.attended-20261224T214723Z` (worker
`host:linux-kvm/linux-amd64-tester1.attended-20261224T214723Z`, run on the coordinator's
request; Jeff not at the machine), 2026-12-24, 21:48 to 22:16 UTC.

Verdict: **pass**. All six linux-kvm cases of the design pass.

## Set-up

- buildwarden/buildwarden-relay `feat/minimal-vm-firecracker-vz` at
  6fd92afe09c90d1cce5f52bda9b08208ddf75be2 (PR 26), worktree
  `.scratch/buildwarden/buildwarden-relay/minimal-vm-firecracker-vz`, detached, clean.
  Its history has relay-vm-restart-without-power-off (0d0de9e, "Merge pull request #23").
- buildwarden/buildwarden-specs `feat/minimal-vm-firecracker-vz` at
  fca57036a8839f27870932dc41d8405b16f4a54c (PR 26), worktree
  `.scratch/buildwarden/buildwarden-specs/minimal-vm-firecracker-vz`, detached, clean. The
  relay's modules require it as `v0.3.0-dev.7` / `...-fca57036a883`, fetched by `go`.
- Both heads unchanged on the remote at the end (`git ls-remote`).
- Toolchain: rustup's cargo (`~/.cargo/bin`), go1.27.5 (mise). `conformance build` needs
  docker for the image `buildwarden-relay:conformance`: run with the rootless engine
  (`DOCKER_HOST=unix:///run/user/1000/docker.sock`); a first try against the rootful
  socket, which jeff cannot open, failed with `permission denied while trying to connect to
  the docker API`, a set-up fault.
- As root (sudo): every `conformance run` and suite binary below, so firecracker, qemu,
  the harness's namespaces, bridges and taps; and a sampler that recorded `ps -eo
  pid,user,args` every 0.5 s and copied each firecracker configuration file it saw, for case
  5. The builds ran as jeff.
- Nothing on the machine was changed: no firewall rule, no registry mirror, firewalld
  untouched (disabled). The token copies the sampler made were deleted at the end.
- Logs: `.scratch/session-fc-vm/logs/` (scratch, not pushed).

## Cases

1. **Builds.** `cargo xtask appliance build`, exit 0: `appliance: built
   target/appliance/x86_64/{vmlinuz,initramfs,manifest.json}: Alpine 3.25.0's linux-virt
   7.3.7-1-virt, 13505024 bytes, and an initramfs of 17 files, 3626967 bytes`.
   `cargo xtask conformance build`, exit 0, ending `conformance: built the image
   buildwarden-relay:conformance` and `conformance: built target/conformance/bin/firecracker
   (firecracker v1.17.0)`. `target/conformance/bin/firecracker --version`: `Firecracker
   v1.17.0`, exit 0.
   - manifest.json sha256 `63c40916f76542b08082779bf58d96b9b2b87110f55c5c16b4cdf375bd3dd716`
   - The target's `kernel`, `target/appliance/x86_64/vmlinuz`: sha256
     `ee88f39627bb4bf684f1e8bce063070385929f1a82ae2158a513e0f680fe2d14`, the manifest's
     `kernel.sha256` (`"unpacked": false`). initramfs
     `27412175fcb87a90eb25b9a5b7168ed9f34eeda385f12efeb221b3b8e802af32`, the manifest's.
   **pass**
2. **Every suite** on `relay-appliance-x86_64-firecracker` (`sudo target/debug/xtask
   conformance run -target relay-appliance-x86_64-firecracker`, exit 0):
   bootstrap-config 7 passed; collector-inputs 11; collector-outputs 8; relay-claim 50
   passed, 8 n/a; relay-guest-api 68 passed, 5 n/a. **0 failed. pass**
3. **Build link first.** Every one of the 152 configuration files of case 2 lists
   `network-interfaces` with `iface_id "build"`, `host_dev_name "bwtap0"`, `guest_mac
   "52:54:00:62:77:01"` first, then `"upstream"`, `bwtap1`, `52:54:00:62:77:02`: the order of
   `sandbox.GuestMACs` (`conformance/sandbox/plan.go:147`). Each also has `vcpu_count 1`,
   `mem_size_mib 512`, `"entropy": {}`, `"drives": []`. The guest agrees: a boot whose
   `ready` never matches (a scratch copy of the target, the console printed after 30 s)
   shows `init: build-if=eth0 up, with no address: the claim's build_link gives it`, `init:
   nat-if=eth1 100.64.0.1 (static)` and `relay dev started: mode vm, claim address
   100.64.0.1:8301, build interface eth0`. **pass**
4. **`warden.net=bogus`.** A scratch copy of the target with that one word changed, one
   bootstrap-config case, as root: `fail ... the VM exited before a line of its serial
   console matched firecracker.ready "relay .* started: mode vm, "`. The console ends `init:
   stopped: warden.net=bogus: want dhcp or static` and `[    0.828182] reboot: Restarting
   system`. The whole command took 1.79 s: firecracker exited well within 10 s, and the
   harness says the VM exited, not that it timed out. **pass**
5. **Token and leftovers.** 154 claim tokens, from the 152 configuration files of case 2
   and one each of cases 3 and 4. None of them is in:
   - the 113,652 lines of process list sampled during those runs. They hold 892 samples
     of `firecracker --no-api --config-file /tmp/bw-conformance-vm-<n>/firecracker.json
     --log-path /dev/stderr --level Warning`, and `claim_token` is in none.
   - the harness's output of cases 2 and 4.
   - case 3's whole console.

   Every configuration file had mode 600, owner root. After each run there was no
   firecracker process, no `bwtap` link, no network namespace, no
   `/tmp/bw-conformance-vm-*` directory, and none of the configuration files seen. **pass**
6. **Smoke set** (`sudo target/debug/xtask conformance run -smoke`, exit 0, after `cargo
   xtask unikernel build`, exit 0, which it needs on x86_64). relay-claim 2 passed and
   relay-guest-api 3 passed, on each of `relay-appliance-x86_64` (qemu),
   `relay-appliance-x86_64-firecracker` and `relay-unikernel-x86_64`. 0 failed. No qemu or
   firecracker process remained. **pass**

## Notes

- firecracker's own log, at `--level Warning`, puts lines such as `vcpu: IO write @
  0xcf8:0x4 failed: Failed to find address range.` in the instance's log: the kernel's
  probes of PCI and serial ports firecracker does not have. These lines only show when a
  start fails. They are harmless, but they make a failed start's console long (case 4: 23
  such lines before init's own).
- Findings f1 and f2 (review notes on the PR text and a CI comment) are untouched by this
  round.
