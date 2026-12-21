# m3-relay-host-mode: validate/linux-kvm at buildwarden-relay 36b92f2e3248

## Session

Attended, as `linux-amd64-tester1.attended-20261221T203312Z`, 2026-12-21. The unattended tick cannot run this step: it has no cargo
allow rule, and this machine denies `sudo env` (see `linux-kvm-1b1c58c9e3e1.md`). The pass
at `eae3ce647c5c` (`linux-kvm-eae3ce647c5c.md`) went stale after re-review. The specs change
cuts the test addresses from 762 to 12, and fixes stopping a relay twice in the darwin start.
The machine and toolchains are as in `linux-kvm-1b1c58c9e3e1.md`. A native tick had removed
both worktrees, so they were added again, detached and clean, before and after:

- buildwarden/buildwarden-relay `feat/m3-relay-host-mode` at `36b92f2e32480fcb37b267ba412f2e5e576f7a2d` (PR 13)
- buildwarden/buildwarden-specs `feat/m3-relay-host-mode` at `ff005cc47987826837b22695bedc5ed08df2afc9` (PR 19)

Logs: `.scratch/session-m3-relay-host-mode-4/logs/` on the machine.

## Result: pass

| Command | Exit | Result |
|---|---|---|
| `cargo xtask conformance build` | 1 | relay staged; "the relay refused each of 15 launches with exit 2, and a closed --fd with exit 1"; suites built. Only the last step, `docker build ... buildwarden-relay:conformance`, was refused (jeff is not in the docker group). That image feeds relay-oci alone, which the design does not name for this host. |
| `sudo env "PATH=$PATH" target/debug/xtask conformance run` | 1 | **relay-host: every case passes** (bootstrap-config 7, collector-inputs 11, collector-outputs 8, relay-claim 48 + 7 n/a, relay-guest-api 69 + 1 n/a). relay-vm and relay-container: every case passes. relay-oci fails for want of its image. The appliance targets are left out as designed. |
| `sudo env "PATH=$PATH" target/debug/xtask conformance run -target relay-host`, 5 times | 0 each | every case passes each time (6 of 6 relay-host runs) |
| `cargo xtask parity build` | 0 | |
| `sudo env "PATH=$PATH" target/debug/xtask parity run` | 0 | vm pair and host pair: 76 records in 20 channels each, metadata validates, the ledgers agree |

The design's linux-kvm cases (the five pinned suites against relay-host.toml, and parity on
the host-mode pair) pass.
