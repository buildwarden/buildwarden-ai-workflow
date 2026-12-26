# vz-relay-vm: validate/macos-any at buildwarden-driver-vz 9a2b2ef75c89, buildwarden 418f05e84389

Session `macbook.attended-20261226T034628Z`, 2026-12-26, in the Claude desktop app over Remote Control;
nothing needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees
detached and clean at the pushed heads, which had not moved at the end:
buildwarden-driver-vz `9a2b2ef75c89e1580b4c32557a73c448a78c0e7f` (PR 4), buildwarden
`418f05e84389edd700a46ddac4a1d4b5351e0e1b` (PR 210). Unprivileged, no install, no
container runtime; `caffeinate -i -s`, `GOFLAGS=-count=1`, nothing cached.

## Result: **pass**

buildwarden's five commands of `docs/development/testing.md`, "macOS", then the
driver's `make build` and `make test`, each on its first and only run.
Conformance and the live tests ran beside buildwarden's `make test`:

```
build: exit 0 in 4s
help: exit 0 in 0s
conf: exit 0 in 9s
live: exit 0 in 18s
test: exit 0 in 60s
driver-vz-build: exit 0 in 2s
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.118s
--- PASS: TestLiveClaimWithHostRoots (1.89s)
--- PASS: TestLiveRelayRefusesMalformed (14.84s)
--- PASS: TestLivePublishedRelease (0.88s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.746s

### net before 03:46:36Z
lo0 inet: 13
real	0m0.019s
HTTP/2 200 
utun: 6 bridge: 1
### net after 03:47:46Z
lo0 inet: 13
real	0m0.046s
HTTP/2 200 
utun: 6 bridge: 1
```
