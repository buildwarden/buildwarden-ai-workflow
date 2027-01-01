# round-warden: validate/macos-any at buildwarden fe9d3eeb7447

Session `macbook.attended-20270101T022511Z`, 2027-01-01 02:25 to 02:27Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple M5 Max,
macOS 27.2.1, darwin/arm64. Worktree detached and clean at buildwarden `fe9d3eeb744794b5c4b0b5d97e25d1c6f0d7a760` (PR 230), which had
not moved at the end. No sudo, no setting changed on the Mac.

## Result: **pass**

The five commands of `docs/development/testing.md`, "macOS", each exit 0, with `GOFLAGS=-count=1`. In the live tests nothing was skipped,
subtests included. TestLiveClaimWithHostRoots, TestLiveRelayRefusesMalformed, TestLiveLedger, TestLiveLedgerOfDownloads and
TestLiveMacRelay each downloaded `relay_darwin_arm64` of `v0.1.0-dev.2` by itself, into an empty cache, and passed with it held to the
digest the test states. The live tests ran beside `make test`.

```
build: exit 0 in 2s
help: exit 0 in 0s
test: exit 0 in 32s
conf: exit 0 in 51s
live: exit 0 in 23s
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.149s
--- PASS: TestLiveClaimWithHostRoots (2.09s)
--- PASS: TestLiveRelayRefusesMalformed (14.94s)
--- PASS: TestLiveLedger (2.01s)
--- PASS: TestLiveLedgerOfDownloads (0.96s)
--- PASS: TestLivePublishedRelease (0.75s)
--- PASS: TestLiveMacRelay (0.28s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.18s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	21.348s
--- PASS: TestLiveDefaultRegistry (0.23s)
ok  	github.com/buildwarden/buildwarden/internal/drivers	0.676s
### net before 02:25:21Z
lo0 inet: 13
real	0m0.022s
HTTP/2 200 
utun: 8 bridge: 1
### net after 02:26:37Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1

--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
    live_test.go:70: Downloading relay from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/relay_darwin_arm64
    live_claim_test.go:59: binary:darwin/native in 857ms
--- PASS: TestLiveClaimWithHostRoots (2.09s)
    --- PASS: TestLiveClaimWithHostRoots/the_host's (0.49s)
    --- PASS: TestLiveClaimWithHostRoots/an_unrelated_CA (0.38s)
    --- PASS: TestLiveClaimWithHostRoots/none (0.33s)
    live_test.go:70: Downloading relay from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/relay_darwin_arm64
    live_claim_test.go:102: binary:darwin/native in 347ms
--- PASS: TestLiveRelayRefusesMalformed (14.94s)
    --- PASS: TestLiveRelayRefusesMalformed/a_CA:_version_3 (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_CA:_version_1 (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_CA:_not_critical,_written_out (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_CA:_an_extension_nobody_knows,_that_holds_junk (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_CA:_SCTs (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_CA:_data_after_the_key_usage (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_CA:_data_inside_the_basic_constraints (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_CA:_as_long_as_can_be (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_3_without_extensions (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/one_byte_too_long (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_1_with_extensions (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_1_with_a_unique_ID (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_1_written_out (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_1,_a_signature_with_unused_bits (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_2 (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_2_with_extensions (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/issuerUniqueID (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/subjectUniqueID (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_extensions (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_where_the_extensions_are (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_list_of_extensions (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_signature (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_signature_with_unused_bits (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_an_extension's_value (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_basic_constraints (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_extended_key_usages (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_alternative_names (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_CRL_distribution_points (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/SCTs_that_are_no_OCTET_STRING (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_1,_no_CA_by_its_extensions (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/junk (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_certificate_cut_short (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_certificate (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_length_not_in_its_shortest_form (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/no_signature (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_serial_number_that_is_no_INTEGER (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_name_that_is_no_SEQUENCE (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_key_that_is_no_SEQUENCE (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/two_signature_algorithms (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_4 (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_known_extension_twice (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/an_extension_critical_by_another_byte (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/data_after_the_name_constraints (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_negative_serial_number (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/an_empty_serial_number (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_key_on_secp256k1 (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_key_on_brainpoolP256r1 (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_name_with_a_character_its_type_does_not_have (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_critical_subject_key_identifier (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/a_critical_authority_key_identifier (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/an_alternative_name_that_is_no_address (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/junk_for_where_its_issuer's_certificate_is (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/an_extension_nobody_knows,_twice (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/junk_for_a_key_usage (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/dates_that_are_none (0.26s)
    --- PASS: TestLiveRelayRefusesMalformed/version_1,_two_signature_algorithms (0.26s)
    live_test.go:70: Downloading relay from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/relay_darwin_arm64
    live_ledger_test.go:41: binary:darwin/native in 330ms
--- PASS: TestLiveLedger (2.01s)
    live_test.go:70: Downloading relay from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/relay_darwin_arm64
    live_ledger_test.go:107: binary:darwin/native in 321ms
--- PASS: TestLiveLedgerOfDownloads (0.96s)
    live_test.go:70: Downloading relay 1.0.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2
--- PASS: TestLivePublishedRelease (0.75s)
    live_test.go:70: Downloading relay from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/relay_darwin_arm64
    live_test.go:99: binary:darwin/native in 283ms
--- PASS: TestLiveMacRelay (0.28s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.18s)
--- PASS: TestLiveDefaultRegistry (0.23s)
```
