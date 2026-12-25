# trailing-download-timeout: validate/macos-any at buildwarden f15996d190df

Session `macbook.attended-20261225T174735Z`, 2026-12-25, in the Claude desktop app over Remote Control;
nothing needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, `go1.26.5 darwin/arm64`.
Worktree detached and clean at the pushed head, unchanged through the run:
buildwarden `f15996d190df8ae8794ddc76cffc332ecc0552f9` (PR 206).
The item's other heads, which its design gives no Mac command: buildwarden-relay
`2c6d67565e6d5bc057ee06b46a475333389101cc`, buildwarden-specs
`501a8ceb957e671621556f25fe5852a405819221`.
Their worktrees were added after the run, as `wf` asks for one per repository to
mark; the mark is by session `macbook.attended-20261225T175157Z`, and buildwarden's head had not moved.
Unprivileged, no install, no container runtime; under `caffeinate -i -s` and
`GOFLAGS=-count=1`, so no test result came from Go's cache.

## Result: **pass**

The five commands of `docs/development/testing.md`, "macOS", the live tests
in the unattended form through `native/native-run.sh` (they only read the
keychains):

```
build: exit 0 in 4s
help: exit 0 in 0s
conf: exit 0 in 8s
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
--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.146s
--- PASS: TestLiveClaimWithHostRoots (1.68s)
--- PASS: TestLiveRelayRefusesMalformed (14.89s)
--- PASS: TestLivePublishedRelease (0.74s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.457s
```

## A first `make test` that failed, from how it was run

The first `make test` exited 2. It ran at the same time as the one of the
other item in this session (relay-vm-footprint and trailing-download-timeout
side by side, to save time). Only driver/hyperv failed, in these tests:

```
--- FAIL: TestPrepareBaseFailsWithoutDone (0.01s)
        prepare_test.go:196: err = a Hyper-V image prepare is already running, want it to mention "register warden-run: boom"
        prepare_test.go:196: err = a Hyper-V image prepare is already running, want it to mention "last guest state \"running:defender\""
        prepare_test.go:196: err = a Hyper-V image prepare is already running, want it to mention "disappeared"
--- FAIL: TestPrepareBaseTimesOut (0.01s)
    prepare_test.go:221: err = a Hyper-V image prepare is already running, want a timeout
--- FAIL: TestPrepareBaseExclusive (0.00s)
    prepare_test.go:229: taking the prepare lock: false <nil>
--- FAIL: TestPrepareBaseNeedsBase (0.00s)
    prepare_test.go:244: err = a Hyper-V image prepare is already running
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
