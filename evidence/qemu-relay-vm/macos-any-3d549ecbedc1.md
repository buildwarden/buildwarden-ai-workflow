# qemu-relay-vm: validate/macos-any at driver-qemu 3d549ecbedc1, buildwarden 48a0133a7dfb

Session `macbook.attended-20261225T200009Z`, 2026-12-25, in the Claude desktop app over Remote Control;
nothing needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, `go1.26.5 darwin/arm64`.
Worktrees detached and clean at the pushed heads: buildwarden-driver-qemu
`3d549ecbedc18ac65c7144eb59acad254151e370` (PR 4), buildwarden
`48a0133a7dfbe01e9ce25dd84f4d606b4a70fd7f` (PR 208). Unprivileged, no install, no
container runtime; `caffeinate -i -s`, `GOFLAGS=-count=1`, nothing cached.

## Result: **pass**

buildwarden's five commands (`docs/development/testing.md`, "macOS"; prefix
`b-`) and the driver's `make build` and `make test` (`q-`), each on its only
run; the two `make test` runs one after the other:

```
b-build: exit 0 in 5s
b-help: exit 0 in 0s
q-build: exit 0 in 2s
b-conf: exit 0 in 9s
b-live: exit 0 in 18s
b-test: exit 0 in 59s
q-test: exit 0 in 3s

ok  	github.com/buildwarden/buildwarden-driver-qemu/cmd/warden-driver-qemu	0.171s
ok  	github.com/buildwarden/buildwarden-driver-qemu/internal/qemu	2.900s
ok  	github.com/buildwarden/buildwarden-driver-qemu/tools/build-link	0.540s
ok  	github.com/buildwarden/buildwarden-driver-qemu/tools/build-vm	0.142s
buildwarden make test: 38 packages ok

bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk

--- PASS: TestLiveRead (0.03s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.111s
--- PASS: TestLiveClaimWithHostRoots (1.91s)
--- PASS: TestLiveRelayRefusesMalformed (14.85s)
--- PASS: TestLivePublishedRelease (0.87s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.765s

### net before 20:00:40Z
lo0 inet: 13
real	0m0.018s
HTTP/2 200 
utun: 6 bridge: 1
### net after 20:01:49Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
