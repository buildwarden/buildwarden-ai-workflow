# round-proof: validate/macos-any at buildwarden 706f88bb7702

Session `macbook.attended-20270102T021235Z`, 2027-01-02 02:12 to 02:17Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple M5 Max,
macOS 27.2.1. Worktree detached and clean at the pushed head `706f88bb770259d8621cb395ffbb7fdc4a951715` (PR 231), which had not moved at
the end. No sudo, no install, no setting changed.

## Result: **pass**

The five commands of testing.md, "macOS", each exit 0; `make test` has 36 packages ok, none failed and none cached.

```
build: exit 0 in 2s
help: exit 0 in 0s
test: exit 0 in 32s
conf: exit 0 in 49s
live: exit 0 in 22s
test.log: ok 36, fail 0, cached 0
bootstrap-config v0.2.0, conformance v0.3.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.2.0, conformance v0.3.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 0 passed, 0 failed, 0 not applicable
driver-registry v0.1.0, conformance v0.3.0: 25 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk warden-client
--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.139s
--- PASS: TestLiveClaimWithHostRoots (2.11s)
--- PASS: TestLiveRelayRefusesMalformed (15.14s)
--- PASS: TestLiveLedger (0.85s)
--- PASS: TestLiveLedgerOfDownloads (1.11s)
--- PASS: TestLivePublishedRelease (0.79s)
--- PASS: TestLiveMacRelay (0.38s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	20.533s
--- PASS: TestLiveDefaultRegistry (0.09s)
ok  	github.com/buildwarden/buildwarden/internal/drivers	0.541s
```
