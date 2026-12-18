# extract-container: validate/macos-finch at buildwarden-driver-container 309e415bf034

## Session macbook.attended-20261218T023127Z, 2026-12-17 18:44 to 18:56 PST: buildwarden at ab495735e063

Owed again because buildwarden's `feat/extract-container` moved `fc7e0ceb7` ->
`ab495735e` (merge of `program/componentization`). Every case was run again at
the current heads; nothing is carried over from the session below.

Worker `host:macos-finch/macbook.attended-20261218T023127Z` (attended). Mac,
Apple silicon (arm64), macOS 27.2.1, `go1.26.5 darwin/arm64`, finch v1.19.0,
its VM `Running`. No podman or docker installed. `which -a warden
warden-driver-container`: not found. Load average about 2 at the start.

Worktrees, detached, clean:

- `.scratch/buildwarden/buildwarden-driver-container/extract-container` at
  `309e415bf0345008fd166f077fe73158387f6d90` (unchanged; the branch is merged
  into the driver repository's `program/componentization`, now `f378de3ac440`,
  and `feat/extract-container` is gone there, so the commit is tested
  detached). Kit pin `go list -m github.com/buildwarden/buildwarden` =
  `v0.7.0-dev.6`.
- `.scratch/buildwarden/buildwarden/extract-container` checked out at
  `ab495735e063f5aca15426ecf4fa1948baf87661` (= `origin/feat/extract-container`).
  `git diff --stat origin/program/componentization...ab495735e063`: 8 files,
  `AGENTS.md` and 7 under `docs/book/`, so docs only; no native case runs its
  code. The driver builds warden, the relay and driver-conformance at the pin,
  not at this head.
- `.scratch/buildwarden/buildwarden/pin-848a2027` at
  `848a202778d07df6a91e8c66ef3aef8733dbe71b` (`v0.7.0-dev.6`), for case 8.

`D` the driver worktree, `P` the pin worktree, `C`
`.scratch/cases-extract-container-macos-finch` (all under the loop checkout).
Projects in `C` as in the session below: `proj` (`FROM alpine:3.20`, `RUN wget
-q -O /tmp/latest.yaml
https://dl-cdn.alpinelinux.org/alpine/v3.20/releases/aarch64/latest-releases.yaml
&& warden-io post /tmp/latest.yaml latest.yaml`); `proj-dev` (`relay_image =
"dev"`), `proj-nopull` (`relay_image =
"ghcr.io/buildwarden/relay:v0.0.0-does-not-exist"`), `proj-cli` (`cli =
"finch"`), `proj-cli-podman` (`cli = "podman"`), `proj-nostart`
(`start_finch_vm = false`), each the same Containerfile plus a `warden.toml`
with that one `[driver.container]` key; `slow` (`FROM alpine:3.20`, `RUN echo
started-long-step && sleep 300`).

Result: **pass**. Every case, 1 to 8, ran and showed what the design expects.

### Repository's validation

```
cd D; make test                      # exit 0, but every package "(cached)"
cd D; GOFLAGS=-count=1 make test     # exit 0 (load average 1.43 after)
ok   .../cmd/warden-driver-container  1.274s
?    .../cmd/warden-pause             [no test files]
ok   .../internal/container          54.321s

cd D; make build warden              # exit 0
go build -o dist/warden-driver-container ./cmd/warden-driver-container
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden

cd P; make build                     # exit 0
Signed warden-driver-vz with virtualization entitlement (identity: -)
dist/: warden, warden-driver-container, warden-driver-vz, warden-io-*, warden-relay-*
```

No flaky test this time (`TestDoctorReasksFinchOnlyWhenItTimedOut` passed).

### Case 1: driver list and doctor — as expected

```
cd C/proj; D/dist/warden driver list           # exit 0
container    *  /Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/extract-container/dist/warden-driver-container  beside warden

cd C/proj; D/dist/warden doctor                # exit 0
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
container runtime: finch
ok
```

### Case 2: default build — as expected

```
cd C/proj; D/dist/warden build -o ../out-default --timeout 20m . > ../default.log 2>&1
                                               # exit 0, 18:45:54 to 18:46:02
[warden] Build ID: f3gbslzb
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
artifact stored: latest.yaml (3940 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: ../out-default)

ls C/out-default/inputs                        # Containerfile  build.sh
C/out-default/driver.json: "name": "container", "version": "dev", "contract": 1,
  "path": ".../buildwarden-driver-container/extract-container/dist/warden-driver-container",
  "sha256": "747f1667fafab59840ea2a1fc50fa7058274b1fb40df6b3d4bbb856363aad11c",
  "found": "beside-warden", "shadowed": []
shasum -a 256 D/dist/warden-driver-container   # 747f1667...aad11c (the same)

D/dist/warden inspect C/out-default            # exit 0
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  oci-image/v1  payload verified
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/releases/aarch64/latest-releases.yaml (3940 bytes)
  SIGNATURES: ✅ All 14 signatures valid
  COMPLETENESS: ✅ All channels closed
```

