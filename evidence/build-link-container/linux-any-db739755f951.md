# build-link-container: validate/linux-any at buildwarden-driver-container db739755f951

## Sessions

Attended, with Jeff, on linux-amd64-tester1. The step was claimed by
`linux-amd64-tester1.attended-20261218T213922Z` (2026-12-18). That lease ran out
while the rootful runs waited on Jeff, so the step was claimed again as
`linux-amd64-tester1.attended-20261219T232615Z`, which marks it. The loop was at
`6b65623` (= origin/main) for the second claim.

Host: Ubuntu 24.04, x86_64, Linux 6.8.0-155-generic, `go1.27.5 linux/amd64` (mise),
podman 4.9.3 (rootful through `sudo`, rootless as jeff), Docker Engine 29.10.2
(rootful `unix:///var/run/docker.sock` through `sudo`; rootless as jeff,
`DOCKER_HOST=unix:///run/user/1000/docker.sock`, set up for this step with Jeff's
approval). `/usr/bin/script` present; `which -a warden warden-driver-container`: none.
Base image of every case build: `docker.io/library/alpine:3.20`
(`sha256:d9e853e87e55...`).

Worktree, detached and clean (`git status --porcelain` empty):
`.scratch/buildwarden/buildwarden-driver-container/build-link-container` at
`db739755f951a6024eeb4fbc10664b03d2731abd` (= origin/feat/build-link-container). Kit pin
`go list -m github.com/buildwarden/buildwarden` = `v0.7.0-dev.6`. The 2026-12-19
04:40 UTC native tick removed this worktree, and it was added again at the same head
and rebuilt. buildwarden/buildwarden feat/build-link-container moved from `c64c6a0f` to
`61bb89c0` (merge of program/componentization, build pass 2026-12-19); no native case
runs it. Both heads were checked against `dist/wf status` before marking.

Build, at the head: `make build` exit 0, `make warden` exit 0, `make test` exit 0
(every package ok), `go build -o dist/build-link-cases ./tools/build-link` exit 0.
Podman rootless ran `make build-link RUNTIME=podman BUILD_LINK_OUT=...`. The other
three ran its second line, `dist/build-link-cases -runtime R -out DIR`, directly so
the configuration could be given (`sudo env PATH=<go bin>:...` for rootful, and
`DOCKER_HOST` for docker rootless).

## Result: every case passes in all four configurations

Each configuration's final run passes all 17 lines, exit 0, leaving 0 containers and
0 networks beyond the runtime's own:

    doctor warden doctor reports each part
    1 the relay answers, in build mode
    1s the relay answers, in shell mode
    2 nothing else answers, in build mode
    2s nothing else answers, in shell mode
    3 nothing of an earlier build is visible
    4-network-ipv6 a broken build network refuses the build
    4-network-member a broken build network refuses the build
    4-build-namespace-rule a broken build namespace refuses the build
    4-build-namespace-ipv6 a broken build namespace refuses the build
    4-resolver-rules a broken build namespace refuses the build
    4-relay-namespace-rule a broken relay namespace refuses the build
    4-relay-namespace-hook-rule a broken relay namespace refuses the build
    4-relay-namespace-ipv6 a broken relay namespace refuses the build
    4-net-raw a broken build container refuses the build
    4-host-mount a broken build container refuses the build
    4-engine a remote engine refuses the build and blocks doctor

