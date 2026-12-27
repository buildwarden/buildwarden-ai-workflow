# driver-selection: validate/macos-any at buildwarden aac35786c28a

Session `macbook.attended-20261227T075225Z`, 2026-12-27, in the Claude desktop app over Remote Control; nothing needed Jeff.
Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktree detached and clean at the pushed head,
which had not moved at the end: buildwarden `aac35786c28a403e32e8453fa9cb210574e9b1c2` (PR 217). No sudo, no install, no privacy
setting changed.

## Result: pass

The five commands of `docs/development/testing.md`, "macOS", each on its first and only run,
`GOFLAGS=-count=1`; conformance and the live tests ran beside `make test`. None was left out.

```
build: exit 0 in 1s
help: exit 0 in 0s
conf: exit 0 in 7s
live: exit 0 in 17s
test: exit 0 in 59s
test.log: ok 38, fail 0, cached 0

bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.119s
--- PASS: TestLiveClaimWithHostRoots (1.62s)
--- PASS: TestLiveRelayRefusesMalformed (14.57s)
--- PASS: TestLivePublishedRelease (0.49s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	16.794s

### net before 07:52:48Z
lo0 inet: 13
real	0m0.015s
HTTP/2 200 
utun: 6 bridge: 1
### net after 07:53:48Z
lo0 inet: 13
real	0m0.049s
HTTP/2 200 
utun: 6 bridge: 1
```
