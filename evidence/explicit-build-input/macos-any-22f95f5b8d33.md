# explicit-build-input: validate/macos-any at buildwarden 22f95f5b8d33

Session `macbook.attended-20261227T203409Z`, 2026-12-27 20:36 to 20:39Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end: buildwarden `22f95f5b8d33fe2429e4bcf396938223f26db017` (PR 219),
buildwarden-driver-container `5dc5cebc8de1c2d094326bfceeabb015c90a1b60` (PR 11), buildwarden-driver-qemu
`230d77fbd265f14b5116c4dd3843ee05c6054583` (PR 8). Both drivers pin that buildwarden head. No sudo, no install.

## Result: pass

The five commands of buildwarden's `docs/development/testing.md`, "macOS", and `make build` and
`make test` in both driver repositories, each exit 0 on its first and only run at these heads,
`GOFLAGS=-count=1`; conformance and the live tests ran beside buildwarden's `make test`.

```
build: exit 0 in 4s
help: exit 0 in 1s
conf: exit 0 in 8s
live: exit 0 in 17s
test: exit 0 in 57s
driver-container-build: exit 0 in 1s
driver-container-test: exit 0 in 58s
driver-qemu-build: exit 0 in 3s
driver-qemu-test: exit 0 in 4s
driver-container-test.log: ok 4, fail 0, cached 0
driver-qemu-test.log: ok 6, fail 0, cached 0
test.log: ok 39, fail 0, cached 0

bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
--- PASS: TestLiveRead (0.03s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.116s
--- PASS: TestLiveClaimWithHostRoots (1.36s)
--- PASS: TestLiveRelayRefusesMalformed (14.61s)
--- PASS: TestLivePublishedRelease (0.50s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	16.580s

### net before 20:36:59Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
### net after 20:39:07Z
lo0 inet: 13
real	0m0.035s
HTTP/2 200 
utun: 6 bridge: 1
```
