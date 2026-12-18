# build-link-container: validate/macos-finch at buildwarden-driver-container 47393fc96c53

## Session macbook.attended-20261218T174958Z, 2026-12-18 10:00 to 10:40 PST

First validation of this item. Worker
`host:macos-finch/macbook.attended-20261218T174958Z` (attended). Mac, Apple
silicon (arm64), macOS 27.2.1 (26B131), `go1.26.5 darwin/arm64`, finch
v1.19.0, its VM `Running`. Base image of every case build:
`docker.io/library/alpine:3.20` (case 3's second image: `redis:7-alpine`, for
its `VOLUME`). `/usr/bin/script` present. `which -a warden
warden-driver-container`: not found. Load average about 2 at the start. The
container-any worker of the same session shares this finch VM.

Worktrees, detached, clean:

- `.scratch/buildwarden/buildwarden-driver-container/build-link-container` at
  `47393fc96c537296d1accec900cacbe066580ff6` (= `origin/feat/build-link-container`).
  Kit pin `go list -m github.com/buildwarden/buildwarden` = `v0.7.0-dev.6`,
  unchanged from the trunk (`go.mod` not in the branch's diff).
- `.scratch/buildwarden/buildwarden/build-link-container` at
  `c64c6a0f92a4f41878ec42af90b1a0e4512a2b20` (= `origin/feat/build-link-container`).
  `git diff --stat origin/program/componentization...HEAD`: 1 file,
  `docs/development/bootstrap.md` (1+/1-), docs only; no native case runs it.
  No case of this item compares with the frozen copy, so buildwarden at the
  pin was not built.
- For the trunk comparison: `.scratch/c-macos-finch/trunk`, the driver
  repository's `origin/program/componentization` at `f378de3ac440`, detached
  (removed at the end).

`D` the driver worktree, `S` `.scratch/c-macos-finch` (under the loop checkout).

Result: **fail**. Every case ran. `make build-link` fails cases `1s` and `2s`
(shell mode under `script(1)`): the probe never runs in the shell. Every
other case passes; `4-engine` is finch's expected skip. Run by hand with the
same shell input sent after the shell is up, both shell cases show exactly
what the tool expects, so the cause is the tool's shell-mode harness on
macOS, not the driver's shell (see "Cause").

### Repository's validation

```
cd D; make build warden              # exit 0
go build -o dist/warden-driver-container ./cmd/warden-driver-container
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden

cd D; GOFLAGS=-count=1 make test     # exit 0
ok   .../cmd/warden-driver-container   1.242s
?    .../cmd/warden-pause              [no test files]
ok   .../internal/container           56.787s
ok   .../tools/build-link              0.121s

cd D; make lint                      # exit 0
0 issues.
```

No flaky test.

### The design's cases: make build-link

```
cd D; make build-link RUNTIME=finch BUILD_LINK_OUT=S/bl1 > S/bl1.log 2>&1
                                     # exit 2 (18:01:25 to 18:21:10 UTC)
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
    warden shell exited -1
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

`Error 1`: the program's code, a case failed.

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

Case 4, each fault's refusal (exit 1, each `*-left.log` empty of leftovers):

```
4-network-ipv6          [warden] ERROR: build link: build network: network warden-lxca59ec has IPv6 enabled
4-network-member        [warden] ERROR: build link: build network: network warden-pv0783up has member warden-stray-pv0783up
4-build-namespace-rule  [warden] ERROR: build link: build namespace: the build's namespace has a rule warden did not add: nft: ip daddr 1.1.1.1 counter accept
4-build-namespace-ipv6  [warden] ERROR: build link: build namespace: the build's namespace has IPv6 enabled (all, default, eth0, lo)
4-resolver-rules        [warden] ERROR: build link: build namespace: the build's namespace has a rule warden did not add: nft: ip daddr 127.0.0.11 udp dport 53 counter xt target "DNAT"
4-relay-namespace-rule  [warden] ERROR: build link: relay namespace: the relay's namespace has a rule warden did not add: nft: ip daddr 1.1.1.1 counter accept
4-relay-namespace-hook-rule [warden] ERROR: build link: relay namespace: the relay's namespace has a rule warden did not add: nft: counter accept
4-relay-namespace-ipv6  [warden] ERROR: build link: relay namespace: the relay's namespace has IPv6 enabled (all, default, eth0, lo)
4-net-raw               [warden] ERROR: build link: build container: the runtime created warden-build-af6os7so with capability NET_RAW
4-host-mount            [warden] ERROR: build link: build container: the runtime created warden-build-3d0d2uey with mount /var/folders/.../warden-container-3d0d2uey-... on /mnt/warden-fault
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

The line the tool writes is echoed by the terminals before the shell's
prompt, and the shell never runs it: after `/work # ` only busybox sh's
cursor query `ESC[6n`. `2s.log` is the same up to the prompt, then hangs
until the tool's 15-minute kill (`warden shell exited -1`); its environment
was torn down (no container left).

`1s` then died at 89 s: `S/bl1/1s-output/console.log` ends

```
warden-io: ready; holding for a shell
fatal error: all goroutines are asleep - deadlock!
goroutine 1 [select (no cases)]:
main.holdForShell(...)
	.../github.com/buildwarden/buildwarden@v0.7.0-dev.6/cmd/warden-io/initialize.go:135
```

### Cause

`tools/build-link/main.go` `shellCase` writes the shell's input to
`script`'s stdin at once, before `warden shell` has a shell; on macOS that
input is lost (it is echoed, never read by the shell). Sent after the shell
is up, the same lines pass by hand at the same head:

```
cd S; (sleep 40; printf '<1s line>\n') | script -q m1s.log D/dist/warden shell --runtime finch -o S/m1s-out S/bl1/context/1s.Containerfile
                                     # exit 0
build-link-probe fetch:https://example.com/ status-200
build-link-probe fetch:http://example.com/ status-200
build-link-probe resolve:example.com resolved
build-link-probe fetch:http://artifacts/ca.pem status-200

cd S; (sleep 40; printf '<2s line>\n') | script -q m2s.log D/dist/warden shell --runtime finch -o S/m2s-out S/bl1/context/2s.Containerfile
                                     # exit 0
build-link-probe tcp:relay:8301 silent
build-link-probe tcp:gateway:22 silent
build-link-probe via:100.100.100.200 status-502
build-link-probe raw refused
build-link-probe packet refused
```

(`<1s line>` and `<2s line>`: the exact lines the tool sends, shown in the
logs above.) Each is what `shellCase` expects for `1s` and `2s`. So the
driver's shell mode keeps the build link; `make build-link`, the
repository's native command, does not pass on macOS.

### Pre-existing: an idle shell dies at 89 s (kit, trunk too)

Separately, a `warden shell` left idle about 90 s is killed: the build
container's `warden-io --hold` exits with Go's deadlock error. Same at the
branch and at the trunk:

```
cd S; (sleep 150; printf 'echo still-$((6*7))\nexit 0\n') | script -q m3.log D/dist/warden shell --runtime finch -o S/m3-out S/bl1/context/1s.Containerfile
                                     # exit 1
/work # ^[[6n FATA[0089] exec failed with exit code 137
m3-out/console.log: fatal error: all goroutines are asleep - deadlock!

cd S; (same input) | script -q t3.log S/trunk/dist/warden shell --runtime finch -o S/t3-out S/bl1/context/1s.Containerfile
                                     # exit 1   (trunk f378de3ac440, driver.json path .../trunk/dist/warden-driver-container)
/work # ^[[6n FATA[0089] exec failed with exit code 137
t3-out/console.log: fatal error: all goroutines are asleep - deadlock!
```

`holdForShell` ends in `select {}` (kit `v0.7.0-dev.6`,
`cmd/warden-io/initialize.go:135`); once its last timer is gone the Go
runtime declares a deadlock. Not this item's code; it did not decide `2s`,
which hung 15 min. The trunk has no `make build-link`, so the item's shell
cases cannot be run against it the same way.

### Afterwards

`finch ps -a` empty; `finch network ls` only `bridge`, `host`, `none`. The
trunk worktree and `S` removed.
