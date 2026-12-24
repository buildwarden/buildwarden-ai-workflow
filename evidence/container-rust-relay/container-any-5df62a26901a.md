# container-rust-relay: validate/container-any at buildwarden-driver-container 5df62a26901a

Machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300, Git Bash), session
`windows-desktop.attended-20261224T203225Z` (attended worker `host:container-any/windows-desktop.attended-20261224T203225Z`, on the coordinator's request; Jeff not
at the machine), 2026-12-24 20:32-21:20Z.

Rerun after `5df62a2`, which changed `internal/container/relay.go` (an exec failure
told by the OCI runtime's words when the exit code is 1, for finch), its test, and
AGENTS.md's relay cases 1 and 3. Product code changed, so the whole suite ran again,
nothing carried. The earlier round is `evidence/container-rust-relay/container-any-950434127184.md`;
the project, case configs (`.scratch/crr-cases/*.toml`), release directory, helper and
toolchain are the same as there, and are described there.

## Set-up

- buildwarden/buildwarden-driver-container `feat/container-rust-relay` at
  5df62a26901a4164dcc43bdeacbf82c15212c0af: worktree
  `.scratch/buildwarden/buildwarden-driver-container/container-rust-relay` moved, detached,
  to `origin/feat/container-rust-relay` after `git fetch origin`, clean; the ignored
  `dist/` of the earlier round removed before building.
- buildwarden/buildwarden `feat/container-rust-relay` at
  b02d34eddc149510cc05122f2eeb93d811945d40, unchanged, docs only.
- Kit pin unchanged: `v0.7.0-dev.7.0.20261224023534-84a205622f79`; pin worktree
  `.scratch/buildwarden/buildwarden/pin-84a20562` at 84a205622f79, clean, its earlier `make build` used.
- `make build`, exit 0; `make warden`, exit 0.
- Podman client 5.8.3, server 5.8.9 (machine running since the earlier round).
  Before any case: `podman ps -a` empty, networks only `podman`.
- Relay case 1's start, as AGENTS.md now has it: removed only the relay's own state,
  both made by the earlier round: `rm -rf %LOCALAPPDATA%\warden\relay` and `podman rmi
  localhost/warden-relay-image:ecd28656...`, exit 0 (`Untagged: ...`, `Deleted:
  091b365f0600...`). Afterwards no `warden-relay-image` image.

## Case D1: driver list and doctor - passes

`$D/dist/warden.exe driver list`, exit 0: `container * ...\container-rust-relay\dist\warden-driver-container.exe
beside warden`. `$D/dist/warden.exe doctor`, exit 0: the same lines as the earlier
round (`container runtime: podman`, five `build link:` lines, `ok`).

## Case R1: nothing set, twice - passes

`build -o out-r1a .`, exit 0 (build qigrrhiu):

```
[warden] Downloading relay 0.1.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/
[warden] Building relay image: warden-relay-image:ecd28656417bc92aa2153aa4b414d1a73cd6a9b01bcfa7975e185a1d96c0a8c7
artifact stored: example.html (577 bytes)
warden: build SUCCEEDED (output: out-r1a)
```

`build -o out-r1b .`, exit 0 (build t1chanhn): neither line, `artifact stored: example.html (577 bytes)`,
`warden: build SUCCEEDED`. `inspect` of each, exit 0: `✅ GET http://example.com/ (577
bytes)`, `✅ GET https://example.com/ (577 bytes)`, `SIGNATURES: ✅ All 66 signatures
valid`, `COMPLETENESS: ✅ All channels closed`. `relay.log` of each: `INFO relay
0.1.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0`.

## Case R2: relay_source - passes

- `r2a.toml` (the local binary): exit 0 (build vn0zepx8), `warden: build SUCCEEDED`,
  `inspect`: 66 signatures valid, all channels closed; `relay.log`: `relay 0.1.0-dev.2 started`.
- `r2b.toml` (the release directory, `relay_verify = "manifest"`): exit 0 (build v02v0jod), the same.

## Case R3: relay_image - passes

- `relay_image = "localhost/crr-relay:v1"`: a first run (build qa8tmwf3) failed with
  `the relay image: error pulling image localhost/crr-relay:v1: exit status 125`, as it
  should: the earlier round had untagged that image and this round's set-up had deleted
  it, so it was not there to use (a harness slip, not a result). `podman build -t
  localhost/crr-relay:v1 .` in `.scratch/crr-cases/relimg` (the guide's Containerfile),
  exit 0, then again: exit 0 (build i86s0p0w), `[warden] Using relay image:
  localhost/crr-relay:v1`, `artifact stored: example.html (577 bytes)`, `warden: build
  SUCCEEDED`; `relay.log`: `relay 0.1.0-dev.2 started`.
- `relay_image = "ghcr.io/buildwarden/no-such-relay-image:v0"`: exit 1 (build u3v78fre),
  `[warden] ERROR: the relay image: error pulling image ghcr.io/buildwarden/no-such-relay-image:v0: exit status 125`,
  `To fix: check that [driver.container] relay_image in ...\r3b.toml names an image the
  container runtime has or can pull`. No `Downloading relay` or `Building relay image`
  line (`grep -c` 0).
- `relay_image = "alpine:3.20"`: exit 1 (build ej7v47vg):

  ```
  [warden] ERROR: the relay (alpine:3.20) cannot be run: Error: crun: executable file `--mode=container` not found in $PATH: No such file or directory: OCI runtime attempted to invoke a command that was not found
    To fix: check that [driver.container] relay_image in ...\r3c.toml names a relay for this machine, or an image whose entry point is one
  ```
  The runtime's own `podman run --rm alpine:3.20 --mode=container --claim-addr=0.0.0.0:8301
  --build-if=eth0`: exit **127**, `crun: executable file `--mode=container` not found in
  $PATH`. So on podman the driver still takes the exit code, and the change's new path
  (exit 1 with `OCI runtime create failed` and `exec: "`) is not reached here; that is
  finch's to show.

## Case R4: refusals - passes

- `r4a.toml` (relay_image and relay_source): exit 1, `[warden] ERROR: [driver.container]
  relay_image in ...\r4a.toml and [driver.container] relay_source in ...\r4a.toml are both
  set: a named relay image is not taken from a release`, `To fix: remove one of them; ...`.
  `doctor --config ../r4a.toml`, exit 1, the same error.
- `r4b.toml` (`relay_image = "dev"`): exit 1, `... is "dev": the driver no longer builds a
  relay from source`, `To fix: remove it to use the released relay, or set relay_source
  to a relay binary you built`.
- `WARDEN_IMAGE=dev`: exit 1, `[warden] ERROR: WARDEN_IMAGE is "dev": the driver no longer
  builds a relay from source`.

None printed a `Build ID` or made an output directory, a container or a network.

## Case I: interruptions - passes

Project `.scratch/crr-cases/slow`, the same helper (`scratchpad/interrupt/interrupt.exe`):

- Ctrl-C (build ma290d1m): `GenerateConsoleCtrlEvent(CTRL_C_EVENT): 1`, `warden exit code 130
  after 2.495s`, `driver 54324 alive 15s after warden exit: false`; warden: `Interrupted,
  cleaning up... (press ctrl+c again to force)`, `warden: build interrupted`.
- Driver killed (build iql16dfm): `TerminateProcess driver 18916 <nil>`, `warden exit code 1
  after 2.586s`; warden removed `warden-build-`, `warden-relay-`, `warden-holder-iql16dfm`,
  network `warden-iql16dfm` and its temporary directory, then `warning: the driver's
  teardown failed: driver defect: ... ended with neither stopped nor failed`, `warden:
  build FAILED`, `ERROR: build failed: lost the connection to the relay`.
- warden killed (build srrw2j9g): `TerminateProcess warden 53252 <nil>`, `driver 28800
  alive 15s after warden exit: false`.
- `$D/dist/warden.exe clean`, exit 0: `Kept the cache (17205 MB, ...)`, `Removed 2 resource(s).`

After each and after `clean`: `podman ps -a` empty, networks only `podman`.

## Case C: driver conformance with podman - passes (on the second run)

`make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=podman
--base-image alpine:3.20 --skip shell"`:

- First run, exit 2, `guest linux: fail`: `diagnostics`, `two at once`, `clean` and
  `exited` each `waiting for relay-started: no message within 1m0s`, their logs ending at
  `Trying to pull docker.io/library/alpine:3.20...`. The make build-link run straight after
  shows the cause: `toomanyrequests: You have reached your unauthenticated pull rate
  limit` from Docker Hub. Environmental, not the item: kept as `round2/conf-ratelimited.log`.
- `podman pull docker.io/library/alpine:3.20` then took 1.2 s. Second run, exit 0:
  `guest linux: pass (skipped with --skip: shell)`, 34 `ok` lines (`relay shapes (DRV-71)`,
  `relay keys refused`, `orphaned`, `kill`, `exited` among them), skips only `ext with no
  request`, `keep` and `shell`.

## Case B: make build-link with podman - passes (on the second run)

`make build-link RUNTIME=podman BUILD_LINK_OUT=...`:

- First run, exit 2: `1 the relay answers, in build mode : fail` and `2 nothing else
  answers : fail`, each `error pulling image docker.io/library/alpine:3.20: exit status 125`
  with Docker Hub's `toomanyrequests`; every case 3 and 4 passed. Kept as `round2/bl-ratelimited/`.
- Second run, exit 0: `doctor`, `1`, `2`, `3` and all 13 `4-*` cases `pass`; `1s`/`2s` `not
  run (no script(1) here; expected on windows)`.

Finding (not this item's, the trunk words it the same way): a pull refused by Docker
Hub's rate limit is reported as `This is a bug in the driver "container" ...; report it
at .../issues/new`, though it is the registry's limit and the user can fix it by
signing in or waiting.

## Case P: the pin's warden and driver - same outcome

`$P/dist/warden doctor`, exit 0. `$P/dist/warden build -o out-pin .`, exit 0 (build
w8sojgs3): `[warden] Building relay from source...` (the frozen copy's Go relay),
`artifact stored: example.html (577 bytes)`, `warden: build SUCCEEDED`; `inspect`: both GETs,
66 signatures valid, all channels closed. As in the earlier round, the differences are
the trunk's `build link:` doctor lines and the relay.

## Cleanup and heads

- `podman rmi localhost/crr-relay:v1` (R3's tag), exit 0. Left as the guide documents:
  `warden-relay-image:ecd28656...`, `%LOCALAPPDATA%\warden\relay\`. The podman machine is left running.
- `podman ps -a` empty, networks only `podman`.
- Before marking, after `git fetch`: driver-container still 5df62a26901a4164dcc43bdeacbf82c15212c0af,
  buildwarden still b02d34eddc149510cc05122f2eeb93d811945d40; worktree clean.

## Result

Pass: every case ran at the pushed heads and showed what the design and AGENTS.md
expect, conformance and build-link on their second run after Docker Hub's rate limit
cleared.
