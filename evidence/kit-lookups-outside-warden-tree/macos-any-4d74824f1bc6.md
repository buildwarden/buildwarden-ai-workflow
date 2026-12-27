# kit-lookups-outside-warden-tree: validate/macos-any at driver-qemu 4d74824f1bc6, buildwarden 201d23564238

Session `macbook.attended-20261226T234135Z`, 2026-12-26 23:41Z to 2026-12-27 00:10Z, in the Claude desktop app over Remote
Control; nothing needed Jeff. Mac, Apple M5 Max (18 CPUs), macOS 27.2.1, darwin/arm64.
Worktrees detached and clean at the pushed heads, which had not moved at the end:

- buildwarden `201d23564238e0aae80d07d376c1ed095d034d3d` (PR 216)
- buildwarden-driver-qemu `4d74824f1bc6eae46d11657743893b92219dcb60` (PR 6), kit pin `v0.7.0-dev.9.0.20261226224741-bd4a0daf625b`

No sudo, no install.

## Result: **pass**

buildwarden's five Mac commands, then `make build` and `make test` in the driver, each on its
first and only run, `GOFLAGS=-count=1`; conformance and the live tests ran beside
buildwarden's `make test`:

```
build: exit 0 in 4s
help: exit 0 in 1s
conf: exit 0 in 7s
live: exit 0 in 18s
test: exit 0 in 58s
driver-qemu-build: exit 0 in 8s
driver-qemu-test: exit 0 in 3s
driver-qemu-test.log: ok 5, fail 0, cached 0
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.132s
--- PASS: TestLiveClaimWithHostRoots (1.36s)
--- PASS: TestLiveRelayRefusesMalformed (14.66s)
--- PASS: TestLivePublishedRelease (0.80s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	16.962s

### net before 23:43:23Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 23:44:37Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
