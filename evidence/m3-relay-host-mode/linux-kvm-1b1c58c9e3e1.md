# m3-relay-host-mode: validate/linux-kvm at buildwarden-relay 1b1c58c9e3e1

## Session

Attended, with Jeff, as `linux-amd64-tester1.attended-20261220T202444Z`, 2026-12-20, after the unattended tick gave the step
back (no cargo allow rule; `sudo env` denied on this machine). Machine linux-amd64-tester1:
Linux 6.8.0-155-generic x86_64, cargo/rustc 1.100.1, rustup 1.29.3, go1.27.5.
Worktrees, detached and clean before and after:

- buildwarden/buildwarden-relay `feat/m3-relay-host-mode` at `1b1c58c9e3e12e853693e75bdcdc1a00f3567b03` (PR 13)
- buildwarden/buildwarden-specs `feat/m3-relay-host-mode` at `0d4db46267bc` (PR 19)

Logs: `.scratch/session-m3-relay-host-mode/logs/` on the machine.

## Result: fail, COLLIN-29 against relay-host intermittently

Commands as CONTRIBUTING.md gives them, from the relay worktree:

| Command | Exit | Result |
|---|---|---|
| `cargo xtask conformance build` | 1 | relay staged, suites built; the last step, `docker build ... --tag buildwarden-relay:conformance`, refused: jeff cannot reach the rootful docker socket (not in the docker group). It only feeds relay-oci, which this item's design does not name. |
| `sudo env "PATH=$PATH" target/debug/xtask conformance run` | 1 | relay-host 139 of 140 passed (collector-inputs 10/11: COLLIN-29); relay-vm and relay-container every case passed; relay-oci every case failed (no image, above); appliance targets left out as designed |
| `sudo env "PATH=$PATH" target/debug/xtask conformance run -target relay-host` (3 times) | 0, 1, 0 | run 2: COLLIN-29 again; runs 1 and 3 every case passed (7, 11, 8, 48, 66) |
| `cargo xtask parity build` | 0 | |
| `sudo env "PATH=$PATH" target/debug/xtask parity run` | 0 | vm pair and host pair: 76 records in 20 channels each, metadata validates, ledgers agree |

The failing case, collector-inputs v0.2.0 "a relay sends a context path as the build gave
it, and reads a listing only by Warden-Context: list" (COLLIN-29), failed in 2 of 4 runs
against relay-host, on a different context file each time:

    the build's GET http://cwd/plain.txt was answered 404, "text/plain", "not found: plain.txt\n"; want 200, application/octet-stream, "no kind\n"
    WARN collector: /v1/context/plain.txt: the collector answered 200 before the body ended

    the build's GET http://cwd/.warden/d.txt was answered 404, "text/plain", "not found: .warden/d.txt\n"; want 200, application/octet-stream, "d\n"
    WARN collector: /v1/context/.warden/d.txt: the collector answered 200 before the body ended

So, now and then, the host-mode relay reads the harness collector's complete 200 reply to
a context fetch as cut short, and serves the build 404. The same case passed against
relay-vm and relay-container in the full run. Every other relay-host case, and the parity
host pair, passed in every run.
