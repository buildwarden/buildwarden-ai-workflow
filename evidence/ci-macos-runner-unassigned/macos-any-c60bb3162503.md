# ci-macos-runner-unassigned: validate/macos-any at buildwarden c60bb3162503

Session `macbook.attended-20261224T003744Z` (attended; Jeff away, nothing needed him), 2026-12-24. Mac,
Apple M5 Max, macOS 27.2.1, `go1.26.5 darwin/arm64`. Worktrees detached and
clean at the pushed heads, unchanged through the run: buildwarden
`c60bb31625032984e6cad8c999468cbccedaa0ee`, buildwarden-driver-container
`add4fe0ee7a052e9cdb1be27b5603a3a6d913a2f`. Unprivileged, no install, no
container runtime; under `caffeinate -i -s`.

## Result: **pass**

Every command exited 0 on its first and only run:

```
(buildwarden)
make build: exit 0 in 9s
./dist/warden --help: exit 0 in 0s
make test: exit 0 in 60s
make conformance TARGETS=collector-disk: exit 0 in 9s
(buildwarden-driver-container)
make build: exit 0 in 0s
make test: exit 0 in 56s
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

`./dist/warden --help` printed its usage ("Build software with a verifiable
network ledger"). No test failed in either repository.

## Network state

```
lo0 inet: 13
real	0m0.019s
HTTP/2 200 
lo0 inet: 13
real	0m0.045s
HTTP/2 200 
```
