# container-rust-relay: validate/macos-any at buildwarden-driver-container 5df62a26901a

Session `macbook.attended-20261224T203222Z` (attended; Jeff away, nothing needed him), 2026-12-24, in the
Claude desktop app over Remote Control, after the f3 fix. Mac, Apple M5 Max,
macOS 27.2.1, `go1.26.5 darwin/arm64`. Worktrees detached and clean at the
pushed heads: buildwarden-driver-container
`5df62a26901a4164dcc43bdeacbf82c15212c0af`, buildwarden
`b02d34eddc149510cc05122f2eeb93d811945d40` (unchanged). Unprivileged, no
install; `caffeinate -i -s` and `GOFLAGS=-count=1`, so nothing from Go's cache.

## Result: **pass**

```
(buildwarden-driver-container)
make build                                         # exit 0, 1 s
make test                                          # exit 0, 58 s
ok  	github.com/buildwarden/buildwarden-driver-container/cmd/warden-driver-container	1.933s
ok  	github.com/buildwarden/buildwarden-driver-container/internal/container	58.457s
ok  	github.com/buildwarden/buildwarden-driver-container/tools/build-link	0.140s
(buildwarden)
make build                                         # exit 0, 1 s
./dist/warden --help                               # exit 0, 0 s
make test                                          # exit 0, 58 s, every package ok
make conformance TARGETS=collector-disk            # exit 0, 5 s
bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
native/native-run.sh WARDEN_LIVE_TESTS=1 -- go -C .scratch/buildwarden/buildwarden/container-rust-relay \
  test ./driver/hostroots ./driver/relaysource -run '^TestLive' -count=1 -p 1 -v   # exit 0
--- PASS: TestLiveRead (0.05s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.241s
--- PASS: TestLiveClaimWithHostRoots (1.90s)
--- PASS: TestLiveRelayRefusesMalformed (14.65s)
--- PASS: TestLivePublishedRelease (0.81s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.595s
```

One rerun, a slip of mine and not of the change: my script first passed
native-run.sh the worktree's absolute path, which it refuses (exit 2 in 0 s,
`not <wt>`); run again with the relative path, as above, it passed on its
first real run. The live tests only read the keychains.
