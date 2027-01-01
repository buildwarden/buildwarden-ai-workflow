# round-container: validate/linux-any at buildwarden-driver-container 5ec9edff16f1 (PR 17)

Session `linux-amd64-tester1.attended-20261226T223641Z`, run unattended on the coordinator's request, 2027-01-01
16:46 to 17:46Z, on `buildwarden-linux-kvm-tester1`: Ubuntu 24.04 on x86-64, Linux 6.8.0-155, Podman 4.9.3, Docker
29.10.2 (rootful: the systemd `docker`; rootless: `DOCKER_HOST=unix:///run/user/1000/docker.sock`), go1.27.5, no
finch. The head is `5ec9edff16f1b2021a14709d4e8a40b5efa1ae14`, in a detached, clean worktree, still the branch's head
at the end (`git ls-remote`). No `warden-driver-finch`, `-podman`, `-docker` or `-container` on `PATH`.

- `make build`, `make warden` and `GOFLAGS=-count=1 make test` each exit 0 (cmd 12.3 s, internal/container 20.2 s,
  guestfiles, tools/build-link, tools/netns-image, tools/statement ok).
- `dist/warden` is warden at the kit pin `v0.7.0-dev.11`; its `--version` says `dev`, as `make warden` stamps none.
  The released `warden` 0.7.0-dev.11 (the release's linux_amd64 archive, sha256 `b8bc53a0…2ae3f8` as in its
  `checksums.txt`; `warden --version`: `warden version 0.7.0-dev.11`) also built in each configuration, with the
  one-file driver (one-file case 1).
- Relay `1.0.0-dev.2`: all 64 `relay.log`s of the round say `relay 1.0.0-dev.2 started: mode container`; each
  configuration's first build printed `Downloading relay 1.0.0-dev.2 from
  https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/` and `Building relay image`.
- Base images from `public.ecr.aws/docker/library`, as AGENTS.md says: Docker Hub's pull limit stopped nothing.
- The release's file: the artifact `release` of the dry run 53152654910 (`release`, pull_request, success) at this
  head, the run of the PR's checks at it (`gh run download 53152654910 -n release -D release`, `chmod +x`).
  `warden-driver-container-linux-amd64` sha256 `1609cdc3…7e371`.

What ran as root, for docker rootful and podman rootful: `sudo env PATH=...` ran warden, the driver, the runtimes,
`make driver-conformance` and `make build-link`; removing `/root/.cache/warden/relay`; `kill` of the build's
processes in the interruptions (all four configurations). Temporary: `ufw allow in from 100.64.87.0/24` for the
rootful bridges, 17:15:44 to 17:44:53Z, then deleted (`ufw status` back to OpenSSH only). Rootless docker was
stopped and started again for names' case 4. Scripts and logs: `.scratch/session-rct` (on the machine); each
configuration's logs in `logs/<configuration>/`, and `driver-which.log`, `driver-list.log` and `driver-o1a.json`
there.

## Result: pass

The configurations ran in this order: podman rootless, docker rootless, docker rootful, podman rootful, each in its
own project directory. Each build names `--driver <runtime> --guest container:linux` and `--dockerfile Dockerfile`
(FROM `public.ecr.aws/docker/library/alpine:3.20`, `curl` of `http://` and `https://example.com/`, `warden-io post`
of an artifact) or `--script build.sh --image <image>`.

