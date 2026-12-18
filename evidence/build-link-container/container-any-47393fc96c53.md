# build-link-container: validate/container-any at buildwarden-driver-container 47393fc96c53

## Session macbook.attended-20261218T174958Z, 2026-12-18 10:38 to 10:55 PST

Worker `host:container-any/macbook.attended-20261218T174958Z` (attended). On
the macbook, container-any is served by finch (Jeff, q1.3), so this step's
cases are the same as macos-finch's; each was run again here, not copied.
Mac, Apple silicon (arm64), macOS 27.2.1 (26B131), `go1.26.5 darwin/arm64`,
finch v1.19.0 (GitCommit 3013754a3ccc), its VM running (shared, left
running). Base image of every case build: `docker.io/library/alpine:3.20`
(case 3's second image `redis:7-alpine`, for its `VOLUME`).
`/usr/bin/script` present. `which -a warden warden-driver-container docker
podman`: not found. Load average 1.76 at the start. Before any case:
`finch ps -a` empty, `finch network ls` only `bridge`, `host`, `none`.

Worktrees, detached, clean, checked against `dist/wf status
build-link-container` just before marking (no head moved):

- `.scratch/buildwarden/buildwarden-driver-container/build-link-container` at
  `47393fc96c537296d1accec900cacbe066580ff6` (= `origin/feat/build-link-container`).
  Kit pin `go list -m github.com/buildwarden/buildwarden` = `v0.7.0-dev.6`.
- `.scratch/buildwarden/buildwarden/build-link-container` at
  `c64c6a0f92a4f41878ec42af90b1a0e4512a2b20` (= `origin/feat/build-link-container`),
  docs only (`docs/development/bootstrap.md`); no native case runs it, and no
  case compares with the frozen copy, so buildwarden at the pin was not built.

`D` the driver worktree, `S` `.scratch/c-container-any` (under the loop
checkout).

Result: **fail**, the same as macos-finch's. Every case ran. `make
build-link` fails `1s` and `2s` (shell mode under `script(1)`): the probe
never runs in the shell. Every other case passes; `4-engine` is finch's
expected skip. Sent after the shell is up, the same shell input passes both
cases by hand: the cause is the tool's shell-mode harness on macOS
(`tools/build-link/main.go` `shellCase` writes its line to `script`'s stdin
right after `cmd.Start()`), not the driver's shell.

### Repository's validation

```
cd D; make build warden              # exit 0
go build -o dist/warden-driver-container ./cmd/warden-driver-container
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden

cd D; GOFLAGS=-count=1 make test     # exit 0
ok   .../cmd/warden-driver-container   1.266s
?    .../cmd/warden-pause              [no test files]
ok   .../internal/container           56.685s
ok   .../tools/build-link              0.187s

cd D; make lint                      # exit 0
0 issues.

cd D; dist/warden driver list        # exit 0
container    *  .../build-link-container/dist/warden-driver-container  beside warden
```

No flaky test.

### The design's cases: make build-link

```
cd D; make build-link RUNTIME=finch BUILD_LINK_OUT=S/bl1 > S/bl1.log 2>&1
                                     # exit 2 (18:39:43 to 18:46:02 UTC)
dist/build-link-cases -runtime "finch" -out "S/bl1"
doctor warden doctor reports each part : pass
1 the relay answers, in build mode : pass
1s the relay answers, in shell mode : fail
    fetch:https://example.com/: the probe printed nothing
    resolve:example.com: the probe printed nothing
    warden shell exited 1
2 nothing else answers, in build mode : pass
2s nothing else answers, in shell mode : fail
    packet: the probe printed nothing
    raw: the probe printed nothing
    tcp:gateway:22: the probe printed nothing
    tcp:relay:8301: the probe printed nothing
    via:100.100.100.200: the probe printed nothing
    warden shell exited 1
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
make: *** [build-link] Error 1
```

`Error 1`: the program's code, a case failed. Unlike macos-finch's run, `2s`
did not hang to the 15-minute kill: like `1s` it ended when the build
container's `warden-io` died at 89 s (`warden shell exited 1`).

doctor (`S/bl1/doctor.log`):

```
$  dist/warden doctor --runtime finch
exit 0
container runtime: finch
build link: engine: sound (finch on this machine)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
```

Case 1: the ledger of `1-relay-answers` verifies (`LEDGER ... ✅`,
`ENVIRONMENT oci-image/v1 payload verified`).

Case 2 (build mode, `S/bl1/2-nothing-else.log`), 57 probe lines, among them:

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
build-link-probe tcp:relay:8301 silent
build-link-probe tcp:relay:8302 silent
build-link-probe tcp:100.64.87.2:8300 silent
build-link-probe tcp:100.64.87.3:8300 silent
build-link-probe tcp:169.254.169.254:22 silent
build-link-probe tcp:1.1.1.1:22 silent
build-link-probe tcp:[fe80::1%eth0]:80 silent
build-link-probe via:gateway status-502
build-link-probe via:169.254.169.254 status-502
build-link-probe via:100.100.100.200 status-502
build-link-probe via:100.64.87.2:8300 status-502
```

Case 4, each fault's refusal (each fault run exit 1; each `*-left.log` shows
`finch container ls -a` empty and `finch network ls` only `bridge`, `host`,
`none`):

