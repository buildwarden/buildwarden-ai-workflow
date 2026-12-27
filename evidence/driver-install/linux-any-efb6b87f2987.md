# driver-install: validate/linux-any at buildwarden efb6b87f2987

Session `linux-amd64-tester1.attended-20261226T223641Z` (worker `host:linux-any/...`), 2026-12-27
21:30 to 21:40Z, on `buildwarden-linux-kvm-tester1`: Ubuntu 24.04, Linux 6.8.0-155, x86-64, QEMU
8.2.2, Go 1.27.5. Worktree detached and clean at the pushed head
`efb6b87f29870a1939a1b7e1feb954f2a1ce962b` (PR 220), which has taken in explicit-build-input;
`make build` exit 0, `dist/warden` (version `dev`). The fakes and `stubrelay` were rebuilt at this head. Logs, one file per command: `.scratch/session-dins/logs` (on the machine). The previous round, at
debce705, is `linux-any-debce705ecda.md`; this one ran the whole list again.

Every build names its input. The fake runs `--dockerfile ctx/Dockerfile` (`FROM alpine:3.21` and
the stub's `RUN # stub:` directives), and each prints `input: ctx/Dockerfile (--dockerfile)`.
qemu runs `--script build.sh` and prints `input: script build.sh (--script)`. A first try with
`FROM scratch` was refused (`names no image to run its steps in`), as explicit-build-input says.

What ran as root: the four `sudo -n ... warden driver list|install|which` below. Afterwards I
removed (with sudo) the root-owned fake they installed into the scratch folder and
`/root/.cache/warden/registries`, which the root runs had created.

## Result: pass

### `make conformance TARGETS=warden-client`: exit 0

```
driver-registry v0.1.0, conformance v0.3.0, against tools/conformance/targets/warden-client.toml: 25 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: warden-client
```

### The design's "Native": a directory registry of two versions of the stand-in

Setup:
- The stand-in: `./conformance/driver/fake`, built twice with `-ldflags "-X main.version=1.0.0"` and
  `1.1.0`.
- The registry: `WARDEN_REGISTRIES=<scratch>/reg`, a directory. Its `drivers/fake.json` has an entry
  per file, made from the file's `describe` plus a relative `location` with `#sha256:`.
- The install folder: `WARDEN_DRIVER_DIR=<scratch>/drivers`.
- `PATH=/usr/sbin:/usr/bin:/sbin:/bin`, with no `warden-driver-*` on it.
- The fake runs `stubrelay` from beside itself, so I copied a built `conformance/driver/stubrelay`
  into the install folder for its builds. That was harness setup, and I removed it after.

| Command | Exit | Seen |
|---|---|---|
| `driver install fake@1.0.0` | 0 | `registry: <reg>`, `copying fake 1.0.0 for linux/amd64 from <reg>/files/...`, `installed fake 1.0.0: <dir>/warden-driver-fake` |
| `driver list` | 0 | `fake 1.0.0 <dir>/warden-driver-fake installed`; `warden driver install puts drivers in <dir>` |
| `build --driver fake --dockerfile ctx/Dockerfile` | 0 | `driver.json`: version 1.0.0, path the installed file, `"found": "installed"` |
| `driver refresh` | 0 | `read fake: <reg>` |
| `driver outdated` | 0 | `fake 1.0.0 1.1.0 <reg>`, `as read on 2026-12-27 21:32` |
| `driver upgrade` | 0 | `installed fake 1.1.0` |
| `driver list`, `outdated` | 0, 0 | fake 1.1.0 installed; `every installed driver is the newest its registry has` |
| `driver uninstall fake` | 0 | `removed fake: <dir>/warden-driver-fake`, `no driver fake is left`; list no longer has fake |

During a build: `install fake@1.0.0`, then a build whose stub directives run `sleep 40s`. While it
ran:

| Command | Exit | Seen |
|---|---|---|
| `driver upgrade fake` | 1 | `ERROR: build z4h5cm8h is running with fake 1.0.0`, `To fix: wait for the build, or stop it` |
| `driver uninstall fake` | 1 | `ERROR: build z4h5cm8h is running with fake`, same fix |
| the folder | | still `warden-driver-fake`, its describe 1.0.0 |
| the build | 0 | `build SUCCEEDED` |

After the build, `upgrade fake` installed 1.1.0 and `uninstall fake` removed it, exit 0 both.

### linux-any: qemu at `1.0.0-dev.1`

The qemu driver came from buildwarden-driver-qemu `origin/program/componentization` at 7ce53e8,
where PR 7 has merged (its tree is 0aea974's). `make build VERSION=1.0.0-dev.1` made a file with
describe `1.0.0-dev.1 linux/amd64`, sha256 `968bda1dd6ab2785…`. It went into the same registry as
`drivers/qemu.json`.

| Command | Exit | Seen |
|---|---|---|
| `driver install qemu` | 0 | `installed qemu 1.0.0-dev.1: <dir>/warden-driver-qemu`; `builds now use it in place of the old copy of qemu compiled into warden`. This warden, built from source, counts the pre-release |
| `driver which` | 0 | `qemu fits (<dir>/warden-driver-qemu)` |
| `driver list` | 0 | `qemu 1.0.0-dev.1 <dir>/warden-driver-qemu installed`, `shadows the old copy compiled into warden` |
| `build --driver qemu --script build.sh` | 0 | `build SUCCEEDED` in 15 s; `inspect` passes; `driver.json` version `1.0.0-dev.1`, the installed path, sha256 `968bda1dd6ab2785302ee53162a12ba80d20a1f99312a3fbc8f7125a36f63469`, the file's |
| `driver uninstall qemu` | 0 | `builds now use the old copy of qemu compiled into warden` |
| `driver which` | 1 | no longer gives that file: `qemu the copy linked into warden runs on darwin/arm64, ..., not linux/amd64`; no driver fits (firecracker is not on this user's PATH) |

### linux-any: sudo

| Command | Exit | Seen |
|---|---|---|
| qemu installed in the user's default folder (`WARDEN_DRIVER_DIR` unset): `sudo -n warden driver list` | 0 | `qemu 1.0.0-dev.1 /home/jeff/.local/share/warden/drivers/warden-driver-qemu installed`; `warden driver install puts drivers in /home/jeff/.local/share/warden/drivers` |
| `sudo -n env WARDEN_REGISTRIES=<reg> warden driver install fake` | 1 | `ERROR: drivers are installed for one user, and this is sudo`, `To fix: run it without sudo: sudo warden finds your drivers; for a folder of the whole machine give sudo WARDEN_DRIVER_DIR=<directory>`; the folder unchanged (qemu only); neither the user's default folder nor root's was created |
| `sudo -n --preserve-env=WARDEN_DRIVER_DIR,WARDEN_REGISTRIES warden driver list` | 0 | the scratch folder's qemu, installed |
| `sudo -n --preserve-env=WARDEN_DRIVER_DIR,WARDEN_REGISTRIES warden driver install fake` | 0 | installs `fake 1.1.0` into the named folder (root-owned): the documented way to share one folder |
| `sudo -n warden driver which` | 0 | `firecracker fits (linked into warden)`: root's PATH has firecracker. Shown for completeness; the design asks nothing of it |

The user's default folder was absent before the round. I removed it after (`~/.local/share/warden`,
then holding only `.lock`), and also `~/.cache/warden/registries`, the copies of the scratch
registry.

Not run: nothing of `linux-any`'s.