Afterwards `finch ps -a` empty, `finch network ls` only `bridge`, `host`, `none`.

### Case 3: `warden shell` under `script(1)` — as expected

```
cd C/proj; (sleep 25; printf 'echo in-shell-$((6*7))\nexit 7\n') | script -q ../shell7.log D/dist/warden shell -o ../out-shell7 . >/dev/null 2>&1
                                     # exit 7
[warden] Dropping into shell (exit to tear down)...
/work # echo in-shell-$((6*7))
in-shell-42
/work # exit 7
FATA[0020] exec failed with exit code 7
[warden] Tearing down environment...

cd C/proj; (sleep 25; printf 'exit 0\n') | script -q ../shell0.log D/dist/warden shell -o ../out-shell0 . >/dev/null 2>&1
                                     # exit 0
[warden] Dropping into shell (exit to tear down)...
/work # exit 0
[warden] Tearing down environment...
```

Afterwards `finch ps -a` empty.

### Case 4: `relay_image` — as expected

```
cd C/proj-dev; D/dist/warden build -o ../out-dev --timeout 20m . > ../dev.log 2>&1      # exit 0
[warden] config: .../proj-dev/warden.toml (found in the working directory)
[warden] Building relay from source...
artifact stored: latest.yaml (3940 bytes)
warden: build SUCCEEDED (output: ../out-dev)

cd C/proj-nopull; D/dist/warden build -o ../out-nopull --timeout 20m . > ../nopull.log 2>&1   # exit 1
[warden] Using relay image: ghcr.io/buildwarden/relay:v0.0.0-does-not-exist
level=fatal msg="failed to resolve reference \"ghcr.io/buildwarden/relay:v0.0.0-does-not-exist\": ...: not found"
[warden] Tearing down environment...
[warden] driver container: error pulling image ghcr.io/buildwarden/relay:v0.0.0-does-not-exist: exit status 1
warden: build FAILED
[warden] ERROR: driver "container" (.../dist/warden-driver-container): error pulling image ghcr.io/buildwarden/relay:v0.0.0-does-not-exist: exit status 1
  This is a bug in the driver "container" (...) version dev; report it at https://github.com/buildwarden/buildwarden-driver-container/issues/new
```

No fallback: no "Building relay from source" after the failed pull; no
container left.

### Case 5: interruptions mid-build — as expected

`C/interrupt.sh <mode> <warden> <project> <out> <log>` (written for this
session, as the one below): starts `warden build -o <out> --timeout 20m .` in
the background, waits for `started-long-step` in its log plus 5 s, takes
warden's child driver (`pgrep -P <warden> -f warden-driver-container`), sends
`kill -INT <warden>`, `kill -TERM <warden>`, `kill -KILL <driver>` or `kill
-KILL <warden>`, waits for warden, and 15 s later checks the driver with `kill
-0`. `C/check.sh` after each: `finch ps -a`, `finch network ls`, host
processes matching warden/nerdctl/finch/limactl/driver-conformance other than
finch's VM processes, `warden-relay` images, `$TMPDIR/warden-container-*`.
`started-long-step` was in each log before the signal.

```
C/interrupt.sh int D/dist/warden C/slow C/out-int C/int.log
warden pid 21993 / driver pid 22002 / sent int at 18:47:32
warden exit 130 after 2s
driver 22002 gone 15s after warden exit
  log: Interrupted, cleaning up... (press ctrl+c again to force)
       [warden] Tearing down environment...
       warden: build interrupted

C/interrupt.sh term D/dist/warden C/slow C/out-term C/term.log
warden exit 1 after 2s
driver 22305 gone 15s after warden exit
  log: [warden] Tearing down environment...
       warden: build terminated (SIGTERM)

C/interrupt.sh kill-driver D/dist/warden C/slow C/out-kill-driver C/kill-driver.log
warden exit 1 after 2s
driver 22602 gone 15s after warden exit
  log: Removing container: warden-build-kw5iq5zc
       Removing container: warden-relay-kw5iq5zc
       Removing container: warden-holder-kw5iq5zc
       Removing network: warden-kw5iq5zc
       Removing image: warden-relay:kw5iq5zc
       Removing /var/folders/.../T/warden-container-kw5iq5zc-669335857
       [warden] warning: the driver's teardown failed: driver defect: the driver "container" (...) ended with neither stopped nor failed
       warden: build FAILED
       [warden] ERROR: build failed: lost the connection to the relay

C/interrupt.sh kill-warden D/dist/warden C/slow C/out-killw C/killw.log   (build treqlrla)
warden exit 137 after 0s
driver 22906 gone 15s after warden exit
```

After each of the four, `check.sh`: `finch ps -a` empty, networks only
`bridge`, `host`, `none`, no warden, driver or extra finch process, no
`warden-relay` image, no `warden-container-*` directory. Then:

