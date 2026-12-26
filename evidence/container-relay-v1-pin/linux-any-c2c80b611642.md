# container-relay-v1-pin: validate/linux-any

- **Machine:** `linux-amd64-tester1` (host `buildwarden-linux-kvm-tester1`), Ubuntu 24.04 on
  x86-64. Podman 4.9.3, Docker 29.10.2.
  - Rootful docker is the systemd `docker`.
  - Rootless docker is `DOCKER_HOST=unix:///run/user/1000/docker.sock`.
- **Session:** `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-26 23:00 to 23:49 UTC.
- **Heads:** the ones the build and review marks name. They were unchanged at the end, and
  the worktrees were clean and detached at `origin/feat/container-relay-v1-pin`.
  - buildwarden/buildwarden-driver-container `c2c80b611642da792b60a2fce37356518405e43c`
    (PR 9). Its kit pin is buildwarden `67f43c75913b`.
  - buildwarden/buildwarden `68cdbb852d8a8456788a2a47f8dfc1a5fa96f392` (PR 215). This
    change is two documentation pages, which the item's note gives no linux-any command.
    Its error text was the one compared against (see "v0.1.0-dev.2" below).
- **Built in the driver's worktree:**
  - `make build`, `make warden` and `GOFLAGS=-count=1 make test` each exit 0.
  - The test packages: cmd 4.7 s, internal/container 45.1 s, tools/build-link ok.
- **What ran as root:**
  - For docker rootful and podman rootful: `sudo env PATH=...` ran warden, the driver, the
    runtimes and `make driver-conformance`.
  - Moving `/root/.cache/warden/relay` aside and back.
  - The temporary changes below.

The note's linux-any round ran on each of the four configurations. It has no
interruptions, frozen-copy comparison or build link, since the note says the change does
not reach them.

## Results, every configuration

The configurations ran in this order: podman rootless, docker rootless, docker rootful,
podman rootful. Each had its own project directory.

| Case | podman rootless | docker rootless | docker rootful | podman rootful |
|---|---|---|---|---|
| Case 1, first default build: `Downloading relay 1.0.0-dev.1` and `Building relay image` | yes, SUCCEEDED | yes, SUCCEEDED | yes, SUCCEEDED | yes, SUCCEEDED |
| Case 1, second build: neither line | SUCCEEDED | SUCCEEDED | SUCCEEDED | SUCCEEDED |
| `inspect -v` of both: HTTP and HTTPS `example.com`, the artifact | 66 valid each | 66 valid each | 64 valid each\* | 66 valid each |
| `relay.log`: `relay 1.0.0-dev.1 started: mode container` | yes | yes | yes | yes |
| Trailing download, 30 s: build | SUCCEEDED | SUCCEEDED | SUCCEEDED | SUCCEEDED |
| ... `relay.log` has `wait at completion: up to 30s` | yes | yes | yes | yes |
| ... the ledger holds the download whole: `CLOSE ▶ in (3560401 bytes)` | yes, 63 valid | yes, 63 valid | yes, 61 valid\* | yes, 63 valid |
| The same with `relay_source` v0.1.0-dev.2 | exit 1, the page's error | exit 1, the page's error | exit 1, the page's error | exit 1, the page's error |
| `make driver-conformance` | exit 0, 35 ok | exit 0, 35 ok† | exit 0, 35 ok† | exit 0, 35 ok† |
| Containers or networks left | 0 | 0 | 0 | 0 |

\* No `environment.json`: "WARNING: failed to record environment: container runtime returned
no image manifest for alpine:3.20". The cause is Docker Hub's `toomanyrequests` on `docker
manifest inspect`, which the mirror does not serve. The same was seen in container-rust-relay's
linux-any evidence. It costs one record, and the ledgers are valid.

† The first try failed on Docker Hub's rate limit, and these results are the rerun through a
mirror. See "Docker Hub rate limit".

### Case 1

- **Before the first build:** on each configuration, `~/.cache/warden/relay` was moved aside.
  That is jeff's for the rootless configurations (3 entries) and root's for the rootful ones
  (1 entry). Every `warden-relay-image:*` image in that engine was removed. Nothing else was
  cleared, and `warden clean --cache` was not run.
- **After the configuration:** the downloaded `relay` directory was set aside and the
  original put back. jeff's has 3 entries and root's has 1, as found.
- **The project:** `FROM alpine:3.20`. It runs `curl` of `http://example.com/` and
  `https://example.com/`, then `warden-io post` of the HTTPS page as the artifact
  `example.html`.

