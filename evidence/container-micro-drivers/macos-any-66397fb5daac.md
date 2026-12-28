# container-micro-drivers: validate/macos-any at buildwarden 66397fb5daac, driver-container d171420c1d6d

Session `macbook.attended-20261228T061317Z`, 2026-12-28, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple M5 Max,
macOS 27.2.1. Worktrees detached and clean at the pushed heads: buildwarden PR 221, buildwarden-driver-container PR 12.

## Result: **pass**

In both repositories `make build` and `make test` exit 0, with nothing cached and nothing failing. Also run in buildwarden:
the conformance target and the live tests of hostroots and relaysource; all pass.

```
build: exit 0 in 6s
help: exit 0 in 0s
conf: exit 0 in 9s
live: exit 0 in 17s
test: exit 0 in 59s
driver-container-build: exit 0 in 1s
driver-container-test: exit 0 in 33s
driver-container-test.log: ok 4, fail 0, cached 0
test.log: ok 40, fail 0, cached 0
bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
--- PASS: TestLiveRead (0.03s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.093s
--- PASS: TestLiveClaimWithHostRoots (1.72s)
--- PASS: TestLiveRelayRefusesMalformed (14.53s)
--- PASS: TestLivePublishedRelease (0.54s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	16.893s
### net before 06:13:35Z
lo0 inet: 13
real	0m0.017s
HTTP/2 200 
utun: 8 bridge: 1
### net after 06:15:14Z
lo0 inet: 13
real	0m0.038s
HTTP/2 200 
utun: 8 bridge: 1
```
