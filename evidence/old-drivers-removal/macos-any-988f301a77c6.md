# old-drivers-removal: validate/macos-any at buildwarden 988f301a77c6

Session `macbook.attended-20261229T023737Z`, 2026-12-29 02:37 to 02:47Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the pushed heads, which had not moved at the end:

- buildwarden `988f301a77c6bf8e68d8e471872b7afc4c528703` (PR 224)
- buildwarden-specs `1839dcf10eaf774ae9a2bcad4debdc6ef2c01f5c` (PR 35), prose alone, and buildwarden-relay
  `c0cf9759e403e551842764f20138fe099e90a549` (PR 35), `AGENTS.md` and `docs/` alone: nothing was run in these two

No sudo, no setting changed.

## Result: **pass**

The five commands of `docs/development/testing.md`, "macOS", as this head has them, each exit 0, with `GOFLAGS=-count=1`; conformance
and the live tests ran beside `make test`. The new live tests of a ledger that the released relay writes pass.

```
build: exit 0 in 1s
help: exit 0 in 1s
test: exit 0 in 31s
conf: exit 0 in 49s
live: exit 0 in 20s
test.log: ok 36, fail 0, cached 0
bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
driver-registry v0.1.0, conformance v0.3.0: 25 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk warden-client
--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.129s
--- PASS: TestLiveClaimWithHostRoots (1.91s)
--- PASS: TestLiveRelayRefusesMalformed (14.74s)
--- PASS: TestLiveLedger (0.43s)
--- PASS: TestLiveLedgerOfDownloads (0.63s)
--- PASS: TestLivePublishedRelease (0.98s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	18.860s
--- PASS: TestLiveDefaultRegistry (0.21s)
ok  	github.com/buildwarden/buildwarden/internal/drivers	0.654s
### net before 02:38:10Z
lo0 inet: 13
real	0m0.016s
HTTP/2 200 
utun: 8 bridge: 1
### net after 02:39:21Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1
```