### The trailing download

- **The setting:** `warden.toml` has `[relay] trailing_download_timeout_seconds = 30`.
- **The project:** its `RUN` leaves this running and ends after `sleep 1`:

  ```
  nohup curl -fsSL --limit-rate 1M -o /tmp/bg.bin https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/linux-vm_amd64_initramfs &
  ```

  The file is 3,560,401 bytes, so the download takes about 3.5 s.
- **The relay's log** in podman rootless, as an example:
  - `23:05:17.773 wait at completion: up to 30s`
  - `23:05:19.862 completed with exit code 0: the ledger finished and acknowledged`
- **The ledger:** in each configuration it has the redirect to `release-assets.githubusercontent.com`
  and its body `CLOSE ▶ in (3560401 bytes)`, the whole file.

### v0.1.0-dev.2

The same project and setting, plus `[driver.container] relay_source =
"https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/"`.

- **The run:** `Downloading relay 0.1.0-dev.2` and `Building relay image`, then exit 1 at
  the claim with:

  ```
  [warden] ERROR: this driver's relay does not take [relay] trailing_download_timeout_seconds (relaycfg: claim rejected: HTTP 400: invalid claim: unknown field "trailing_download_timeout_seconds")
    To fix: remove [relay] trailing_download_timeout_seconds from warden.toml, or set it to 0, for builds with this driver
  ```

- **Against the page:** this is the error in buildwarden's configuration page at 68cdbb8,
  with `<the relay's reply>` filled in.

### The suite

```
make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=<podman|docker> --base-image alpine:3.20 --skip shell"
```

- **How it ran:** with `WARDEN_CTR_CLI` unset. Rootful runs had `sudo env PATH=...`.
  Docker rootless had `DOCKER_HOST`.
- **Every configuration:** exit 0, 35 ok and `guest linux: pass (skipped with --skip:
  shell)`.

## Docker Hub rate limit, and the temporary changes

The first try of three configurations failed on Docker Hub's rate limit. Every failure
is `error pulling image alpine:3.20: exit status 1` (docker) or `125` (podman):

- docker rootless conformance (8 lifecycle FAIL);
- every docker rootful and podman rootful case.

`docker pull alpine:3.20` showed `429 Too Many Requests` on both docker engines. Those logs
are kept in `.scratch/session-crp/logs/first-try/`.

Podman rootless and docker rootless's builds had already passed, and were kept. Then, all
removed by 23:49 UTC:

- **A `mirror.gcr.io` registry mirror** for every engine, as in container-rust-relay's
  round, added 23:37:27:
  - `/etc/docker/daemon.json` and `~/.config/docker/daemon.json`, each with
    `registry-mirrors`, followed by a restart of the docker daemons.
  - `/etc/containers/registries.conf.d/99-buildwarden-temp-mirror.conf`.

  All three files were deleted at 23:49:12 and both docker daemons restarted. `docker info`
  then showed no mirror, and the directory holds only `shortnames.conf`.
- **A `ufw allow in from 100.64.87.0/24` rule** for the rootful bridges, during the
  rootful runs:
  - first try: 23:13:54 to 23:36:52;
  - rerun: about 23:40 to 23:48:48.

  `ufw status` is back to OpenSSH only.

The rerun covered docker rootless conformance, docker rootful whole and podman rootful
whole.

## End state

- 0 containers in every engine.
- The relay caches are as found.
- No mirror and no added ufw rule remain.
- The worktree is clean.
- Logs are in `.scratch/session-crp/logs/<config>/`.
