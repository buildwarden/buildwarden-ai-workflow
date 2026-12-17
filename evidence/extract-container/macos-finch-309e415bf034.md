# extract-container: validate/macos-finch at buildwarden-driver-container 309e415bf034

Session `macbook.20261217T124005Z` (unattended), worker
`host:macos-finch/macbook.20261217T124005Z`, 2026-12-17. Mac, Apple silicon
(arm64), finch with its VM `Running` (`finch vm status`). Worktree
`.scratch/buildwarden/buildwarden-driver-container/extract-container`, detached
at `origin/feat/extract-container` = `309e415` ("Adopt the container driver:
make targets, CI, docs and AGENTS.md"), the head build and review passed at.
Kit pin `github.com/buildwarden/buildwarden v0.7.0-dev.6`. Commands run from the
loop checkout's root; `W` stands for the worktree.

Result: **not complete; step given back**. Cases 3 and 5 could not run in
this session (see below).

## Repository's validation

```
make -C W test                       # exit 2 (first run, machine loaded by a concurrent qemu conformance run)
ok   .../cmd/warden-driver-container  3.348s
--- FAIL: TestDoctorReasksFinchOnlyWhenItTimedOut (2.81s)
    --- FAIL: TestDoctorReasksFinchOnlyWhenItTimedOut/Stopped (0.26s)
        finch_vm_test.go:606: finch ran "vm status\nvm status\n", want "vm status\n"
FAIL .../internal/container  56.482s

go -C W test -count=5 -run TestDoctorReasksFinchOnlyWhenItTimedOut ./internal/container/
                                     # exit 0
ok   .../internal/container  13.670s
```

The test sets the finch status timeout to 200 ms (`shortTimeouts(t,
200*time.Millisecond, 300*time.Millisecond)`) and expects the fake `finch`
script to answer `Stopped` within it; under load the script answered later,
doctor re-asked as designed for a timeout, and the test saw two calls. It
passes in isolation. A load-sensitive test, not a driver behaviour.

```
make -C W build warden               # exit 0
```

## Case 1: driver list and doctor — as expected

```
W/dist/warden driver list            # exit 0
container    *  .../extract-container/dist/warden-driver-container  beside warden

W/dist/warden doctor                 # exit 0
container runtime: finch
ok
```

## Case 2: default build — could not run (finch's VM stopped answering)

Context `.scratch/cases/extract-container/default/Containerfile`: `FROM
alpine:3.20`, `wget` of
`https://dl-cdn.alpinelinux.org/alpine/v3.20/releases/aarch64/latest-releases.yaml`.

```
W/dist/warden build -o .scratch/cases/extract-container/out/default --timeout 20m .scratch/cases/extract-container/default/Containerfile
                                     # exit 1, after about 20 minutes on the relay build
[warden] Build ID: jlka2hgu
[warden] Building relay from source...
[warden] Tearing down environment...
[warden] driver container: error building relay image: exit status 255
warden: build FAILED
[warden] ERROR: driver "container" (.../extract-container/dist/warden-driver-container): error building relay image: exit status 255
```

In the same window, finch itself failed with nothing of warden's involved:

```
finch ps -a                          # exit 255, after more than 120 s
mux_client_request_session: read from master failed: Broken pipe
kex_exchange_identification: read: Connection reset by peer

finch vm status                      # exit 0
Running

finch ps -a                          # exit 255, again, after the build ended
kex_exchange_identification: read: Connection reset by peer
```

finch's SSH control connection to its VM was reset while `vm status` still
said `Running`: every finch command fails with 255, which is the relay image
build's `exit status 255`. The machine's runtime, not the driver: the session
restarts nothing on the machine, so this and every later case could not run.

## Cases 3 to 8 — not run

- 3 (`warden shell` under `script(1)`) and 5 (SIGINT, SIGTERM, the driver and
  warden killed): the unattended allowlist (`native/settings.native.json`) has
  no `script`, `kill` or `ps`, and `native-run.sh` does not take them, so they
  cannot run in an unattended session at all.
- 4, 6, 7, 8: finch unreachable (case 2).
