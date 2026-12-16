# extract-container: container-any at 309e415bf034

Machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300, Git Bash), session
`windows-desktop.attended-20261216T233317Z`, 2026-12-16.

- buildwarden/buildwarden-driver-container `feat/extract-container` at
  309e415bf0345008fd166f077fe73158387f6d90, worktree
  `.scratch/buildwarden/buildwarden-driver-container/extract-container`, detached at
  `origin/feat/extract-container`, clean.
- buildwarden/buildwarden `feat/extract-container` at
  fc7e0ceb7e3d798b7dbf86060c85627d1f3f3d24, worktree
  `.scratch/buildwarden/buildwarden/extract-container`, detached, clean (docs only; no
  native case runs its code).
- The pin: the driver's `go.mod` requires `github.com/buildwarden/buildwarden
  v0.7.0-dev.6`; `git rev-parse v0.7.0-dev.6^{commit}` = 848a202778d07df6a91e8c66ef3aef8733dbe71b.
  Worktree `.scratch/buildwarden/buildwarden/pin-848a2027`, detached there, clean.
- Toolchain: `go version go1.26.3 windows/amd64`; GNU Make 4.4.1; Podman client 5.8.3,
  server 5.8.9 (machine `podman-machine-default`, WSL). No docker, no finch.
- `where warden-driver-container warden`: "Could not find files for the given
  pattern(s)" (none on `PATH`).
- The podman machine was stopped at the start (`podman version`: "Cannot connect to
  Podman"); `podman machine start`, exit 0, "Machine "podman-machine-default" started
  successfully". It is left running. Before any case: `podman ps -a` empty, `podman
  network ls` only `podman`.

Below, `$D` is the driver worktree, `$P` the pin worktree, relative to the cwd of each
command (project directories under `.scratch/` of the loop checkout).

## Builds

- `$D`: `make build`, exit 0 (`go build -o dist/warden-driver-container.exe
  ./cmd/warden-driver-container`; "go: downloading github.com/buildwarden/buildwarden
  v0.7.0-dev.6").
- `$D`: `make warden`, exit 0 (`CGO_ENABLED=0 go build -o dist/warden.exe
  github.com/buildwarden/buildwarden/cmd/warden`).
- `$P`: `make build`, exit 0: `dist/warden` (no `.exe`: the pin's Makefile names it so),
  `dist/warden-driver-container.exe`, the relay and warden-io for linux amd64/arm64.

Project `ec-proj` (`Dockerfile`):

```
FROM alpine:3.20
RUN apk add --no-cache curl && curl -fsS https://example.com/ -o /tmp/example.html && warden-io post /tmp/example.html example.html
```

## Case 1: driver list and doctor (moved driver) - passes

In `ec-proj`: `$D/dist/warden.exe driver list`, exit 0:

```
container    *  C:\...\buildwarden-driver-container\extract-container\dist\warden-driver-container.exe  beside warden
```

`$D/dist/warden.exe doctor`, exit 0:

```
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
container runtime: podman
ok
```

## Case 2: default build (moved driver) - passes

`$D/dist/warden.exe build -o out-moved .`, exit 0 (16 s):

```
[warden] Build ID: 5qvhz8as
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
...
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: out-moved)
```

`out-moved/inputs/`: `Containerfile`, `build.sh`. `out-moved/driver.json`: `"name":
"container"`, `"version": "dev"`, `"path": "...\\buildwarden-driver-container\\extract-container\\dist\\warden-driver-container.exe"`,
`"sha256": "50be8d25...dc09a2e"` (= `sha256sum $D/dist/warden-driver-container.exe`),
`"found": "beside-warden"`, `"shadowed": []`.

`$D/dist/warden.exe inspect out-moved`, exit 0: `LEDGER ... ✅`, `ENVIRONMENT
oci-image/v1 payload verified`, `✅ GET https://example.com/ (577 bytes)`, `SIGNATURES: ✅
All 62 signatures valid`, `COMPLETENESS: ✅ All channels closed`. Afterwards `podman ps
-a` empty, `podman network ls` only `podman`.

## Case 5: interruptions mid-build (moved driver) - passes

Project `ec-slow` (`Dockerfile`: `FROM alpine:3.20`, `RUN echo started-long-step && sleep
300`). Windows has no SIGINT/SIGTERM to send, so the interruptions are a console Ctrl-C,
and TerminateProcess on the driver and on warden. They are delivered by a small helper
written for this session (`scratchpad/interrupt/main.go`, outside every repository): it
takes a private console (FreeConsole, AllocConsole), re-enables Ctrl-C there
(`SetConsoleCtrlHandler(NULL, FALSE)`), starts warden on it with output to a log, waits
for `started-long-step` plus 5 s, then acts: `ctrlc` = `GenerateConsoleCtrlEvent(CTRL_C_EVENT,
0)` (every process on that console, as a keyboard Ctrl-C), `kill-driver` = TerminateProcess
on warden's child `warden-driver-container.exe`, `kill-warden` = TerminateProcess on warden.
It then waits for warden, and 15 s later checks whether the driver process still exists.
After each: `podman ps -a`, `podman network ls`, and the `podman*`/`warden*` processes
(`Get-CimInstance Win32_Process`). (PID 6304 `warden.exe`, parent 1900, no command line, is
not this session's and was present before and throughout; untouched.)

A first Ctrl-C attempt (build qsdeg0bz) is a harness failure, not a result: the helper did
not yet re-enable Ctrl-C, which a process started in a new process group (as the agent's
shell starts it) has disabled and passes to its children, so warden never received it and
the build ran to `warden: build SUCCEEDED` after the sleep (exit 0); nothing was left
(`podman ps -a` empty, networks only `podman`). Its output directory was removed and the
case re-run with the fixed helper:

- **Ctrl-C** (in `ec-slow`): `interrupt3.exe -mode ctrlc -log ctrlc.log -pattern
  started-long-step -delay 5s -- <$D\dist\warden.exe> build -o out-ctrlc .`, helper exit 0:

  ```
  GenerateConsoleCtrlEvent(CTRL_C_EVENT): 1 The operation completed successfully.
  warden exit code 130 after 2.913s (exit status 130)
  driver 27812 gone 15s after warden exit
  ```
  warden's output: `Interrupted, cleaning up... (press ctrl+c again to force)`, `[warden]
  Tearing down environment...`, `warden: build interrupted`. After: no container, networks
  only `podman`, no `podman.exe` (no `podman container wait` waiter), no warden or driver.
- **Driver killed** (build zommxo63): `interrupt3.exe -mode kill-driver -log killdrv.log
  ... -- <warden.exe> build -o out-killdrv .`, helper exit 0: `TerminateProcess driver
  41100 <nil>`, `warden exit code 1 after 3.012s`. warden's output:

  ```
  Removing container: warden-build-zommxo63
  Removing container: warden-relay-zommxo63
  Removing container: warden-holder-zommxo63
  Removing network: warden-zommxo63
  Removing image: localhost/warden-relay:zommxo63
  Removing C:\Users\jeff\AppData\Local\Temp\warden-container-zommxo63-3314965774
  [warden] warning: the driver's teardown failed: driver defect: the driver "container" (...\extract-container\dist\warden-driver-container.exe) ended with neither stopped nor failed
  warden: build FAILED
  [warden] ERROR: build failed: lost the connection to the relay
  ```
  After: no container, networks only `podman`, no podman/driver process left.
- **warden killed** (build ft4eplmi): `interrupt3.exe -mode kill-warden -log killw.log ...
  -- <warden.exe> build -o out-killw .`, helper exit 0: `TerminateProcess warden 11388
  <nil>`, `driver 21628 gone 15s after warden exit`. After: no container, networks only
  `podman`, no podman/driver process left.
- Then `$D/dist/warden.exe clean`, exit 0:

  ```
  Cleaning up after build ft4eplmi (container)
  Kept the cache (17196 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
  Removed 1 resource(s).
  ```
  (the record of the build whose warden was killed). After: no container, networks only
  `podman`, no `warden-relay` image. A holder image `localhost/warden-holder:76a586c7b488812c`
  was built by these cases from the worktree's `cmd/warden-pause` (content-hash tag, a
  cache as today; `warden clean` keeps it).

## Case 7: driver conformance with podman (moved driver) - passes

In `$D`: `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=podman
--base-image alpine:3.20 --skip shell"`, exit 0 (`dist/driver-conformance.exe --driver
dist/warden-driver-container.exe --driver-arg=--runtime=podman --base-image alpine:3.20
--skip shell`, the suite built at the pin):

```
run: qualification; guests linux
ok   static: describe (DRV-36)
... every static case ok, but three skips the driver's declarations give:
skip static: relay shapes (DRV-71): the driver declares no compatible entry
skip static: relay keys refused (...): the driver lists none of the relay's keys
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

`orphaned` and `exited` are among the verdicts, both `ok`. After: no container, networks
only `podman`.

## Case 8: cases 1 and 2 with buildwarden's warden and driver at the pin - passes

In `ec-proj`, `$P/dist/warden driver list`, exit 0: `container * C:\...\buildwarden\pin-848a2027\dist\warden-driver-container.exe
beside warden`. `$P/dist/warden doctor`, exit 0: the same three lines as case 1
(`container runtime: podman`, `ok`).

`$P/dist/warden build -o out-pin .`, exit 0: build munjge86. Its `[warden]`/`warden:` lines
diffed against case 2's differ only in the build ID and the output directory name (same
"Building relay from source...", pull, network, relay, container, execute, teardown,
`artifact stored: example.html (577 bytes)`, `warden: build SUCCEEDED`). `out-pin/inputs/`:
`Containerfile`, `build.sh`; `driver.json`: `"path": "...\\pin-848a2027\\dist\\warden-driver-container.exe"`,
`"sha256": "ccbeec68...584c1e42"` (= its `sha256sum`), `"found": "beside-warden"`.
`$P/dist/warden inspect out-pin`, exit 0: `LEDGER ... ✅`, `ENVIRONMENT oci-image/v1 payload
verified`, `✅ GET https://example.com/ (577 bytes)`, `SIGNATURES: ✅ All 62 signatures
valid`, `COMPLETENESS: ✅ All channels closed`.

The bug address (decision 6), `describe | grep bug_url`: moved driver
`"bug_url":"https://github.com/buildwarden/buildwarden-driver-container/issues/new"`; pin
copy `"bug_url":"https://github.com/buildwarden/buildwarden/issues/new"`.

## Cleanup

Removed the project and output directories (`.scratch/ec-proj`, `.scratch/ec-slow`) and the
two holder images the cases built (`podman rmi localhost/warden-holder:478f362383d3335f
localhost/warden-holder:76a586c7b488812c`, exit 0; the moved driver's and the pin copy's
holders hash differently). After: `podman ps -a` empty, `podman network ls` only `podman`,
images as before the session, no `warden-container-*` directory in `%TEMP%`, no process of
this session left. The three worktrees are clean (`git status --porcelain` empty). Left on
the machine: the podman machine, running (it was stopped at the start); the three
worktrees with their `dist/`.

Result: pass. Cases 1, 2, 5 (Ctrl-C, driver killed, warden killed; `warden clean`), 7 and
8 (cases 1 and 2 at the pin) ran at the pushed heads and showed what the design expects.
