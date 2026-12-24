# minimal-vm-firecracker-vz: validate/linux-kvm at buildwarden-relay dd6526fe9b97

Machine linux-amd64-tester1 (host `buildwarden-linux-kvm-tester1`, DigitalOcean
Droplet, 2 vCPU Intel Cascade Lake, Ubuntu 24.04, Linux 6.8.0-155-generic, `/dev/kvm`),
session `linux-amd64-tester1.attended-20261224T231627Z` (worker
`host:linux-kvm/linux-amd64-tester1.attended-20261224T231627Z`, run on the coordinator's
request; Jeff not at the machine), 2026-12-24, 23:17 to 23:27 UTC.

Verdict: **pass**. All six linux-kvm cases pass again, with the same results as at
6fd92afe09c9 (`linux-kvm-6fd92afe09c9.md`, whose method this round repeats).

## Set-up

- buildwarden/buildwarden-relay `feat/minimal-vm-firecracker-vz` at
  dd6526fe9b9788d6301ecb42a74982f69c618296 (PR 26), the same worktree, detached, clean.
  Its one new commit, "conformance: pin the specifications at their released tags",
  changes go.mod/go.sum pins, a CI comment and xtask's `INTERIM` list, now empty. It
  changes nothing under `conformance/targets`, `appliance` or `crates`.
- buildwarden/buildwarden-specs: the pins are now the tags `conformance/v0.3.0-dev.7`,
  `bootstrap-config/v0.2.0-dev.4`, `collector-inputs/v0.2.0-dev.4`,
  `collector-outputs/v0.2.0-dev.5`, `relay-claim/v0.2.0-dev.5`, `relay-guest-api/v0.2.0-dev.4`
  and `relay-release-forms/v0.1.0-dev.5`.
  - Every one of them is at 0edbbd8c9981, "Merge pull request #26": specs PR 26, merged
    2026-12-24T23:02:01Z with head fca5703.
  - That commit contains fca5703, and `git diff fca5703 0edbbd8` is empty, so the harness
    is fca5703's.
  - The specs branch is gone from the remote after its merge. The relay head was
    unchanged at the end.
- Toolchain, the rootless docker engine for `conformance build`'s image, and what ran as
  root (every `conformance run` and suite binary, and the process and configuration
  sampler), as in the earlier round. No change to the machine. The sampler's copies of the
  configuration files, which hold tokens, were deleted at the end.
- Logs: `.scratch/session-fc-vm2/logs/` (scratch).

## Cases

1. `appliance build`, `conformance build` (`built target/conformance/bin/firecracker
   (firecracker v1.17.0)`) and `unikernel build`: each exit 0. `firecracker --version`:
   `Firecracker v1.17.0`. vmlinuz sha256
   `ee88f39627bb4bf684f1e8bce063070385929f1a82ae2158a513e0f680fe2d14`, the manifest's
   `kernel.sha256`. manifest.json sha256
   `63c40916f76542b08082779bf58d96b9b2b87110f55c5c16b4cdf375bd3dd716`, the same as before.
   **pass**
2. Every suite on `relay-appliance-x86_64-firecracker`, exit 0: bootstrap-config 7,
   collector-inputs 11, collector-outputs 8, relay-claim 50 (8 n/a), relay-guest-api 68 (5
   n/a). **0 failed. pass**
3. All 154 configuration files: `build bwtap0 52:54:00:62:77:01` first, then `upstream
   52:54:00:62:77:02`, 1 vCPU, 512 MiB, `entropy {}`, `drives []`. The guest's console
   (ready never matched, 30 s): `init: build-if=eth0 up`, `init: nat-if=eth1 100.64.0.1
   (static)`, `relay dev started: mode vm, claim address 100.64.0.1:8301, build interface
   eth0`. **pass**
4. `warden.net=bogus`: `the VM exited before a line of its serial console matched
   firecracker.ready ...`. The console ends `init: stopped: warden.net=bogus: want dhcp or
   static` and `reboot: Restarting system`, and the command took 1.82 s. **pass**
5. None of the 154 tokens is in the 112,748 sampled process-list lines (892 firecracker
   command lines; no `claim_token` at all), the harness output of cases 2, 4 and 6, or
   case 3's console. Every configuration file had mode 600, owner root. Afterwards there was
   no firecracker or qemu process, no `bwtap` link, no network namespace, no
   `/tmp/bw-conformance-vm-*` directory and none of the configuration files. **pass**
6. `conformance run -smoke`, exit 0: relay-claim 2 and relay-guest-api 3 passed on
   `relay-appliance-x86_64`, `relay-appliance-x86_64-firecracker` and
   `relay-unikernel-x86_64`. **pass**
