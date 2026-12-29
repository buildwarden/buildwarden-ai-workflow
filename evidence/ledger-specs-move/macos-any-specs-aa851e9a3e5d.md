# ledger-specs-move: validate/macos-any at buildwarden-specs aa851e9a3e5d

Session `macbook.attended-20261229T223912Z`, 2026-12-29 22:39 to 22:41Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached at the pushed heads, which had not moved at the end, and clean after every command:

- buildwarden `dbe5c90d5ed285fa37e977b6b36b69379c5b3a81` (PR 225), as in the round before (`macos-any-dbe5c90d5ed2.md`)
- buildwarden-specs `aa851e9a3e5d07a27e8c0a796a48d226067a3206` (PR 36): since that round, `README.md` alone
- buildwarden-relay `7a1b288fd37e7416064a743ecdbfa38aa14aed60` (PR 36): since that round, a comment and a flag's help text in
  `parity/driver/main.go`. The design gives it no case here, and none was run

No sudo, no setting changed.

## Result: **pass**

The whole suite ran again and nothing was carried: LOOP.md lets a host carry cases only over a change under its own
`native.checks`, which a README is not.

| Case | Seen |
|---|---|
| The five commands of `docs/development/testing.md`, "macOS" | each exit 0, with `GOFLAGS=-count=1`; conformance and the live tests ran beside `make test` |
| `make check-ledger` in buildwarden-specs | exit 0 |
| the same with `INTO=program/componentization PROGRAM=1`, as its CI calls it for the trunk | exit 0 |

The pin scripts, run by themselves in the round before, are buildwarden's and unchanged; they were not run by themselves again.

```
build: exit 0 in 0s
help: exit 0 in 0s
test: exit 0 in 31s
conf: exit 0 in 45s
live: exit 0 in 22s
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.150s
--- PASS: TestLiveClaimWithHostRoots (2.05s)
--- PASS: TestLiveRelayRefusesMalformed (14.97s)
--- PASS: TestLiveLedger (0.75s)
--- PASS: TestLiveLedgerOfDownloads (1.02s)
--- PASS: TestLivePublishedRelease (1.08s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	20.013s
--- PASS: TestLiveDefaultRegistry (0.22s)
ok  	github.com/buildwarden/buildwarden/internal/drivers	0.672s
### net before 22:39:20Z
lo0 inet: 13
real	0m0.021s
HTTP/2 200 
utun: 8 bridge: 1
### net after 22:40:27Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 8 bridge: 1
$ make check-ledger
go vet: build-ledger
go vet: metadata-artifact
go vet: metadata-environment
go vet: metadata-environment-container
go vet: metadata-http-body
go vet: metadata-http-headers
go vet: metadata-http-open
go vet: metadata-redacted
go vet: environment-oci-image
go vet: environment-vm-disk-chain
go vet, go test: ledgercheck
ok  	github.com/buildwarden/buildwarden-specs/ledgercheck	5.582s
ledgercheck docs: ok
ledgercheck pairs: ok
ledgercheck release: ok
exit 0
$ make check-ledger INTO=program/componentization PROGRAM=1
go vet: build-ledger
go vet: metadata-artifact
go vet: metadata-environment
go vet: metadata-environment-container
go vet: metadata-http-body
go vet: metadata-http-headers
go vet: metadata-http-open
go vet: metadata-redacted
go vet: environment-oci-image
go vet: environment-vm-disk-chain
go vet, go test: ledgercheck
ok  	github.com/buildwarden/buildwarden-specs/ledgercheck	5.486s
ledgercheck docs: ok
ledgercheck pairs: ok
ledgercheck release: ok
exit 0
```
