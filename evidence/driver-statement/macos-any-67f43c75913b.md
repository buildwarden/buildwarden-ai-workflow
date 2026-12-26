# driver-statement: validate/macos-any at buildwarden 67f43c75913b

Session `macbook.attended-20261226T210932Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing needed
Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end. Unprivileged, no install.

- buildwarden `67f43c75913b88577f657231869b2ff367099da0` (PR 214)
- buildwarden-driver-container `56d2c17009151de95cf167afb312796946666e27` (PR 8)
- buildwarden-driver-qemu `2fd9e18015ca3d862b07874db71f9623ae59def0` (PR 5)

## Result: **pass**

buildwarden's five Mac commands, then `make build` and `make test` in each driver, each on
its first and only run, `GOFLAGS=-count=1`; conformance and the live tests ran beside
buildwarden's `make test`:

```
build: exit 0 in 4s
help: exit 0 in 0s
conf: exit 0 in 8s
live: exit 0 in 17s
test: exit 0 in 58s
driver-container-build: exit 0 in 1s
driver-container-test: exit 0 in 58s
driver-qemu-build: exit 0 in 1s
driver-qemu-test: exit 0 in 4s
driver-container-test.log: ok 3, fail 0, cached 0
driver-qemu-test.log: ok 4, fail 0, cached 0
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.131s
--- PASS: TestLiveClaimWithHostRoots (1.34s)
--- PASS: TestLiveRelayRefusesMalformed (14.40s)
--- PASS: TestLivePublishedRelease (0.50s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	16.387s

### net before 21:10:57Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 21:13:03Z
lo0 inet: 13
real	0m0.052s
HTTP/2 200 
utun: 6 bridge: 1
```
