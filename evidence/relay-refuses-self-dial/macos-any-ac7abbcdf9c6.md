# relay-refuses-self-dial: validate/macos-any at buildwarden ac7abbcdf9c6

Session `macbook.attended-20261224T010004Z` (attended; Jeff away, nothing needed him), 2026-12-24. Mac,
Apple M5 Max, macOS 27.2.1, `go1.26.5 darwin/arm64`. Worktrees detached and
clean at the pushed heads, unchanged through the run: buildwarden
`ac7abbcdf9c651f0e98ebfb915ac9be66c70aac8`, buildwarden-relay
`0755afd5f859b62f424fad27532a6b5e9ce78906`, buildwarden-specs
`2f79d8a8c432ddf1049ef8a1a5d786fa6a0f0f08`. Unprivileged, no install, no
container runtime; under `caffeinate -i -s`.

## Result: **pass**

The commands of buildwarden's `docs/development/testing.md`, "macOS", in the
buildwarden worktree; the item names nothing more for this host (its design's
Tests: "No native host"). Each exited 0 on its first and only run:

```
make build: exit 0 in 5s
./dist/warden --help: exit 0 in 0s
make test: exit 0 in 59s
make conformance TARGETS=collector-disk: exit 0 in 7s
```

`make conformance TARGETS=collector-disk`:

```
bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
```

`./dist/warden --help` printed its usage. No test failed.
