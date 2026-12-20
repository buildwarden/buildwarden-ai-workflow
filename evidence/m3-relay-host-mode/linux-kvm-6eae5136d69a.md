# m3-relay-host-mode: validate/linux-kvm at buildwarden-relay 6eae5136d69a

## Session

Attended, with Jeff, as `linux-amd64-tester1.attended-20261220T204901Z`, 2026-12-20, after the fail at `1b1c58c9e3e1`
(`linux-kvm-1b1c58c9e3e1.md`: COLLIN-29 against relay-host in 2 of 4 runs). The fix
under test changes `crates/relay-core/src/collector.rs`, `collector/tests.rs` and
`collector/tunnel.rs`. Machine and toolchains as in that file. Worktrees, detached and
clean before and after:

- buildwarden/buildwarden-relay `feat/m3-relay-host-mode` at `6eae5136d69a6d77f6f31b5b58a394b86bf5e294` (PR 13)
- buildwarden/buildwarden-specs `feat/m3-relay-host-mode` at `0d4db46267bccee3d2a32aa046b25e3face9ec00` (PR 19), unchanged

Logs: `.scratch/session-m3-relay-host-mode-2/logs/` on the machine.

## Result: pass

| Command | Exit | Result |
|---|---|---|
| `cargo xtask conformance build` | 1 | relay staged, malformed launches refused, suites built; only the last step, `docker build ... buildwarden-relay:conformance`, refused (jeff is not in the docker group). That image feeds relay-oci alone, which the design does not name for this host. |
| `sudo env "PATH=$PATH" target/debug/xtask conformance run` | 1 | **relay-host: every case passes** (bootstrap-config 7, collector-inputs 11, collector-outputs 8, relay-claim 48 + 7 n/a, relay-guest-api 66 + 1 n/a); relay-container every case passes; relay-vm 139 of 140 (below); relay-oci fails for want of its image; appliance targets left out as designed |
| `sudo env "PATH=$PATH" target/debug/xtask conformance run -target relay-host`, 5 times | 0 each | every case passes each time: COLLIN-29 passed in all 6 relay-host runs, and no "answered 200 before the body ended" was logged |
| `cargo xtask parity build` | 0 | |
| `sudo env "PATH=$PATH" target/debug/xtask parity run` | 0 | vm pair and host pair: 76 records in 20 channels each, metadata validates, ledgers agree |

The design's linux-kvm cases, the five pinned suites against relay-host.toml and parity
on the host-mode pair, pass.

## Outside this host's cases: relay-vm, once

In the full run, bootstrap-config's "a relay serves the collector's bootstrap config byte
for byte and records it" (BOOTCFG-1, BOOTCFG-2) failed once against relay-vm:

    the ledger records the config as a GET's 200 body 1 times, want once for each of the 2 fetches; its records for /bootstrap: record 0: GET http://artifacts/bootstrap; record 2: GET http://artifacts/bootstrap

`conformance run -target relay-vm` five more times: exit 0, every case passed each time.
That makes 1 miss in 6 runs, in a target this host's cases do not include (CI's
`conformance` job runs it). It is filed as the idea `relay-vm-bootcfg-second-fetch-unrecorded`.