```
cd C/slow; D/dist/warden clean       # exit 0
Cleaning up after build treqlrla (container)
Kept the cache (85435 MB, /Users/jeff/Library/Caches/warden); --cache removes it
Removed 1 resource(s).
```

After it, `check.sh` the same, empty.

### Case 6: runtime selection — as expected

```
cd C/proj; D/dist/warden build --runtime finch -o ../out-rt-flag .         # exit 0
warden: build SUCCEEDED (output: ../out-rt-flag)
cd C/proj; WARDEN_CTR_CLI=finch D/dist/warden build -o ../out-rt-env .     # exit 0
warden: build SUCCEEDED (output: ../out-rt-env)
cd C/proj-cli; D/dist/warden build -o ../out-rt-cfg .                      # exit 0  (cli = "finch")
[warden] config: .../proj-cli/warden.toml (found in the working directory)
warden: build SUCCEEDED (output: ../out-rt-cfg)

cd C/proj; D/dist/warden build --runtime podman -o ../out-rt-podman-flag . # exit 1
[warden] ERROR: --runtime names the container runtime podman, which is not installed (not found on PATH)
  To fix: install Podman, or pass --runtime another runtime, or leave it out
ls -d out-rt-podman-flag             # No such file or directory
cd C/proj; WARDEN_CTR_CLI=docker D/dist/warden build -o ../out-rt-docker-env .   # exit 1
[warden] ERROR: WARDEN_CTR_CLI names the container runtime docker, which is not installed (not found on PATH)
  To fix: install Docker, or set WARDEN_CTR_CLI to another runtime, or unset it
ls -d out-rt-docker-env              # No such file or directory
cd C/proj-cli-podman; D/dist/warden build -o ../out-rt-podman-cfg .        # exit 1  (cli = "podman")
[warden] ERROR: [driver.container] cli in .../proj-cli-podman/warden.toml names the container runtime podman, which is not installed (not found on PATH)
  To fix: install Podman, or set it to another runtime, or remove it
ls -d out-rt-podman-cfg              # No such file or directory

(no warden, nerdctl or driver-conformance process and `finch ps -a` empty before stopping the VM)
finch vm stop                        # exit 0; finch vm status: Stopped
cd C/proj-nostart; D/dist/warden build -o ../out-nostart .                 # exit 1  (start_finch_vm = false)
[warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
  To fix: start its VM: finch vm start; a build starts it itself when [driver.container] start_finch_vm is true, and it is false in .../proj-nostart/warden.toml
ls -d out-nostart                    # No such file or directory; finch vm status: Stopped
cd C/proj-nostart; D/dist/warden doctor                                    # exit 1, the same ERROR and fix

cd C/proj; D/dist/warden build -o ../out-vmstart --timeout 20m .           # exit 0
[warden] finch's VM is stopped; starting it (finch vm start), as [driver.container] start_finch_vm is true (the default)
level=info msg="Starting existing Finch virtual machine..."
level=info msg="Finch virtual machine started successfully"
[warden] Build ID: 8oxdn4bc
artifact stored: latest.yaml (3940 bytes)
warden: build SUCCEEDED (output: ../out-vmstart)
finch vm status                      # Running
```

### Case 7: driver conformance with finch — as expected

```
cd D; make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=finch --base-image alpine:3.20 --skip shell" > C/conf.log 2>&1
                                     # exit 0, 18:49:24 to 18:51:31
dist/driver-conformance --driver dist/warden-driver-container --driver-arg=--runtime=finch --base-image alpine:3.20 --skip shell
run: qualification; guests linux
ok   static: describe (DRV-36) ... 17 static cases ok
skip static: relay shapes (DRV-71): the driver declares no compatible entry
skip static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C7): the driver lists none of the relay's keys
skip static: ext with no request (DRV-34): ext is not listed
ok   lifecycle[linux]: probe / sequence / success / inputs / failure / stop / end of input
ok   lifecycle[linux]: orphaned (DRV-51)
ok   lifecycle[linux]: kill (DRV-24, DRV-61, DRV-C10)
ok   lifecycle[linux]: reap / diagnostics / two at once / clean
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
ok   lifecycle[linux]: exited (DRV-48)
ok   lifecycle[linux]: doctor (DRV-25)
guest linux: pass (skipped with --skip: shell)
```

Every verdict run is `ok`; no `FAIL` line. The suite is the pin's (built from
`github.com/buildwarden/buildwarden` at `v0.7.0-dev.6`), so buildwarden's new
head does not change it.

### Case 8: cases 1, 2, 4 and 6 with buildwarden's warden and driver at the pin — the same