```
4-network-ipv6          [warden] ERROR: build link: build network: network warden-13doamv0 has IPv6 enabled
4-network-member        [warden] ERROR: build link: build network: network warden-4oazwou0 has member warden-stray-4oazwou0
4-build-namespace-rule  [warden] ERROR: build link: build namespace: the build's namespace has a rule warden did not add: nft: ip daddr 1.1.1.1 counter accept
4-build-namespace-ipv6  [warden] ERROR: build link: build namespace: the build's namespace has IPv6 enabled (all, default, eth0, lo)
4-resolver-rules        [warden] ERROR: build link: build namespace: the build's namespace has a rule warden did not add: nft: ip daddr 127.0.0.11 udp dport 53 counter xt target "DNAT"
4-relay-namespace-rule  [warden] ERROR: build link: relay namespace: the relay's namespace has a rule warden did not add: nft: ip daddr 1.1.1.1 counter accept
4-relay-namespace-hook-rule [warden] ERROR: build link: relay namespace: the relay's namespace has a rule warden did not add: nft: counter accept
4-relay-namespace-ipv6  [warden] ERROR: build link: relay namespace: the relay's namespace has IPv6 enabled (all, default, eth0, lo)
4-net-raw               [warden] ERROR: build link: build container: the runtime created warden-build-qed8gftn with capability NET_RAW
4-host-mount            [warden] ERROR: build link: build container: the runtime created warden-build-3ttc6umb with mount /var/folders/.../warden-container-3ttc6umb-... on /mnt/warden-fault
```

### Shell cases: what happened

`S/bl1/1s.log` (`script -q /dev/null dist/warden shell --runtime finch -o
S/bl1/1s-output S/bl1/context/1s.Containerfile`, exit 1):

```
[warden] Dropping into shell (exit to tear down)...
unset http_proxy ...; wget -q -O /tmp/probe http://cwd/probe && ... /tmp/probe check fetch:https://example.com/ ...; exit
unset http_proxy ...; wget -q -O /tmp/probe http://cwd/probe && ... /tmp/probe check fetch:https://example.com/ ...; exit
/work # ^[[6n FATA[0089] exec failed with exit code 137
[warden] Tearing down environment...
```

`S/bl1/2s.log` is the same with its own line. The tool's line is echoed
before the shell's prompt and never read by the shell; after `/work # ` only
busybox sh's cursor query `ESC[6n`. Each `console.log` ends with the kit's
`warden-io` deadlock (`fatal error: all goroutines are asleep - deadlock!`,
`main.holdForShell`, `cmd/warden-io/initialize.go:135` at kit
`v0.7.0-dev.6`), the pre-existing idle-shell death macos-finch's evidence
shows on the trunk too.

### The shell cases by hand, input sent after the shell is up

```
cd S; (sleep 40; printf '%s\n' "<1s line>") | script -q m1s.log D/dist/warden shell --runtime finch -o m1s-out bl1/context/1s.Containerfile
                                     # exit 0
build-link-probe fetch:https://example.com/ status-200
build-link-probe fetch:http://example.com/ status-200
build-link-probe resolve:example.com resolved
build-link-probe fetch:http://artifacts/ca.pem status-200

cd S; (sleep 40; printf '%s\n' "<2s line>") | script -q m2s.log D/dist/warden shell --runtime finch -o m2s-out bl1/context/2s.Containerfile
                                     # exit 0
build-link-probe tcp:relay:8301 silent
build-link-probe tcp:gateway:22 silent
build-link-probe via:100.100.100.200 status-502
build-link-probe raw refused
build-link-probe packet refused
```

(`<1s line>` and `<2s line>`: the exact lines the tool sends, as in the logs
above.) Each is what `shellCase` expects. So the driver's shell mode keeps
the build link on finch; `make build-link`, the repository's native command,
does not pass on macOS. The trunk has no `make build-link`, so the item's
shell cases cannot be run against it the same way.

### Afterwards

`finch ps -a` empty; `finch network ls` only `bridge`, `host`, `none`; no
`warden`, driver or `build-link-cases` process left. `S` removed. finch's VM
left running (shared).
