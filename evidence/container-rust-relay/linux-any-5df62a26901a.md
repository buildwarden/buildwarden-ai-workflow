# container-rust-relay: validate/linux-any at buildwarden-driver-container 5df62a26901a

Machine linux-amd64-tester1 (host `buildwarden-linux-kvm-tester1`, DigitalOcean
Droplet, 2 vCPU Intel Cascade Lake, Ubuntu 24.04, Linux 6.8.0-155-generic), session
`linux-amd64-tester1.attended-20261224T195321Z` (worker
`host:linux-any/linux-amd64-tester1.attended-20261224T195321Z`, run on the
coordinator's request; Jeff not at the machine), 2026-12-24, 20:36 to 21:33 UTC.

Verdict: **pass**. Every case passes in all four configurations: docker and podman,
each rootless and rootful.

## Set-up

- buildwarden/buildwarden-driver-container `feat/container-rust-relay` at
  5df62a26901a4164dcc43bdeacbf82c15212c0af, worktree
  `.scratch/buildwarden/buildwarden-driver-container/container-rust-relay`, detached
  after `git fetch origin`, clean. Unchanged on the remote at the end (`git ls-remote`).
- buildwarden/buildwarden `feat/container-rust-relay` at
  b02d34eddc149510cc05122f2eeb93d811945d40 (docs only,
  `docs/book/src/guide/configuration.md`; no native case runs it). Unchanged at the end.
- Kit pin `v0.7.0-dev.7.0.20261224023534-84a205622f79`; worktree
  `.scratch/buildwarden/buildwarden/pin-84a20562` at 84a205622f79, `make build` exit 0.
- go1.27.5 linux/amd64 (mise; added to PATH: the dev driver cross-compiles
  warden-io with `go`, and a first try without it failed with `exec: "go":
  executable file not found in $PATH`, a set-up fault). GNU Make 4.3. Docker 29.10.2
  (rootful: systemd `docker`; rootless: `DOCKER_HOST=unix:///run/user/1000/docker.sock`,
  containerd snapshotter). Podman 4.9.3.
- Driver: `make build`, `make warden`, `GOFLAGS=-count=1 make test` (cmd 4.1 s,
  internal/container 45.0 s, tools/build-link ok) and `make lint` (0 issues): each exit 0.
- Order: podman rootless, docker rootless, docker rootful, podman rootful; one project
  directory per configuration. Rootful runs are `sudo env PATH=...` (root ran warden,
  the driver, the runtimes, make driver-conformance and make build-link for those two).
  Interruption signals were sent with `sudo kill` by pid (`pgrep -nx`).
- Temporary, all removed at 21:35 UTC: a `ufw allow in from 100.64.87.0/24` rule for the
  rootful bridges (added 21:05:30, deleted 21:33:11; `ufw status` back to OpenSSH
  only), and a `mirror.gcr.io` registry mirror for every engine
  (`~/.config/docker/daemon.json`, `/etc/docker/daemon.json`,
  `/etc/containers/registries.conf.d/99-buildwarden-temp-mirror.conf`), because Docker
  Hub returned `429 Too Many Requests` for `alpine:3.20` (see Notes).
- Logs: `.scratch/session-container-rust-relay/logs/<config>/`, build-link evidence in
  `bl-<config>/` (scratch, not pushed).

## Results, every configuration

| Case | podman rootless | docker rootless | docker rootful | podman rootful |
|---|---|---|---|---|
| `driver list` (container `*`, beside warden) / `doctor` | 0 / 0 | 0 / 0 | 0 / 0 | 0 / 0 |
| Relay 1: first build downloads and builds the image | pass | pass | pass | pass |
| Relay 1: second build prints neither line | pass | pass | pass | pass |
| Relay 2: `relay_source` binary; release dir with `manifest` | pass / pass | pass / pass | pass / pass | pass / pass |
| Relay 3: named local image | pass | pass | pass | pass |
| Relay 3: missing image fails, tries nothing else | exit 1 | exit 1 | exit 1 | exit 1 |
| Relay 3: `alpine:3.20` fails as "cannot be run"; runtime's `run` exit | exit 1; 127 | exit 1; 127 | exit 1; 127 | exit 1; 127 |
| Relay 4: both keys; `"dev"` | refused / refused | refused / refused | refused / refused | refused / refused |
| Frozen copy: list, doctor, build, inspect | 0 0 0 0 | 0 0 0 0 | 0 0 0 0 | 0 0 0 0 |
| SIGINT / SIGTERM / driver killed / warden killed | 130 / 1 / 1 / 137 | 130 / 1 / 1 / 137 | 130 / 1 / 1 / 137 | 130 / 1 / 1 / 137 |
| Left after each interruption and `warden clean` | 0 / 0 | 0 / 0 | 0 / 0 | 0 / 0 |
| `make driver-conformance` | exit 0 | exit 0 | exit 0 | exit 0 |
| `make build-link` | 17 of 17 | 17 of 17 | 17 of 17 | 17 of 17 |

"Left" is warden containers / warden networks, counted after every case group (13
counts per configuration, all 0). No warden-driver-container process remained.

### Relay case details

- Case 1 started, in each configuration, by removing only `<cache>/warden/relay`
  (`~/.cache/warden/relay` for jeff, `/root/.cache/warden/relay` under sudo, absent
  there) and every `warden-relay-image` image, as AGENTS.md at 5df62a2 words it. The
  default build (`FROM alpine:3.20`; `apk add curl`, `curl` over HTTP and HTTPS, and
  `warden-io post` of an artifact) printed `Downloading relay 0.1.0-dev.2 from
  https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/` and
  `Building relay image: warden-relay-image:2ee0093c491d...` the first time, neither the
  second. `warden inspect` of both: "All 66 signatures valid" (docker rootless: 64, see
  Notes), "All channels closed", GET http://example.com/ and https://example.com/, ARTIFACT
  POST /example.html. `relay.log` line 1: `relay 0.1.0-dev.2 started: mode container`.
  `driver.json` present in every output.
- Case 2: `relay_source` = a copy of the v0.1.0-dev.2 `relay_linux_amd64`, then the
  release directory (downloaded with `gh`) with `relay_verify = "manifest"`: both
  SUCCEEDED, inspect valid.
- Case 3: the guide's Containerfile built `localhost/relay-test:v1`; `Using relay image:
  localhost/relay-test:v1`, SUCCEEDED. Missing `localhost/relay-does-not-exist:v9`:
  `ERROR: the relay image: error pulling image ...: exit status 1` (podman: 125), fix
  naming `[driver.container] relay_image`, no other source tried. `alpine:3.20`: `ERROR:
  the relay (alpine:3.20) cannot be run: ...exec: "--mode=container": executable file
  not found in $PATH`, fix naming `relay_image`; `<rt> run --rm alpine:3.20
  --mode=container` exits 127 on both runtimes, both modes.
- Case 4: both keys: `relay_image ... and relay_source ...`, fix "remove one of them";
  `"dev"`: `is "dev": the driver no longer builds a relay from source`. Both exit 1 with
  nothing created.
- Interruptions: SIGINT `Interrupted, cleaning up...`, `build interrupted`; SIGTERM
  `Tearing down environment...`; driver killed: `the driver's teardown failed: driver
  defect: ... ended with neither stopped nor failed`, `lost the connection to the relay`;
  warden killed: 137. Each left nothing, and `warden clean` after them exit 0.

## Notes

- **Docker Hub rate limit.** Docker rootless was first run at 9504341 (stopped on the
  coordinator's note when the head moved; no result marked there). There build-link
  failed 14 of 16 and conformance's lifecycle checks failed, every one on
  `429 Too Many Requests` pulling `docker.io/library/alpine:3.20`, so the mirror was
  added before the 5df62a2 round. The mirror does not serve `docker manifest inspect`,
  which still got `toomanyrequests` on both docker engines; the driver then warns
  `failed to record environment: container runtime returned no image manifest for
  alpine:3.20` and writes no `environment.json` (one fewer record, hence 64
  signatures). This hit every docker rootless build, the pin's frozen build too, and two
  rootful interruption builds; the builds still succeeded with valid ledgers. A
  registry limit, not this change.
- **`warden clean --cache` ran in the 9504341 round,** before the coordinator's note.
  The first run printed "Nothing to clean."; the second removed 8 MB from
  `/home/jeff/.cache/warden`, which held only the relay my own first case-1 build had
  downloaded minutes earlier. `/root/.cache/warden` was empty. No other driver's state was
  lost. The 5df62a2 round removes only the relay directory and image.
- **Conformance with `WARDEN_CTR_CLI` set.** In the 9504341 round my runner had
  `WARDEN_CTR_CLI=docker` in the environment of `make driver-conformance`, and "static:
  config file and key refused (DRV-C6, DRV-C7, DRV-68)" failed: `a probe of run with
  config file .../wrongtype-0.toml (key "cli"): exit 0, error map[type:stopped]; want
  exit 1 and a fixable error naming them`. Without that variable (the step's command) it
  passes, as it does in every run here. It shows a wrong-typed `cli` key going
  unreported while `WARDEN_CTR_CLI` is set; reported to the coordinator for the
  item's owner, not counted against this step.