```
cd C/proj; P/dist/warden driver list           # exit 0
container    *  .../buildwarden/pin-848a2027/dist/warden-driver-container  beside warden
  (and vz beside warden: the pin's make build also builds warden-driver-vz)
cd C/proj; P/dist/warden doctor                # exit 0: container runtime: finch / ok

cd C/proj; P/dist/warden build -o ../out-pin-default --timeout 20m . > ../pin-default.log 2>&1   # exit 0
P/dist/warden inspect C/out-pin-default        # exit 0: LEDGER ... ✅, ENVIRONMENT oci-image/v1
  payload verified, ✅ GET https://dl-cdn.alpinelinux.org/... (3940 bytes),
  SIGNATURES: ✅ All 14 signatures valid, COMPLETENESS: ✅ All channels closed
inputs: Containerfile build.sh; driver.json: path .../pin-848a2027/dist/warden-driver-container,
  sha256 36a18680d16aa6cafb8e94a00fcbd1ca7868c7dbe29c8733bc45f45df93e0d1c (= its shasum),
  found beside-warden, shadowed []
diff <(mask default.log) <(mask pin-default.log)   # exit 0 (identical)
  mask: the ^[warden]/^warden:/^artifact lines, build ID and output name masked

cd C/proj-dev; P/dist/warden build -o ../out-pin-dev ...      # exit 0; diff with case 4's log, masked: exit 0
cd C/proj-nopull; P/dist/warden build -o ../out-pin-nopull ... # exit 1; diff of the logs without
  finch's level= lines, build ID and output name masked: the only differences are the
  driver's path, the bug address (https://github.com/buildwarden/buildwarden/issues/new)
  and finch's "resolving ... elapsed" progress lines, which the pin's run printed and
  the moved driver's did not (timing)

case 6 with P/dist/warden:
  --runtime finch, WARDEN_CTR_CLI=finch, cli = "finch" (proj-cli): exit 0, build SUCCEEDED each
  --runtime podman, WARDEN_CTR_CLI=docker, cli = "podman": exit 1 each; each run's whole
    output diffed with D's same run: exit 0 (word for word); no output directory
  finch vm stop (exit 0, Stopped), start_finch_vm = false: exit 1, output diffed with D's: exit 0;
    no output directory; finch vm status: Stopped
  then a default build: exit 0,
    "[warden] finch's VM is stopped; starting it (finch vm start), as [driver.container] start_finch_vm is true (the default)",
    warden: build SUCCEEDED (output: ../out-pin-vmstart); finch vm status: Running
```

The bug address (decision 6): `D/dist/warden-driver-container describe`:
`"bug_url":"https://github.com/buildwarden/buildwarden-driver-container/issues/new"`;
`P/dist/warden-driver-container describe`:
`"bug_url":"https://github.com/buildwarden/buildwarden/issues/new"`.

### Cleanup

`check.sh` at the end: `finch ps -a` empty, networks `bridge`, `host`, `none`,
no warden, driver, conformance or extra finch process, no `warden-relay`
image, no `warden-container-*` directory. The cases built the same two holder
images as the session below (`warden-holder:eeb72d47af81e1e7`,
`warden-holder:f340a83f73b36c6d`); removed with `finch rmi` (exit 0), after
which `finch images` (repository, tag, ID) is the same as before (diff exit 0).
finch's VM was stopped twice by cases 6 and 8 and started again by their
builds; it is left `Running`, as found (its host agent has a new pid). The
eight `warden-test-driver-*` directories in `$TMPDIR` were there before. `C`
is removed; the three worktrees are left, clean.

---

# Earlier: session macbook.attended-20261217T230655Z, buildwarden at fc7e0ceb7 (pass)

