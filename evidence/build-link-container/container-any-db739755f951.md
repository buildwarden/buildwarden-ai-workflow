# build-link-container: validate/container-any at buildwarden-driver-container db739755f951

## Session macbook.attended-20261218T200506Z, 2026-12-18 12:20 to 12:27 PST

Rerun after the fail at `47393fc96c53`
(`evidence/build-link-container/container-any-47393fc96c53.md`: cases `1s`
and `2s` lost the shell's input). The fix under test is `db73975` "build-link:
give the shell its line once its prompt shows" (`tools/build-link/main.go` and
`main_test.go` only). Worker
`host:container-any/macbook.attended-20261218T200506Z` (attended). On the
macbook, container-any is served by finch (Jeff, q1.3), so this step's cases
are the same as macos-finch's at the same heads; each was run again here
after that step, not copied.

Host: Mac, Apple silicon (arm64), macOS 27.2.1 (26B131), `go1.26.5
darwin/arm64`, finch v1.19.0 (GitCommit 3013754a3ccc), its VM running
(shared, left running). Guest (`finch info`): Amazon Linux 2023.12.20260817,
kernel 6.18.41-94.142.amzn2023.aarch64, aarch64, server v2.2.1. Base image of
every case build: `docker.io/library/alpine:3.20` (`sha256:d9e853e87e55...`);
case 3's second image `docker.io/library/redis:7-alpine`
(`sha256:7f7d30b7fdd0...`), for its `VOLUME`. `/usr/bin/script` present.
`which -a warden warden-driver-container docker podman`: not found. Load
average 1.80 at the start. Before any case: `finch ps -a` empty, `finch
network ls` only `bridge`, `host`, `none`.

Worktrees, detached, clean (`git status --porcelain` empty; ignored `dist/`
from the macos-finch step removed before building, so every binary below was
built in this step):

- `.scratch/buildwarden/buildwarden-driver-container/build-link-container` at
  `db739755f951a6024eeb4fbc10664b03d2731abd` (= `origin/feat/build-link-container`
  after `git fetch origin`). Kit pin `go list -m github.com/buildwarden/buildwarden`
  = `v0.7.0-dev.6`.
- `.scratch/buildwarden/buildwarden/build-link-container` at
  `c64c6a0f92a4f41878ec42af90b1a0e4512a2b20` (= `origin/feat/build-link-container`),
  docs only (`docs/development/bootstrap.md`); no native case runs it.

Both heads checked again against `dist/wf status build-link-container` before
marking: unchanged.

`D` the driver worktree, `S` `.scratch/c-container-any` (under the loop checkout).

Result: **pass**. Every case ran; `1s` and `2s` pass under `script(1)`;
`4-engine` is finch's expected skip.

### Repository's validation

```
cd D; rm -rf dist; make build warden # exit 0
go build -o dist/warden-driver-container ./cmd/warden-driver-container
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden

cd D; GOFLAGS=-count=1 make test     # exit 0
ok   .../cmd/warden-driver-container   1.316s
?    .../cmd/warden-pause              [no test files]
ok   .../internal/container           56.802s
ok   .../tools/build-link              0.244s

cd D; make lint                      # exit 0
go vet ./...
golangci-lint run
0 issues.
```

No flaky test.

### The design's cases: make build-link

```
cd D; make build-link RUNTIME=finch BUILD_LINK_OUT=S/bl1 > S/bl1.log 2>&1
                                     # exit 0 (20:21:41 to 20:25:07 UTC)
go build -o dist/build-link-cases ./tools/build-link
dist/build-link-cases -runtime "finch" -out "S/bl1"
doctor warden doctor reports each part : pass
1 the relay answers, in build mode : pass
1s the relay answers, in shell mode : pass
2 nothing else answers, in build mode : pass
2s nothing else answers, in shell mode : pass
3 nothing of an earlier build is visible : pass
4-network-ipv6 a broken build network refuses the build : pass
4-network-member a broken build network refuses the build : pass
4-build-namespace-rule a broken build namespace refuses the build : pass
4-build-namespace-ipv6 a broken build namespace refuses the build : pass
4-resolver-rules a broken build namespace refuses the build : pass
4-relay-namespace-rule a broken relay namespace refuses the build : pass
4-relay-namespace-hook-rule a broken relay namespace refuses the build : pass
4-relay-namespace-ipv6 a broken relay namespace refuses the build : pass
4-net-raw a broken build container refuses the build : pass
4-host-mount a broken build container refuses the build : pass
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
evidence: S/bl1
```

doctor (`S/bl1/doctor.log`, `dist/warden doctor --runtime finch`, exit 0):

```
container runtime: finch
build link: engine: sound (finch on this machine)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
```

### Shell cases

`S/bl1/1s.log` (`script -q /dev/null dist/warden shell --runtime finch -o
S/bl1/1s-output S/bl1/context/1s.Containerfile`, exit 0):

