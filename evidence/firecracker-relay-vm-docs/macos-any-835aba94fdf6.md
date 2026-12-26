# firecracker-relay-vm-docs: validate/macos-any at buildwarden 835aba94fdf6

Session `macbook.attended-20261226T193949Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktree detached and clean at
the pushed head, which had not moved at the end: buildwarden `835aba94fdf6b8d1d1732de9373377ae08ce51ad`
(PR 212). Against `program/componentization` it changes 12 files, all Markdown. Unprivileged,
no install, no container runtime; `caffeinate -i -s`, `GOFLAGS=-count=1`, nothing cached.

## Result: **pass**

buildwarden's five Mac commands, each on its first and only run; conformance and the live
tests ran beside `make test`:

```
build: exit 0 in 5s
help: exit 0 in 1s
conf: exit 0 in 8s
live: exit 0 in 18s
test: exit 0 in 58s
test.log: ok 38, fail 0, cached 0

bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
--- PASS: TestLiveRead (0.03s)
--- PASS: TestLiveNoTrustSettings (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/hostroots	0.111s
--- PASS: TestLiveClaimWithHostRoots (1.71s)
--- PASS: TestLiveRelayRefusesMalformed (14.68s)
--- PASS: TestLivePublishedRelease (0.61s)
--- PASS: TestLiveManifestSchemaIsThePinnedOne (0.02s)
ok  	github.com/buildwarden/buildwarden/driver/relaysource	17.124s

### net before 19:39:54Z
lo0 inet: 13
real	0m0.017s
HTTP/2 200 
utun: 6 bridge: 1
### net after 19:40:58Z
lo0 inet: 13
real	0m0.039s
HTTP/2 200 
utun: 6 bridge: 1
```

The round shows that the tree builds and tests on a Mac. It does not check what the prose says.