Session `macbook.attended-20261217T230655Z` (attended), worker
`host:macos-finch/macbook.attended-20261217T230655Z`, 2026-12-17 16:06 to
16:20 PST. Mac, Apple silicon (arm64), macOS 27.2.1, `go1.26.5 darwin/arm64`,
finch v1.19.0 (containerd v2.2.1), its VM `Running` (restarted at 15:08 after
this morning's reset; `finch ps -a` answered in 0.1 s at the start). No podman
or docker installed. `which -a warden warden-driver-container`: not found.

Worktrees, detached at the pushed heads build and review passed at, clean:

- `.scratch/buildwarden/buildwarden-driver-container/extract-container` at
  `origin/feat/extract-container` = `309e415bf0345008fd166f077fe73158387f6d90`
  ("Adopt the container driver: make targets, CI, docs and AGENTS.md"); kit pin
  `go list -m github.com/buildwarden/buildwarden` = `v0.7.0-dev.6`.
- `.scratch/buildwarden/buildwarden/extract-container` at
  `origin/feat/extract-container` = `fc7e0ceb7e3d798b7dbf86060c85627d1f3f3d24`
  (docs only; no native case runs its code).
- `.scratch/buildwarden/buildwarden/pin-848a2027` at `v0.7.0-dev.6^{commit}` =
  `848a202778d07df6a91e8c66ef3aef8733dbe71b`, for case 8.

`D` is the driver worktree, `P` the pin worktree, `C` is
`.scratch/cases-extract-container` (all under the loop checkout). Projects in
`C`: `proj` (`Containerfile`: `FROM alpine:3.20`, `RUN wget -q -O
/tmp/latest.yaml https://dl-cdn.alpinelinux.org/alpine/v3.20/releases/aarch64/latest-releases.yaml
&& warden-io post /tmp/latest.yaml latest.yaml`); `proj-dev`, `proj-nopull`,
`proj-cli`, `proj-cli-podman`, `proj-nostart`: the same Containerfile plus a
`warden.toml` with the one `[driver.container]` key named in each case; `slow`
(`FROM alpine:3.20`, `RUN echo started-long-step && sleep 300`).

Result: **pass**. Every case, 1 to 8, ran at the pushed head and showed what
the design expects.

## Repository's validation

```
cd D; make test                      # exit 0 (load average 1.97)
ok   .../cmd/warden-driver-container  1.238s
?    .../cmd/warden-pause             [no test files]
ok   .../internal/container          54.937s

cd D; make build warden              # exit 0
go build -o dist/warden-driver-container ./cmd/warden-driver-container
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden

cd P; make build                     # exit 0
dist/: warden, warden-driver-container, warden-driver-vz (signed), warden-io-*, warden-relay-*
```

`TestDoctorReasksFinchOnlyWhenItTimedOut`, which failed once under load this
morning, passed in this run.

## Case 1: driver list and doctor — as expected

```
cd C/proj; D/dist/warden driver list           # exit 0
container    *  /Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/extract-container/dist/warden-driver-container  beside warden

cd C/proj; D/dist/warden doctor                # exit 0
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
container runtime: finch
ok
```

## Case 2: default build — as expected

```
cd C/proj; D/dist/warden build -o ../out-default --timeout 20m .     # exit 0, 9.8 s
[warden] Build ID: 7t5qv4xf
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
artifact stored: latest.yaml (3940 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: ../out-default)

ls C/out-default/inputs                        # Containerfile  build.sh
C/out-default/driver.json: name container, version dev,
  path .../buildwarden-driver-container/extract-container/dist/warden-driver-container,
  sha256 747f1667fafab59840ea2a1fc50fa7058274b1fb40df6b3d4bbb856363aad11c,
  found beside-warden, shadowed []
shasum -a 256 D/dist/warden-driver-container   # 747f1667...aad11c (the same)

D/dist/warden inspect C/out-default            # exit 0
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  oci-image/v1  payload verified
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/releases/aarch64/latest-releases.yaml (3940 bytes)
  SIGNATURES: ✅ All 14 signatures valid
  COMPLETENESS: ✅ All channels closed
```

Afterwards `finch ps -a` empty, `finch network ls` only `bridge`, `host`, `none`.

## Case 3: `warden shell` under `script(1)` — as expected

```
cd C/proj; (sleep 25; printf 'echo in-shell-$((6*7))\nexit 7\n') | script -q ../shell7.log D/dist/warden shell -o ../out-shell7 .
                                     # exit 7
[warden] Dropping into shell (exit to tear down)...
/work # echo in-shell-$((6*7))
in-shell-42
/work # exit 7
FATA[0020] exec failed with exit code 7
[warden] Tearing down environment...

cd C/proj; (sleep 25; printf 'exit 0\n') | script -q ../shell0.log D/dist/warden shell -o ../out-shell0 .
                                     # exit 0
[warden] Dropping into shell (exit to tear down)...
/work # exit 0
[warden] Tearing down environment...
```

(`FATA ... exec failed with exit code 7` is finch's own line for the shell's
exit status.) Afterwards no container. Each start also prints finch's own
`level=warning msg="failed to remove hosts file for container ..."`, as every
build here does, the pin's copy's too.

## Case 4: `relay_image` — as expected

```
cd C/proj-dev; D/dist/warden build -o ../out-dev --timeout 20m .     # exit 0
  (warden.toml: [driver.container] relay_image = "dev")
[warden] config: .../proj-dev/warden.toml (found in the working directory)
[warden] Building relay from source...
artifact stored: latest.yaml (3940 bytes)
warden: build SUCCEEDED (output: ../out-dev)

cd C/proj-nopull; D/dist/warden build -o ../out-nopull --timeout 20m .   # exit 1
  (warden.toml: relay_image = "ghcr.io/buildwarden/relay:v0.0.0-does-not-exist")
[warden] Using relay image: ghcr.io/buildwarden/relay:v0.0.0-does-not-exist
level=fatal msg="failed to resolve reference \"ghcr.io/buildwarden/relay:v0.0.0-does-not-exist\": ...: not found"
[warden] Tearing down environment...
[warden] driver container: error pulling image ghcr.io/buildwarden/relay:v0.0.0-does-not-exist: exit status 1
warden: build FAILED
[warden] ERROR: driver "container" (.../dist/warden-driver-container): error pulling image ghcr.io/buildwarden/relay:v0.0.0-does-not-exist: exit status 1
  This is a bug in the driver "container" (...) version dev; report it at https://github.com/buildwarden/buildwarden-driver-container/issues/new
```

No fallback: no "Building relay from source" after the failed pull, no
container left. (The pin's copy gives the same lines, with its own bug address;
case 8.)

## Case 5: interruptions mid-build — as expected

A script written for this session, `C/interrupt.sh <mode> <warden> <project>
<out> <log>`, starts `warden build -o <out> --timeout 20m .` in the background,
waits for `started-long-step` in its log plus 5 s, takes warden's child
`warden-driver-container` (`pgrep -P <warden> -f warden-driver-container`),
then sends `kill -INT <warden>`, `kill -TERM <warden>`, `kill -KILL
<driver>` or `kill -KILL <warden>`, waits for warden, and 15 s later checks
the driver process with `kill -0`. After each, `C/check.sh`: `finch ps -a`,
`finch network ls`, host processes matching warden/nerdctl/finch/limactl
other than finch's own VM processes (hostagent, ssh mux, credserver; a
waiter would show here), and `warden-relay` images.

