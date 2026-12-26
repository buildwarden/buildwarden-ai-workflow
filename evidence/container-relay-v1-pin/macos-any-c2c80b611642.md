# container-relay-v1-pin: validate/macos-any at driver-container c2c80b611642, buildwarden 68cdbb852d8a

Session `macbook.attended-20261226T223641Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing needed
Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end. No sudo, no install, no privacy setting changed.

- buildwarden-driver-container `c2c80b611642da792b60a2fce37356518405e43c` (PR 9)
- buildwarden `68cdbb852d8a8456788a2a47f8dfc1a5fa96f392` (PR 215)

## Result: **pass**

buildwarden's five Mac commands, then `make build` and `make test` in the driver, each on its
first and only run, `GOFLAGS=-count=1`; conformance and the live tests ran beside
buildwarden's `make test`:

```
build: exit 0 in 5s
help: exit 0 in 0s
conf: exit 0 in 8s
live: exit 0 in 18s
test: exit 0 in 59s
driver-container-build: exit 0 in 0s
driver-container-test: exit 0 in 59s
driver-container-test.log: ok 3, fail 0, cached 0
test.log: ok 38, fail 0, cached 0

bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
--- PASS: TestLiveRead (0.03s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.107s
--- PASS: TestLiveClaimWithHostRoots (1.85s)
--- PASS: TestLiveRelayRefusesMalformed (14.66s)
--- PASS: TestLivePublishedRelease (0.65s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.287s

### net before 22:37:16Z
lo0 inet: 13
real	0m0.014s
HTTP/2 200 
utun: 6 bridge: 1
### net after 22:39:19Z
lo0 inet: 13
real	0m0.030s
HTTP/2 200 
utun: 6 bridge: 1
```
