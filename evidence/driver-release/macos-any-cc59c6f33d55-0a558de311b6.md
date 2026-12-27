# driver-release: validate/macos-any at buildwarden cc59c6f33d55, driver-qemu 0a558de311b6

Session `macbook.attended-20261227T173311Z`, 2026-12-27 17:34 to 17:36Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Both worktrees detached and clean at
the pushed heads: buildwarden `cc59c6f33d551dc806005efb173471d66499f0fe` (PR 218) and buildwarden-driver-qemu `0a558de311b625a38779f1b38f133696c3ee2840`
(PR 7). No sudo, no install.

## Result: pass

The five commands of buildwarden's `docs/development/testing.md`, "macOS", and `make build` and
`make test` in buildwarden-driver-qemu, whose `AGENTS.md` names no `macos-any` list. Each on its
first and only run at these heads, `GOFLAGS=-count=1`; conformance and the live tests ran beside
`make test`. None was left out, and none carried from the pass at driver-qemu dd19ffde6640.

```
build: exit 0 in 1s
help: exit 0 in 0s
conf: exit 0 in 5s
live: exit 0 in 18s
test: exit 0 in 57s
driver-qemu-build: exit 0 in 3s
driver-qemu-test: exit 0 in 3s
driver-qemu-test.log: ok 6, fail 0, cached 0
test.log: ok 39, fail 0, cached 0

bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.104s
--- PASS: TestLiveClaimWithHostRoots (1.60s)
--- PASS: TestLiveRelayRefusesMalformed (14.56s)
--- PASS: TestLivePublishedRelease (0.53s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	16.795s

### net before 17:34:26Z
lo0 inet: 13
real	0m0.052s
HTTP/2 200 
utun: 6 bridge: 1
### net after 17:35:31Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
```
