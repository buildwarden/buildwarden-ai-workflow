# vz-relay-vm: validate/macos-any at buildwarden-driver-vz 7979ee601dd7, buildwarden e93b8e16e60d

Session `macbook.attended-20261226T044011Z`, 2026-12-26, in the Claude desktop app over Remote Control;
nothing needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees
detached and clean at the pushed heads, which had not moved at the end:
buildwarden-driver-vz `7979ee601dd7233f979f7b8ea82893e34421a11c` (PR 4), buildwarden
`e93b8e16e60dabf2a555df621ce7968ca09e86a4` (PR 210). Unprivileged, no install, no
container runtime; `caffeinate -i -s`, `GOFLAGS=-count=1`, nothing cached.

## Result: **pass**

buildwarden's five commands of `docs/development/testing.md`, "macOS", then the
driver's `make build` and `make test`, each on its first and only run.
Conformance and the live tests ran beside buildwarden's `make test`:

```
build: exit 0 in 1s
help: exit 0 in 0s
conf: exit 0 in 5s
live: exit 0 in 19s
test: exit 0 in 58s
driver-vz-build: exit 0 in 0s
driver-vz-test: exit 0 in 3s
driver-vz-test.log: ok 5, fail 0, cached 0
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.096s
--- PASS: TestLiveClaimWithHostRoots (1.86s)
--- PASS: TestLiveRelayRefusesMalformed (14.77s)
--- PASS: TestLivePublishedRelease (0.96s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.728s

### net before 04:40:17Z
lo0 inet: 13
real	0m0.018s
HTTP/2 200 
utun: 6 bridge: 1
### net after 04:41:20Z
lo0 inet: 13
real	0m0.087s
HTTP/2 200 
utun: 6 bridge: 1
```
