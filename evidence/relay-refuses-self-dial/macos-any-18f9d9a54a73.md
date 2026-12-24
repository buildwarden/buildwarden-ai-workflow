# relay-refuses-self-dial: validate/macos-any at buildwarden 18f9d9a54a73

Session `macbook.attended-20261224T014405Z` (attended; Jeff away, nothing needed him), 2026-12-24, after
the review fix (the pass before is `macos-any-b2538dddc38f.md`). Mac, Apple M5
Max, macOS 27.2.1, `go1.26.5 darwin/arm64`. Worktrees detached and clean at
the pushed heads, unchanged through the run: buildwarden
`18f9d9a54a73a5000c66fe0b36c30dbd330d9de4`, buildwarden-relay
`0d1161eb32c10f52ef223a1ab18154bc8528fd95`. buildwarden-specs PR 23 merged at
01:32Z at its head `2f79d8a8c432ddf1049ef8a1a5d786fa6a0f0f08`, and its branch
is gone; the specs worktree stayed at that commit. Unprivileged, no install,
no container runtime; under `caffeinate -i -s` and with `GOFLAGS=-count=1`, so
no test result came from Go's cache.

## Result: **pass**

The five commands of the branch's `docs/development/testing.md`, "macOS", the
live tests in the unattended form through `native/native-run.sh` (they only
read the keychains). Each exited 0 on its first and only run:

```
make build                                         # exit 0, 3 s
./dist/warden --help                               # exit 0, 0 s
make test                                          # exit 0, 59 s, nothing cached
make conformance TARGETS=collector-disk            # exit 0, 6 s
native/native-run.sh WARDEN_LIVE_TESTS=1 -- go -C .scratch/buildwarden/buildwarden/relay-refuses-self-dial \
  test ./driver/hostroots ./driver/relaysource -run '^TestLive' -count=1 -p 1 -v   # exit 0, 18 s
```

`make conformance`:

```
bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
```

The live tests:

```
--- PASS: TestLiveRead (0.04s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.137s
--- PASS: TestLiveClaimWithHostRoots (1.93s)
--- PASS: TestLiveRelayRefusesMalformed (14.94s)
--- PASS: TestLivePublishedRelease (0.80s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.826s
    live_test.go:35: first read, 20ms: host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
    live_test.go:35: second read, 17ms: host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
    live_test.go:54: left out, 1: it has expired
    read_darwin_test.go:17: no trust settings: "No Trust Settings were found."
    live_test.go:42: Downloading relay 0.1.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2
TestLiveRelayRefusesMalformed: 56 subtests, all PASS
```