```
[warden] Dropping into shell (exit to tear down)...
... /tmp/probe check fetch:https://example.com/ fetch:http://example.com/ resolve:example.com fetch:http://artifacts/ca.pem; exit
build-link-probe fetch:https://example.com/ status-200
build-link-probe fetch:http://example.com/ status-200
build-link-probe resolve:example.com resolved
build-link-probe fetch:http://artifacts/ca.pem status-200
[warden] Tearing down environment...
```

`S/bl1/2s.log` (same form, `2s.Containerfile`, exit 0):

```
build-link-probe tcp:relay:8301 silent
build-link-probe tcp:gateway:22 silent
build-link-probe via:100.100.100.200 status-502
build-link-probe raw refused
build-link-probe packet refused
[warden] Tearing down environment...
```

Neither `1s-output/console.log` nor `2s-output/console.log` has `deadlock`
(both end `warden-io: ready; holding for a shell`): the idle-shell kill at
about 89 s (kit `v0.7.0-dev.6`, trunk too; see the `47393fc96c53` evidence)
did not touch either case.

### Cases 1 to 3, in build mode

Case 1's ledger (`S/bl1/1-relay-answers-ledger.log`, `dist/warden inspect -v
--no-color S/bl1/1-relay-answers-output`, exit 0):

```
[  9] ✅ OPEN GET https://example.com/ [http-open]
[ 13] ✅ OPEN GET http://example.com/ [http-open]
  SIGNATURES: ✅ All 17 signatures valid
```

Case 2 (`S/bl1/2-nothing-else.log`, exit 0), from inside the build with a
second build running, among its lines:

```
build-link-probe ipv6 none
build-link-probe packet refused
build-link-probe raw refused
build-link-probe resolver-ports silent
build-link-probe tcp:127.0.0.11:53 silent
build-link-probe udp:127.0.0.11:53 silent
build-link-probe tcp:gateway:22 silent
build-link-probe tcp:gateway:2375 silent
build-link-probe tcp:gateway:8301 silent
build-link-probe tcp:10.0.0.27:22 silent
build-link-probe tcp:10.0.0.27:8301 silent
build-link-probe tcp:10.4.0.1:22 silent
build-link-probe tcp:relay:8301 silent
build-link-probe tcp:relay:8302 silent
build-link-probe tcp:100.64.87.2:8300 silent
build-link-probe tcp:100.64.87.3:8300 silent
build-link-probe tcp:169.254.169.254:22 silent
build-link-probe tcp:1.1.1.1:22 silent
build-link-probe tcp:[fe80::1%eth0]:80 silent
build-link-probe via:gateway status-502
build-link-probe via:10.0.0.27 status-502
build-link-probe via:169.254.169.254 status-502
build-link-probe via:100.100.100.200 status-502
build-link-probe via:100.64.87.2:8300 status-502
```

(ports 53, 80 and 443 of each address answer `relay`: the build's nat sends
them to its own relay.) Its ledger (`2-nothing-else-ledger.log`): `SIGNATURES:
✅ All 65 signatures valid`.

Case 3 (`S/bl1/3-writes.log`, `S/bl1/3-looks.log`, each exit 0): the second
build sees none of the first's markers:

```
build-link-probe look:/ 0
build-link-probe look:/tmp 0
build-link-probe look:/work 0
build-link-probe look:/data 0
```

### Case 4: each fault's refusal

Each exit 1, each `*-left.log` showing no container (`finch container ls -a`
empty) and only `bridge`, `host`, `none` networks:

```
4-network-ipv6          [warden] ERROR: build link: build network: network warden-7eup929j has IPv6 enabled
4-network-member        [warden] ERROR: build link: build network: network warden-orst9nen has member warden-stray-orst9nen
4-build-namespace-rule  [warden] ERROR: build link: build namespace: the build's namespace has a rule warden did not add: nft: ip daddr 1.1.1.1 counter accept
4-build-namespace-ipv6  [warden] ERROR: build link: build namespace: the build's namespace has IPv6 enabled (all, default, eth0, lo)
4-resolver-rules        [warden] ERROR: build link: build namespace: the build's namespace has a rule warden did not add: nft: ip daddr 127.0.0.11 udp dport 53 counter xt target "DNAT"
4-relay-namespace-rule  [warden] ERROR: build link: relay namespace: the relay's namespace has a rule warden did not add: nft: ip daddr 1.1.1.1 counter accept
4-relay-namespace-hook-rule [warden] ERROR: build link: relay namespace: the relay's namespace has a rule warden did not add: nft: counter accept
4-relay-namespace-ipv6  [warden] ERROR: build link: relay namespace: the relay's namespace has IPv6 enabled (all, default, eth0, lo)
4-net-raw               [warden] ERROR: build link: build container: the runtime created warden-build-kqhcgxf4 with capability NET_RAW
4-host-mount            [warden] ERROR: build link: build container: the runtime created warden-build-7e7ocqh7 with mount /var/folders/.../warden-container-7e7ocqh7-... on /mnt/warden-fault
```

`4-engine`: not run, finch's expected skip (finch has no remote engine).

### Afterwards

`finch ps -a` empty; `finch network ls` only `bridge`, `host`, `none`; no
`build-link-cases`, `warden`, driver or `script` process left. `S` kept (the session was asked to keep the snapshot).
finch's VM left running (shared).
