# ledger-specs-move: validate/macos-any at buildwarden dbe5c90d5ed2

Session `macbook.attended-20261229T221917Z`, 2026-12-29 22:19 to 22:22Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached at the pushed heads, which had not moved at the end, and clean after every command:

- buildwarden `dbe5c90d5ed285fa37e977b6b36b69379c5b3a81` (PR 225)
- buildwarden-specs `25ff1761548ec1b548cf4b9500a9c46ae5f15bf8` (PR 36)
- buildwarden-relay `60065f62d84655e58f80a9fc88f4add2b508108c` (PR 36): the design gives it no case here, and none was run

No sudo, no setting changed.

## Result: **pass**

| Case | Seen |
|---|---|
| The five commands of `docs/development/testing.md`, "macOS" | each exit 0, with `GOFLAGS=-count=1`; conformance and the live tests ran beside `make test`. `TestLiveLedger` passes against the pinned schemas |
| `make check-ledger` in buildwarden-specs | exit 0 |
| the same as its CI calls it for the trunk, `INTO=program/componentization PROGRAM=1` | exit 0 (its tests from Go's cache, from the run above) |

Beyond the design's cases, the pin scripts were run by themselves with macOS's own `/bin/sh`, `sed`, `awk`, `make` and `jq`:

- `GITHUB_BASE_REF=program/componentization sh tools/conformance/check-pins.sh`: exit 0. It runs `pin-specs.sh`, which wrote the pins again
  as they are committed, so no file changed.
- The same with `GITHUB_BASE_REF=main`: exit 1, as the script says it must, since the ledger's ten pins name a commit and other pins
  are pre-releases.

```
build: exit 0 in 2s
help: exit 0 in 1s
test: exit 0 in 33s
conf: exit 0 in 49s
live: exit 0 in 23s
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.157s
--- PASS: TestLiveClaimWithHostRoots (2.38s)
--- PASS: TestLiveRelayRefusesMalformed (15.00s)
--- PASS: TestLiveLedger (2.08s)
--- PASS: TestLiveLedgerOfDownloads (1.03s)
--- PASS: TestLivePublishedRelease (1.23s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	21.898s
--- PASS: TestLiveDefaultRegistry (0.21s)
ok  	github.com/buildwarden/buildwarden/internal/drivers	0.673s
### net before 22:19:32Z
lo0 inet: 13
real	0m0.022s
HTTP/2 200 
utun: 8 bridge: 1
### net after 22:20:47Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1
```

make check-ledger:

```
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
go: downloading golang.org/x/text v0.14.0
ok  	github.com/buildwarden/buildwarden-specs/ledgercheck	5.699s
ledgercheck docs: ok
ledgercheck pairs: ok
ledgercheck release: ok
```

make check-ledger INTO=program/componentization PROGRAM=1:

```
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
ok  	github.com/buildwarden/buildwarden-specs/ledgercheck	(cached)
ledgercheck docs: ok
ledgercheck pairs: ok
ledgercheck release: ok
```

check-pins.sh, to the trunk (its last lines):

```
relay-guest-api v0.1.0
conformance v0.1.0
models written from:
  relay-claim v0.1.0
  collector-outputs v0.1.0
  collector-inputs v0.1.0
  bootstrap-config v0.1.0
  relay-guest-api v0.1.0
pin-specs: relay-release-forms at v0.1.0-dev.2 (harness v0.3.0-dev.3, go 1.26.3)
relay-release-forms v0.1.0
conformance v0.3.0
models written from:
  relay-claim v0.2.0
  collector-outputs v0.1.0
  collector-inputs v0.1.0
  bootstrap-config v0.1.0
  relay-guest-api v0.2.0
  relay-release-forms v0.1.0
pin-specs: build-ledger at v0.0.0-20261229215650-25ff1761548e
pin-specs: metadata-artifact at v0.0.0-20261229215650-25ff1761548e
pin-specs: metadata-environment at v0.0.0-20261229215650-25ff1761548e
pin-specs: metadata-environment-container at v0.0.0-20261229215650-25ff1761548e
pin-specs: metadata-http-body at v0.0.0-20261229215650-25ff1761548e
pin-specs: metadata-http-headers at v0.0.0-20261229215650-25ff1761548e
pin-specs: metadata-http-open at v0.0.0-20261229215650-25ff1761548e
pin-specs: metadata-redacted at v0.0.0-20261229215650-25ff1761548e
pin-specs: environment-oci-image at v0.0.0-20261229215650-25ff1761548e
pin-specs: environment-vm-disk-chain at v0.0.0-20261229215650-25ff1761548e
go: downloading github.com/buildwarden/buildwarden-specs/build-ledger v0.0.0-20261229215650-25ff1761548e
pin: the modules name what they may, as make pin-specs writes them
```

check-pins.sh, to main:

```
pin: tools/conformance/collector-outputs/go.mod pins collector-outputs at v0.2.0-dev.1, not a release tag
pin: tools/conformance/collector-outputs/go.mod names the harness at v0.3.0-dev.2, not a release tag
pin: tools/conformance/driver-registry/go.mod pins driver-registry at v0.1.0-dev.1, not a release tag
pin: tools/conformance/driver-registry/go.mod names the harness at v0.3.0-dev.10, not a release tag
pin: tools/conformance/relay-release-forms/go.mod pins relay-release-forms at v0.1.0-dev.2, not a release tag
pin: tools/conformance/relay-release-forms/go.mod names the harness at v0.3.0-dev.3, not a release tag
pin: tools/conformance/ledger/go.mod pins build-ledger at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins metadata-artifact at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins metadata-environment at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins metadata-environment-container at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins metadata-http-body at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins metadata-http-headers at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins metadata-http-open at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins metadata-redacted at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins environment-oci-image at v0.0.0-20261229215650-25ff1761548e, not a release tag
pin: tools/conformance/ledger/go.mod pins environment-vm-disk-chain at v0.0.0-20261229215650-25ff1761548e, not a release tag
```
