# kit-relay-release: validate/macos-any at buildwarden 1ff8abc7d0a6

Session `macbook.attended-20261224T011745Z` (attended; Jeff away, nothing needed him), 2026-12-24. Mac,
Apple M5 Max, macOS 27.2.1, `go1.26.5 darwin/arm64`. Worktree detached and
clean at the pushed head `1ff8abc7d0a66594b39e3917843b62a206bccff5`,
unchanged through the run. Unprivileged, no install, no container runtime;
under `caffeinate -i -s`.

## Result: **pass**

The five commands of the branch's `docs/development/testing.md`, "macOS", the
live tests in the unattended form through `native/native-run.sh`. Before
running them I read what the live tests run: `/usr/bin/security`
`find-certificate` and `trust-settings-export` (into a temporary directory it
removes), and the published relay's download; nothing adds, removes or changes
a certificate or a trust setting.

```
make build                                         # exit 0, 5 s
./dist/warden --help                               # exit 0, 0 s
make test                                          # exit 0, 58 s
make conformance TARGETS=collector-disk            # exit 0, 8 s
native/native-run.sh WARDEN_LIVE_TESTS=1 -- go -C .scratch/buildwarden/buildwarden/kit-relay-release \
  test ./driver/hostroots ./driver/relaysource -run '^TestLive' -count=1 -p 1 -v   # exit 0, 19 s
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
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.150s
--- PASS: TestLiveClaimWithHostRoots (2.06s)
--- PASS: TestLiveRelayRefusesMalformed (14.96s)
--- PASS: TestLivePublishedRelease (0.88s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.29s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	18.315s
    live_test.go:35: first read, 20ms: host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
    live_test.go:35: second read, 17ms: host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
    live_test.go:54: left out, 1: it has expired
    read_darwin_test.go:17: no trust settings: "No Trust Settings were found."
    live_test.go:42: Downloading relay 0.1.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2
    live_claim_test.go:58: 0.1.0-dev.2 binary:darwin/native in 867ms
    live_claim_test.go:59: host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
    live_claim_test.go:71: claimed in 263ms
    live_claim_test.go:80: http://github.com/ answered 301
    live_claim_test.go:80: https://github.com/ answered 200
    live_claim_test.go:71: claimed in 258ms
    live_claim_test.go:80: http://github.com/ answered 301
    live_claim_test.go:80: https://github.com/ answered 502
    live_claim_test.go:71: claimed in 257ms
    live_claim_test.go:80: http://github.com/ answered 301
    live_claim_test.go:80: https://github.com/ answered 502
TestLiveRelayRefusesMalformed: 56 subtests, all PASS
```

This Mac's keychains: 150 CA certificates to send, all from macOS's system
roots, one left out as expired, and no trust settings of the user's or the
administrator's.

One invocation of mine is not in the run: I first gave `native-run.sh` the
worktree as an absolute path, which it refuses (exit 2, nothing ran:
"go -C /Users/...: not <wt>"); its accepted form is the relative
`.scratch/<owner>/<name>/<item>`, as above.