| Case | podman rootless | docker rootless | docker rootful | podman rootful |
|---|---|---|---|---|
| `driver list`, `driver which --guest container:linux --json`, `doctor --driver <rt>` | the driver beside warden; doctor `ok` | same | same | same |
| Relay 1: relay cache and `warden-relay-image` removed; first build downloads and builds the relay image, second prints neither; inspect; `relay.log` | SUCCEEDED ×2, 66 signatures valid, `relay 1.0.0-dev.2` | SUCCEEDED ×2, 64 valid | SUCCEEDED ×2, 64 valid | SUCCEEDED ×2, 66 valid |
| Relay 2: `relay_source` = the release's `relay_linux_amd64`; then the release directory with `relay_verify = "manifest"` | both SUCCEEDED, inspect valid | same | same | same |
| Relay 3: `relay_image` = `localhost/relay-test:v2` (the guide's Containerfile); a missing reference; `alpine:3.20` | `Using relay image: localhost/relay-test:v2`, SUCCEEDED; the missing one fails at its pull, nothing else tried; alpine: `the relay (public.ecr.aws/docker/library/alpine:3.20) cannot be run` and a fix naming `[driver.podman] relay_image`; the runtime's own `run` exit 127 | same, `run` 127 | same, `run` 127 | same, `run` 127 |
| Relay 4: `relay_image` with `relay_source`; `relay_image = "dev"` | both refused, no output directory | same | same | same |
| Interruptions: SIGINT, SIGTERM, the driver `kill -9`, warden `kill -9`, then `clean --driver <rt>` | 130 (`Tearing down environment...`), 1, 1, 137; no driver, container or network after each; clean `Removed 1 resource(s).` | 130, 1, 1, 137; nothing left | same | same |
| One-file 1: driver built with `holderImageRef=warden-holder:6f7c90694827d63d` and `netnsImageRef=warden-netns:79d0135912564fc4` (read from the holder container during a build, and the netns Containerfile's hash; both in `image ls`), alone in a directory, no `go` on `PATH` | `driver list` names the copy (`PATH`), doctor `ok`, the build SUCCEEDED and inspect valid, `driver.json` names the copy, one file, helper images unchanged | same | same | same |
| ... the same with the released `warden` 0.7.0-dev.11 | SUCCEEDED, inspect valid, relay 1.0.0-dev.2 | same | same | same |
| One-file 2: junk `warden-io` beside it | SUCCEEDED | SUCCEEDED | SUCCEEDED | SUCCEEDED |
| One-file 3: `dist/`'s driver alone | refused: `holder image: building ./cmd/warden-pause from source: ... is not inside a buildwarden-driver-container source tree`, `To fix: run 'make build' in the container driver's source tree ... and use a driver of its dist`; no relay line before it | same | same | same |
| One-file 4: plain `go build` | doctor and build refused: `this container driver was built without its guest files` and its fix; no container made | same | same | same |
| Release 3: the release's file first on `PATH` | `driver list` version `0.0.0-dryrun`, doctor `ok`; the build fails pulling `ghcr.io/buildwarden/holder@sha256:72864ff3…`, no image built in its place, no container or network | same | same | same |
| Release 4: `make build VERSION=0.0.0-native HOLDER_IMAGE=ghcr.io/buildwarden/holder@sha256:c0abf7ad…245d3 NETNS_IMAGE=warden-netns:79d0135912564fc4`, the published holder absent before | exit 0; the build pulls it and SUCCEEDED, inspect valid; the second pulls no helper image (only its base image, as each build does); `make build` again exit 0 | same | same | same |
| Input 1: `--dockerfile`; `--script` with `--image` in a directory with no Containerfile | both SUCCEEDED | same | same | same |
| Input 2: `WARDEN_RELAY_IMAGE=localhost/relay-nope:v0` | fails at the relay: `To fix: check that WARDEN_RELAY_IMAGE names an image the container runtime has or can pull` | same | same | same |
| Input 3: `WARDEN_IMAGE` and `--dockerfile` | `input: ... (--dockerfile; not used: WARDEN_IMAGE)`, default relay 1.0.0-dev.2, SUCCEEDED | same | same | same |
| Input 4: `--script` alone, `--image` alone, nothing named beside a `Dockerfile` and `build.sh` | each refused, no output directory | same | same | same |
| The coordinator's addition: HTTPS on a Red Hat-based image, `--script` in `public.ecr.aws/docker/library/fedora:41` | `NAME="Fedora Linux"`, `fetched-https`, `posted`; inspect: `OPEN GET https://example.com/`, the artifact | same | same | same |
| `make driver-conformance RUNTIME=<rt> DRIVER_CONFORMANCE_FLAGS="--base-image public.ecr.aws/docker/library/alpine:3.20 --skip shell"` | exit 0, `guest linux: pass (skipped with --skip: shell)` | exit 0 | exit 0 | exit 0 |
| `make build-link RUNTIME=<rt>` | exit 0, 17 pass | exit 0, 17 pass | exit 0, 17 pass | exit 0, 17 pass |
| After `clean --driver <rt>` at the end | no container, no network | same | same | same |

`WARDEN_*` variables were set through `native/native-run.sh` in the rootless configurations (`native-run.sh
WARDEN_RELAY_IMAGE=... -- <wt>/dist/warden ...`), and by `sudo env ... WARDEN_...=...` in the rootful ones.

**A release's file, once:** `go tool driver-release check release/registry-entry-<name>-linux-amd64.json
release/warden-driver-container-linux-amd64` for `finch`, `podman` and `docker`: each `ok, the digest, the platform
and the statement; describe was run`. Copied alone as `warden-driver-podman`: `make driver-conformance DRIVER=<it>
DRIVER_CONFORMANCE_FLAGS="--tier static"` exit 0, no `FAIL`.

**The names' cases, once:**

1. `--driver finch`, not installed: `driver "finch": finch is not on PATH`, `To fix: see .../docs/guide.md#requirements`;
   no output directory.
2. The driver as `warden-driver-container`, `--driver <its path>`: refused, `this file is the driver finch, podman
   or docker, by its name, and it is named warden-driver-container` / `To fix: name it warden-driver-finch,
   warden-driver-podman or warden-driver-docker`; no output directory.
3. `WARDEN_CTR_CLI=docker` (through `native-run.sh`): `podman does not read the settings of the old container
   driver: WARDEN_CTR_CLI: unset it, and name the runtime as the driver, as --driver docker`. `[driver.container]
   relay_image`: `... write it as [driver.podman] relay_image`. `--runtime docker`: `unknown flag --runtime for driver
   "podman"`, `To fix: name the runtime as the driver: --driver docker`. Each with no output directory.
4. Rootless docker stopped (`systemctl --user stop docker.service`): the build `--driver docker` exits 1, `container
   runtime docker is installed but not running ...`, `To fix: start Docker ... or choose another of finch, podman and
   docker with --driver`; podman and finch appear only in that fix, nothing else was tried; the output directory
   is left, as the guide says. Docker started again (`active`, 29.10.2).

The first run of names' 3 (the table) and 4 ran from the loop checkout, as the script's `native-run.sh` line before
them changed directory; 4 then failed on its missing `Dockerfile`. Both ran again from the project directory
(`names2.sh`); the results above are those. Nothing was left in the loop checkout.

## The end

No build container or network in any configuration; `ufw` as found; rootless docker running; the rootful runs'
files under the worktree's `dist/` and the session directory given back to jeff (`chown`). The published holder
image pulled by release 4 stays in each runtime's images, as a release's driver would leave it.