```
C/interrupt.sh int D/dist/warden C/slow C/out-int C/int.log
warden pid 92951, driver pid 92960
sent int at 16:10:12
warden exit 130 after 2s
driver 92960 gone 15s after warden exit
  log: Interrupted, cleaning up... (press ctrl+c again to force)
       [warden] Tearing down environment...
       warden: build interrupted

C/interrupt.sh term D/dist/warden C/slow C/out-term C/term.log
warden exit 1 after 2s
driver 93251 gone 15s after warden exit
  log: [warden] Tearing down environment...
       warden: build terminated (SIGTERM)

C/interrupt.sh kill-driver D/dist/warden C/slow C/out-killdrv C/killdrv.log
warden exit 1 after 2s
driver 93540 gone 15s after warden exit
  log: Removing container: warden-build-gdn4ow8j
       Removing container: warden-relay-gdn4ow8j
       Removing container: warden-holder-gdn4ow8j
       Removing network: warden-gdn4ow8j
       Removing image: warden-relay:gdn4ow8j
       Removing /var/folders/.../T/warden-container-gdn4ow8j-1295524880
       [warden] warning: the driver's teardown failed: driver defect: the driver "container" (...) ended with neither stopped nor failed
       warden: build FAILED
       [warden] ERROR: build failed: lost the connection to the relay

C/interrupt.sh kill-warden D/dist/warden C/slow C/out-killw C/killw.log
                                     (build 48z07otp)
warden exit 137 after 0s
driver 93837 gone 15s after warden exit
```

After each of the four, `check.sh`: `finch ps -a` empty, networks only
`bridge`, `host`, `none`, no warden, driver or finch process beyond the VM's,
no `warden-relay` image. Then:

```
cd C/slow; D/dist/warden clean       # exit 0
Cleaning up after build 48z07otp (container)
Kept the cache (85424 MB, /Users/jeff/Library/Caches/warden); --cache removes it
Removed 1 resource(s).
```

(the record of the build whose warden was killed). After: the same empty
`check.sh`, no `warden-container-*` directory in `$TMPDIR`.

## Case 6: runtime selection — as expected

```
cd C/proj; D/dist/warden build --runtime finch -o ../out-rt-flag .          # exit 0
warden: build SUCCEEDED (output: ../out-rt-flag)
cd C/proj; WARDEN_CTR_CLI=finch D/dist/warden build -o ../out-rt-env .      # exit 0
warden: build SUCCEEDED (output: ../out-rt-env)
cd C/proj-cli; D/dist/warden build -o ../out-rt-cfg .                       # exit 0  (cli = "finch")
[warden] config: .../proj-cli/warden.toml (found in the working directory)
warden: build SUCCEEDED (output: ../out-rt-cfg)

cd C/proj; D/dist/warden build --runtime podman -o ../out-rt-podman-flag .  # exit 1
[warden] ERROR: --runtime names the container runtime podman, which is not installed (not found on PATH)
  To fix: install Podman, or pass --runtime another runtime, or leave it out
ls -d ../out-rt-podman-flag          # No such file or directory
cd C/proj; WARDEN_CTR_CLI=docker D/dist/warden build -o ../out-rt-docker-env .   # exit 1
[warden] ERROR: WARDEN_CTR_CLI names the container runtime docker, which is not installed (not found on PATH)
  To fix: install Docker, or set WARDEN_CTR_CLI to another runtime, or unset it
ls -d ../out-rt-docker-env           # No such file or directory
cd C/proj-cli-podman; D/dist/warden build -o ../out-rt-podman-cfg .         # exit 1  (cli = "podman")
[warden] ERROR: [driver.container] cli in .../proj-cli-podman/warden.toml names the container runtime podman, which is not installed (not found on PATH)
  To fix: install Podman, or set it to another runtime, or remove it
ls -d ../out-rt-podman-cfg           # No such file or directory

finch vm stop                        # exit 0; finch vm status: Stopped
cd C/proj-nostart; D/dist/warden build -o ../out-nostart .                  # exit 1  (start_finch_vm = false)
[warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
  To fix: start its VM: finch vm start; a build starts it itself when [driver.container] start_finch_vm is true, and it is false in .../proj-nostart/warden.toml
ls -d ../out-nostart                 # No such file or directory; finch vm status: Stopped
cd C/proj-nostart; D/dist/warden doctor                                     # exit 1, the same ERROR and fix

cd C/proj; D/dist/warden build -o ../out-vmstart --timeout 20m .            # exit 0
[warden] finch's VM is stopped; starting it (finch vm start), as [driver.container] start_finch_vm is true (the default)
level=info msg="Starting existing Finch virtual machine..."
level=info msg="Finch virtual machine started successfully"
[warden] Build ID: 8t8e6atm
artifact stored: latest.yaml (3940 bytes)
warden: build SUCCEEDED (output: ../out-vmstart)
finch vm status                      # Running
```