| Configuration | Command | Exit |
|---|---|---|
| podman rootless (rootless=true, user jeff) | `make build-link RUNTIME=podman BUILD_LINK_OUT=$S/out-podman-rootless` | 0 |
| podman rootful (rootless=false, root through sudo) | `sudo env PATH=... dist/build-link-cases -runtime podman -out $S/out-podman-rootful` | 0 |
| docker rootless (user jeff, DOCKER_HOST=unix:///run/user/1000/docker.sock) | `env DOCKER_HOST=... dist/build-link-cases -runtime docker -out $S/out-docker-rootless` | 0 |
| docker rootful (system daemon, root through sudo) | `sudo env PATH=... dist/build-link-cases -runtime docker -out $S/out-docker-rootful` | 0 |

`$S` = `.scratch/session-build-link-container` on the machine (logs under `logs/`).

## Host changes, and the earlier runs they explain

None of these changes product code, a case or an expectation. Each is named in its
run's log, and each was removed after the run.

- **ufw on rootful runs.** The host's ufw is active with its default deny incoming,
  and on a rootful bridge a container's traffic to the host is incoming. In the first
  rootful runs, the kernel's `UFW BLOCK` log showed it dropping:
  - the relay's DNS queries to podman's resolver on the gateway (`100.64.87.1:53`),
    so podman rootful case 1 could not resolve or fetch example.com;
  - the relay's plain HTTP upstream to the host's own addresses (the firecracker slot
    addresses `100.64.88.x` and the public address). In case 2 on both engines, the
    relay then hung instead of answering `502`, and the probe saw `silent`. The
    relay's ledger records every one of those requests.

  With Jeff's approval, the rootful reruns ran with a temporary
  `ufw allow in from 100.64.87.0/24` (warden's build networks only), deleted after
  each run (`ufw status numbered` before and after in `logs/ufw-*.log`). Rootless
  runs never cross the host's firewall, and passed without it.
- **Docker Hub's anonymous pull limit.** The relay is built from source with
  `FROM alpine:latest`, and every build checks that image against Docker Hub. A full
  run makes about twenty of those checks. Docker rootful and docker rootless runs
  failed late case 4 faults (`error building relay image`), and the daemons logged
  `429 Too Many Requests`. The final docker rootful run used Jeff's Docker Hub login
  (`/root/.docker/config.json`, which he made and which stays) and, for that run only,
  `registry-mirrors: ["https://mirror.gcr.io"]` in `/etc/docker/daemon.json`.
  That file was absent before, was removed after, and docker was restarted on each
  side; `warden-firecracker.service` stayed active with all slots. The idea
  `relay-base-image-check-cadence` (Jeff: at most once an hour) is filed for the cause.
- **A runner cut off.** The first docker rootless run stopped after case 1s when the
  session that started it ended (logs/docker-rootless.cutoff.log).

Earlier runs, kept for the record: `logs/first-rootful/` (ufw), and
`logs/docker-rootless.ratelimited.log`, `logs/docker-rootful.ratelimited*.log`
(Docker Hub). In every earlier run, each case that reached its check passed, apart
from the ufw drops above.

## Rerun at buildwarden 980d78894b35 (2026-12-20)

The trunk merge into buildwarden/buildwarden#195 (`980d78894b35bf59faba29697fdf34141df15dc1`,
docs only) made this pass stale, and the step was claimed again as `linux-amd64-tester1.attended-20261220T032821Z`. Worktrees
clean, driver at `db739755f951` (unchanged), buildwarden at `980d78894b35`. `make build`,
`make warden`, `make test` and the case program's build all exit 0
(`.scratch/session-build-link-container-2/logs/build.log`).

**All four configurations pass all 17 lines, exit 0, with 0 containers and 0 extra networks left**,
run one at a time in the order docker rootless, podman rootless, docker rootful, podman rootful.
Commands as above, with `$S` = `.scratch/session-build-link-container-2`.

Host changes for this run, each removed after (`logs/mirror.log`, `logs/ufw.log`):
- the temporary `ufw allow in from 100.64.87.0/24` for the two rootful runs, as above;
- `mirror.gcr.io` as docker.io's mirror on every engine: `/etc/docker/daemon.json`,
  `~/.config/docker/daemon.json` (rootless docker), and
  `/etc/containers/registries.conf.d/99-buildwarden-temp-mirror.conf` (podman). Both docker
  daemons were restarted on each side, and `warden-firecracker.service` stayed active with
  all slots. An earlier attempt with Jeff's Docker Hub login and no mirror hit that
  account's limit too ("pull rate limit for Docker Personal": docker rootful from case 3,
  and podman rootful's pull of `alpine:3.20`). Its rootless runs never started, because
  the rootful runs had left root-owned files in `dist/build-link-fault`. That ordering
  error was the session's, not the product's. Logs are in `logs/first/`.
