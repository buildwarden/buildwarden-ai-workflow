# executor-initialize-conformance: validate/macos-any at buildwarden 084d2fbc738a

Session `macbook.attended-20261230T164446Z`, 2026-12-30 16:45 to 18:00Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the pushed heads, which had not moved at the end:

- buildwarden `084d2fbc738a2b3c090a9b65ff284b3884179388` (PR 226)
- buildwarden-driver-vz `8fa5220b2c505d7dec3abecaeb2b291246e2be41` (PR 9)
- buildwarden-specs `144c4ab696eec161fa356505f531a01e1988b41c` (PR 37): no case of the design runs in it here

No sudo, no setting changed on the Mac.

## Result: **pass**

The five commands of `docs/development/testing.md`, "macOS", each exit 0, with `GOFLAGS=-count=1`.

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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.154s
--- PASS: TestLiveClaimWithHostRoots (2.10s)
--- PASS: TestLiveRelayRefusesMalformed (14.89s)
--- PASS: TestLiveLedger (0.67s)
--- PASS: TestLiveLedgerOfDownloads (0.89s)
--- PASS: TestLivePublishedRelease (1.03s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	19.750s
--- PASS: TestLiveDefaultRegistry (0.21s)
ok  	github.com/buildwarden/buildwarden/internal/drivers	0.674s
### net before 16:45:13Z
lo0 inet: 13
real	0m0.024s
HTTP/2 200 
utun: 8 bridge: 1
### net after 16:46:27Z
lo0 inet: 13
real	0m0.041s
HTTP/2 200 
utun: 8 bridge: 1
```
