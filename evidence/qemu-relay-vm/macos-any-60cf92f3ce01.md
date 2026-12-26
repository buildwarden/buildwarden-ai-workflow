# qemu-relay-vm: validate/macos-any at buildwarden-driver-qemu 60cf92f3ce01, buildwarden 955c5e2ced36

Session `macbook.attended-20261226T034628Z`, 2026-12-26, in the Claude desktop app over Remote Control;
nothing needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees
detached and clean at the pushed heads, which had not moved at the end:
buildwarden-driver-qemu `60cf92f3ce01dcc1e68aca52f58cd286a225756f` (PR 4), buildwarden
`955c5e2ced36bfe69f7cb906cad19688aebd1f13` (PR 208). Unprivileged, no install, no
container runtime; `caffeinate -i -s`, `GOFLAGS=-count=1`, nothing cached.

## Result: **pass**

buildwarden's five commands of `docs/development/testing.md`, "macOS", then the
driver's `make build` and `make test`, each on its first and only run.
Conformance and the live tests ran beside buildwarden's `make test`:

```
build: exit 0 in 5s
help: exit 0 in 1s
conf: exit 0 in 6s
live: exit 0 in 18s
test: exit 0 in 58s
driver-qemu-build: exit 0 in 1s
driver-qemu-test: exit 0 in 3s
driver-qemu-test.log: ok 4, fail 0, cached 0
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
--- PASS: TestLiveClaimWithHostRoots (1.92s)
--- PASS: TestLiveRelayRefusesMalformed (14.74s)
--- PASS: TestLivePublishedRelease (0.83s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.629s

### net before 04:08:56Z
lo0 inet: 13
real	0m0.019s
HTTP/2 200 
utun: 6 bridge: 1
### net after 04:10:04Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
