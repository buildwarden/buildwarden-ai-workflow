# driver-auto-install: validate/macos-any at buildwarden c4e6d25aab5b

Session `macbook.attended-20261228T231044Z`, 2026-12-28 23:10 to 23:14Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktree detached and clean at the pushed head `c4e6d25aab5b6980dc1d701bf40aa3426b0a4616` (PR 223),
which had not moved at the end. No sudo and no setting changed.

## Result: **pass**

The five commands of `docs/development/testing.md`, "macOS", each exit 0, with `GOFLAGS=-count=1`; conformance and the live tests ran
beside `make test`. `TestLiveDefaultRegistry`, the new live test, read the registry at its address and passed.

```
build: exit 0 in 6s
help: exit 0 in 0s
conf: exit 0 in 50s
test: exit 0 in 59s
live: exit 0 in 19s
test.log: ok 40, fail 0, cached 0
bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
driver-registry v0.1.0, conformance v0.3.0: 25 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk warden-client
--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.144s
--- PASS: TestLiveClaimWithHostRoots (1.87s)
--- PASS: TestLiveRelayRefusesMalformed (14.73s)
--- PASS: TestLivePublishedRelease (0.66s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.03s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.421s
--- PASS: TestLiveDefaultRegistry (0.09s)
ok  	github.com/buildwarden/buildwarden/cmd/warden	1.255s
### net before 23:11:28Z
lo0 inet: 13
real	0m0.013s
HTTP/2 200 
utun: 8 bridge: 1
### net after 23:12:43Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 8 bridge: 1
```
