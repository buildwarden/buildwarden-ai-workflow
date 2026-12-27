# driver-release: validate/macos-any at buildwarden cc59c6f33d55, driver-qemu 0aea97485ac4

Session `macbook.attended-20261227T190957Z`, 2026-12-27 19:11 to 19:12Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Both worktrees detached and clean at
the pushed heads, which had not moved at the end: buildwarden `cc59c6f33d551dc806005efb173471d66499f0fe` (PR 218) and
buildwarden-driver-qemu `0aea97485ac43e73882d2e8985995a9d03a7b8db` (PR 7). No sudo, no install.

## Result: pass

The five commands of buildwarden's `docs/development/testing.md`, "macOS", and `make build` and
`make test` in buildwarden-driver-qemu, whose `AGENTS.md` names no `macos-any` list. Each on its
first and only run at these heads, `GOFLAGS=-count=1`; conformance and the live tests ran beside
`make test`. None was left out or carried.

```
build: exit 0 in 1s
help: exit 0 in 0s
conf: exit 0 in 6s
live: exit 0 in 18s
test: exit 0 in 58s
driver-qemu-build: exit 0 in 2s
driver-qemu-test: exit 0 in 4s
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.098s
--- PASS: TestLiveClaimWithHostRoots (1.66s)
--- PASS: TestLiveRelayRefusesMalformed (14.65s)
--- PASS: TestLivePublishedRelease (0.60s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.015s

### net before 19:11:13Z
lo0 inet: 13
real	0m0.045s
HTTP/2 200 
utun: 6 bridge: 1
### net after 19:12:18Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
