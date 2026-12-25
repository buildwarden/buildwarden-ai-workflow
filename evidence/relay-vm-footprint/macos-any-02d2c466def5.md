# relay-vm-footprint: validate/macos-any at buildwarden 02d2c466def5

Session `macbook.attended-20261225T174735Z`, 2026-12-25, in the Claude desktop app over Remote Control;
nothing needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, `go1.26.5 darwin/arm64`.
Worktree detached and clean at the pushed head, unchanged through the run:
buildwarden `02d2c466def52a0de408c3d5e2b436347548e2a1` (PR 207).
Unprivileged, no install, no container runtime; under `caffeinate -i -s` and
`GOFLAGS=-count=1`, so no test result came from Go's cache.

## Result: **pass**

The five commands of `docs/development/testing.md`, "macOS", the live tests
in the unattended form through `native/native-run.sh` (they only read the
keychains):

```
build: exit 0 in 4s
help: exit 0 in 1s
conf: exit 0 in 10s
live: exit 0 in 18s
test, run alone: exit 0 in 57s; 38 packages ok, none cached
```

`make conformance TARGETS=collector-disk`:

```
bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
```

Live tests:

```
--- PASS: TestLiveRead (0.03s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.110s
--- PASS: TestLiveClaimWithHostRoots (2.00s)
--- PASS: TestLiveRelayRefusesMalformed (14.78s)
--- PASS: TestLivePublishedRelease (0.88s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.784s
```

## A first `make test` that failed, from how it was run

The first `make test` exited 2. It ran at the same time as the one of the
other item in this session (relay-vm-footprint and trailing-download-timeout
side by side, to save time). Only driver/hyperv failed, in these tests:

```
--- FAIL: TestPrepareBaseRecordsActivePreparedLayer (0.00s)
    prepare_test.go:105: prepareBase: a Hyper-V image prepare is already running
--- FAIL: TestPrepareBaseFailsWithoutDone (0.00s)
        prepare_test.go:196: err = a Hyper-V image prepare is already running, want it to mention "register warden-run: boom"
        prepare_test.go:196: err = a Hyper-V image prepare is already running, want it to mention "last guest state \"running:defender\""
        prepare_test.go:196: err = a Hyper-V image prepare is already running, want it to mention "disappeared"
```

Those tests take the image-prepare host lock, one file per user
(`driver/hostlock.go`: `<user cache>/buildwarden/locks`), so two suites on one
machine find it held by each other. The branch changes nothing in
driver/hyperv or the lock. Run again alone, the whole suite passed, as above.
Two `make test` runs of buildwarden must not overlap on one machine.

## Network state

```
### net before 17:48:03Z
lo0 inet: 13
real	0m0.018s
HTTP/2 200 
utun: 6 bridge: 1
### net after 17:49:10Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