## Case 7: driver conformance with finch — as expected

```
cd D; make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=finch --base-image alpine:3.20 --skip shell"
                                     # exit 0, 16:13:10 to 16:15:17
dist/driver-conformance --driver dist/warden-driver-container --driver-arg=--runtime=finch --base-image alpine:3.20 --skip shell
run: qualification; guests linux
ok   static: describe (DRV-36) ... every static case ok, but the three skips the declarations give:
skip static: relay shapes (DRV-71): the driver declares no compatible entry
skip static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C7): the driver lists none of the relay's keys
skip static: ext with no request (DRV-34): ext is not listed
ok   lifecycle[linux]: probe / sequence / success / inputs / failure / stop / end of input
ok   lifecycle[linux]: orphaned (DRV-51)
ok   lifecycle[linux]: kill (DRV-24, DRV-61, DRV-C10)
ok   lifecycle[linux]: reap / diagnostics / two at once / clean
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
ok   lifecycle[linux]: exited (DRV-48)
ok   lifecycle[linux]: doctor (DRV-25)
guest linux: pass (skipped with --skip: shell)
```

Every verdict run is `ok`; the skips are the declarations' and `--skip shell`
(the same as container-any's). Afterwards no container, networks as before.

## Case 8: cases 1, 2, 4 and 6 with buildwarden's warden and driver at the pin — the same

```
cd C/proj; P/dist/warden driver list           # exit 0
container    *  .../buildwarden/pin-848a2027/dist/warden-driver-container  beside warden
  (and vz beside warden: the pin's make build also builds warden-driver-vz)
cd C/proj; P/dist/warden doctor                # exit 0: container runtime: finch / ok

cd C/proj; P/dist/warden build -o ../out-pin-default --timeout 20m .   # exit 0
P/dist/warden inspect C/out-pin-default        # exit 0: the same LEDGER ✅, ENVIRONMENT
  payload verified, ✅ GET ... (3940 bytes), All 14 signatures valid, All channels closed
inputs: Containerfile build.sh; driver.json: path .../pin-848a2027/dist/warden-driver-container,
  sha256 36a18680...df93e0d1c (= its shasum), found beside-warden, shadowed []
diff of the [warden]/warden:/artifact lines of default.log and pin-default.log,
  build ID and output name masked                # exit 0 (identical)

cd C/proj-dev; P/dist/warden build -o ../out-pin-dev ...       # exit 0; diff with case 4's log, masked: exit 0
cd C/proj-nopull; P/dist/warden build -o ../out-pin-nopull ... # exit 1; the same [warden] lines,
  "error pulling image ghcr.io/buildwarden/relay:v0.0.0-does-not-exist: exit status 1";
  the only differences are the path, the bug address
  (https://github.com/buildwarden/buildwarden/issues/new) and the number of finch's
  progress lines in the quoted driver output

case 6 with P/dist/warden: --runtime finch, WARDEN_CTR_CLI=finch, cli = "finch": exit 0,
  build SUCCEEDED each; --runtime podman, WARDEN_CTR_CLI=docker, cli = "podman": exit 1,
  the same ERROR and To fix lines word for word, no output directory;
  with the VM stopped, start_finch_vm = false: exit 1, the same ERROR and fix, no output
  directory; finch vm stop then a default build: exit 0,
  "[warden] finch's VM is stopped; starting it (finch vm start), as [driver.container] start_finch_vm is true (the default)",
  warden: build SUCCEEDED; finch vm status: Running
```

The bug address (decision 6): `D/dist/warden-driver-container describe`:
`"bug_url":"https://github.com/buildwarden/buildwarden-driver-container/issues/new"`;
`P/dist/warden-driver-container describe`:
`"bug_url":"https://github.com/buildwarden/buildwarden/issues/new"`.

## Cleanup

`check.sh` at the end: `finch ps -a` empty, networks `bridge`, `host`, `none`,
no warden, driver, conformance or extra finch process, no `warden-relay`
image. The cases built two holder images (`warden-holder:eeb72d47af81e1e7`,
`warden-holder:f340a83f73b36c6d`: the moved driver's and the pin copy's
`cmd/warden-pause` hash differently); removed with `finch rmi` (exit 0), after
which `finch images` is the same as before the session (diff exit 0). finch's
VM was stopped twice by case 6 and 8 and started again by their builds; it is
left `Running`, as found. The four `warden-test-driver-*` directories in
`$TMPDIR` were there before the session. `C` is removed; the three worktrees
are left, clean.

---

# Earlier: the unattended session of the same head (given back)

Its evidence, unchanged but for heading levels:

Session `macbook.20261217T124005Z` (unattended), worker
`host:macos-finch/macbook.20261217T124005Z`, 2026-12-17. Mac, Apple silicon
(arm64), finch with its VM `Running` (`finch vm status`). Worktree
`.scratch/buildwarden/buildwarden-driver-container/extract-container`, detached
at `origin/feat/extract-container` = `309e415` ("Adopt the container driver:
make targets, CI, docs and AGENTS.md"), the head build and review passed at.
Kit pin `github.com/buildwarden/buildwarden v0.7.0-dev.6`. Commands run from the
loop checkout's root; `W` stands for the worktree.

Result: **not complete; step given back**. Cases 3 and 5 could not run in
this session (see below).

### Repository's validation

```
make -C W test                       # exit 2 (first run, machine loaded by a concurrent qemu conformance run)
ok   .../cmd/warden-driver-container  3.348s
--- FAIL: TestDoctorReasksFinchOnlyWhenItTimedOut (2.81s)
    --- FAIL: TestDoctorReasksFinchOnlyWhenItTimedOut/Stopped (0.26s)
        finch_vm_test.go:606: finch ran "vm status\nvm status\n", want "vm status\n"
FAIL .../internal/container  56.482s

go -C W test -count=5 -run TestDoctorReasksFinchOnlyWhenItTimedOut ./internal/container/
                                     # exit 0
ok   .../internal/container  13.670s
```

The test sets the finch status timeout to 200 ms (`shortTimeouts(t,
200*time.Millisecond, 300*time.Millisecond)`) and expects the fake `finch`
script to answer `Stopped` within it; under load the script answered later,
doctor re-asked as designed for a timeout, and the test saw two calls. It
passes in isolation. A load-sensitive test, not a driver behaviour.

```
make -C W build warden               # exit 0
```

### Case 1: driver list and doctor — as expected

```
W/dist/warden driver list            # exit 0
container    *  .../extract-container/dist/warden-driver-container  beside warden

W/dist/warden doctor                 # exit 0
container runtime: finch
ok
```

### Case 2: default build — could not run (finch's VM stopped answering)

Context `.scratch/cases/extract-container/default/Containerfile`: `FROM
alpine:3.20`, `wget` of
`https://dl-cdn.alpinelinux.org/alpine/v3.20/releases/aarch64/latest-releases.yaml`.

```
W/dist/warden build -o .scratch/cases/extract-container/out/default --timeout 20m .scratch/cases/extract-container/default/Containerfile
                                     # exit 1, after about 20 minutes on the relay build
[warden] Build ID: jlka2hgu
[warden] Building relay from source...
[warden] Tearing down environment...
[warden] driver container: error building relay image: exit status 255
warden: build FAILED
[warden] ERROR: driver "container" (.../extract-container/dist/warden-driver-container): error building relay image: exit status 255
```

In the same window, finch itself failed with nothing of warden's involved:

```
finch ps -a                          # exit 255, after more than 120 s
mux_client_request_session: read from master failed: Broken pipe
kex_exchange_identification: read: Connection reset by peer

finch vm status                      # exit 0
Running

finch ps -a                          # exit 255, again, after the build ended
kex_exchange_identification: read: Connection reset by peer
```

finch's SSH control connection to its VM was reset while `vm status` still
said `Running`: every finch command fails with 255, which is the relay image
build's `exit status 255`. The machine's runtime, not the driver: the session
restarts nothing on the machine, so this and every later case could not run.

### Cases 3 to 8 — not run

- 3 (`warden shell` under `script(1)`) and 5 (SIGINT, SIGTERM, the driver and
  warden killed): the unattended allowlist (`native/settings.native.json`) has
  no `script`, `kill` or `ps`, and `native-run.sh` does not take them, so they
  cannot run in an unattended session at all.
- 4, 6, 7, 8: finch unreachable (case 2).
