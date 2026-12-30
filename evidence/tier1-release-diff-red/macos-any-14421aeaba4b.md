# tier1-release-diff-red: validate/macos-any at buildwarden 14421aeaba4b

Session `macbook.attended-20261230T183239Z`, 2026-12-30 18:32 to 18:34Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple M5 Max,
macOS 27.2.1, darwin/arm64. Worktree detached and clean at buildwarden `14421aeaba4b9561e31f9331bdb0f8a81b6cf015` (PR 227), which had
not moved at the end. No sudo, no setting changed on the Mac.

## Result: **pass**

The five commands of `docs/development/testing.md`, "macOS", `make build` and `make test` among them, each exit 0, with
`GOFLAGS=-count=1`. The style check that the branch fixes is not part of them and was not run here.

```
build: exit 0 in 2s
help: exit 0 in 0s
test: exit 0 in 33s
conf: exit 0 in 50s
live: exit 0 in 21s
test.log: ok 36, fail 0, cached 0
bootstrap-config v0.2.0, conformance v0.3.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.2.0, conformance v0.3.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
driver-registry v0.1.0, conformance v0.3.0: 25 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk warden-client
--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.150s
--- PASS: TestLiveClaimWithHostRoots (2.22s)
--- PASS: TestLiveRelayRefusesMalformed (14.98s)
--- PASS: TestLiveLedger (0.78s)
--- PASS: TestLiveLedgerOfDownloads (0.97s)
--- PASS: TestLivePublishedRelease (1.03s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	20.135s
--- PASS: TestLiveDefaultRegistry (0.09s)
ok  	github.com/buildwarden/buildwarden/internal/drivers	0.537s
### net before 18:32:44Z
lo0 inet: 13
real	0m0.018s
HTTP/2 200 
utun: 8 bridge: 1
### net after 18:33:57Z
lo0 inet: 13
real	0m0.031s
HTTP/2 200 
utun: 8 bridge: 1
```
