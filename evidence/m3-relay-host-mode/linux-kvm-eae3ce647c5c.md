# m3-relay-host-mode: validate/linux-kvm at buildwarden-relay eae3ce647c5c

## Session

Attended, with Jeff, as `linux-amd64-tester1.attended-20261220T221559Z`, 2026-12-20, after both pull requests had their trunks
merged in, which made the pass at `6eae5136d69a` (`linux-kvm-6eae5136d69a.md`) stale.
The machine and toolchains are as in `linux-kvm-1b1c58c9e3e1.md`. Worktrees, detached and
clean before and after:

- buildwarden/buildwarden-relay `feat/m3-relay-host-mode` at `eae3ce647c5c64e94135aee4b39c091838b3a345` (PR 13)
- buildwarden/buildwarden-specs `feat/m3-relay-host-mode` at `fff38b4c4d0eab551392ccadc7e93ad4be3bf168` (PR 19)

Logs: `.scratch/session-m3-relay-host-mode-3/logs/` on the machine.

## Result: pass

| Command | Exit | Result |
|---|---|---|
| `cargo xtask conformance build` | 1 | relay staged; "the relay refused each of 15 launches with exit 2, and a closed --fd with exit 1"; suites built; only the last step, `docker build ... buildwarden-relay:conformance`, was refused (jeff is not in the docker group). That image feeds only relay-oci, which the design does not name for this host. |
| `sudo env "PATH=$PATH" target/debug/xtask conformance run` | 1 | **relay-host: every case passes** (bootstrap-config 7, collector-inputs 11, collector-outputs 8, relay-claim 48 + 7 n/a, relay-guest-api 69 + 1 n/a); relay-vm and relay-container: every case passes; relay-oci fails for want of its image; appliance targets left out as designed |
| `sudo env "PATH=$PATH" target/debug/xtask conformance run -target relay-host`, 5 times | 0 each | every case passes each time (COLLIN-29 included, 6 of 6 runs) |
| `cargo xtask parity build` | 0 | |
| `sudo env "PATH=$PATH" target/debug/xtask parity run` | 0 | vm pair and host pair: 76 records in 20 channels each, metadata validates, the ledgers agree |

The design's linux-kvm cases (the five pinned suites against relay-host.toml, and parity
on the host-mode pair) pass. relay-vm's earlier one-off BOOTCFG miss (idea
`relay-vm-bootcfg-second-fetch-unrecorded`) did not recur.
