# driver-selection: validate/macos-any at buildwarden af57807daf3b

Session `macbook.attended-20261226T234135Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing needed
Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktree detached and clean at the
pushed head, which had not moved at the end: buildwarden `af57807daf3b818740e148fbdedfdce057462a66`
(PR 217). No sudo, no install, no privacy setting changed.

## Result: **pass**

buildwarden's five Mac commands, each on its first and only run, `GOFLAGS=-count=1`;
conformance and the live tests ran beside `make test`:

```
build: exit 0 in 4s
help: exit 0 in 0s
conf: exit 0 in 8s
live: exit 0 in 18s
test: exit 0 in 60s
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.119s
--- PASS: TestLiveClaimWithHostRoots (1.65s)
--- PASS: TestLiveRelayRefusesMalformed (14.64s)
--- PASS: TestLivePublishedRelease (0.51s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	16.929s

### net before 23:42:18Z
lo0 inet: 13
real	0m0.014s
HTTP/2 200 
utun: 6 bridge: 1
### net after 23:43:23Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
