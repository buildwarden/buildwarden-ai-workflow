# driver-auto-install: validate/linux-kvm at buildwarden 7a06e58970a0 (PR 223)

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-28 23:26 to 23:28Z, on
`buildwarden-linux-kvm-tester1`: Ubuntu 24.04, Linux 6.8.0-155, 2 vCPU, 8 GB, KVM, QEMU 8.2.2,
Firecracker v1.18.0 in /usr/local/bin, podman 4.9.3, go1.27.5. The head is
`7a06e58970a005b369f99d32838c94c05181d11b` (`Settle help and version before a download as the parse will; restore image verify's drift check`), in a detached, clean worktree. The whole round ran again: it replaces the pass at c4e6d25aab5b (`linux-kvm-c4e6d25aab5b.md`). `make build` exit 0 gave
`dist/warden` and `dist/old/warden-driver-container`. These are the first runs against the live
registry `https://buildwarden.github.io/buildwarden-registry` from outside CI.

"Alone": `dist/warden` copied to an empty `$A` (`.scratch/session-dai/A`), with
`PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin` (no `warden-driver-*` on it) and
`WARDEN_DRIVER_DIR=$D` (`.scratch/session-dai/D`); `WARDEN_REGISTRIES`, `WARDEN_DRIVER_INSTALL` and
`WARDEN_CONFIG` unset. `<build>` is `$A/warden build --script build.sh -o <new dir> .`, run in a
directory with no `warden.toml` but where case 3 says. The user's default folder
`~/.local/share/warden` did not exist before or after.

What ran as root: `sudo warden setup --driver firecracker` (case 9), `sudo warden doctor` (case 10 and
the end), and `systemctl restart warden-firecracker.service` (the end). Nothing installed on the host.
Logs: `.scratch/session-dai/logs` (on the machine). Nothing was published.

## Result: pass

Each download's messages, word for word (`[warden]` lines from stderr):

| Where | Messages |
|---|---|
| 9, `warden driver install firecracker` (`$D9`) | `registry: https://buildwarden.github.io/buildwarden-registry`<br>`downloading firecracker 1.0.0-dev.1 for linux/amd64 from https://github.com/buildwarden/buildwarden-driver-firecracker/releases/download/v1.0.0-dev.1/warden-driver-firecracker-linux-amd64`<br>`installed firecracker 1.0.0-dev.1: .../session-dai/D9/warden-driver-firecracker` |
| 1, `<build>` | `firecracker is not installed: downloading it ([drivers] install = "never" turns this off)`<br>`registry: https://buildwarden.github.io/buildwarden-registry`<br>`downloading firecracker 1.0.0-dev.1 for linux/amd64 from https://github.com/buildwarden/buildwarden-driver-firecracker/releases/download/v1.0.0-dev.1/warden-driver-firecracker-linux-amd64`<br>`installed firecracker 1.0.0-dev.1: .../session-dai/D/warden-driver-firecracker` |
| 3, the printed `warden driver install firecracker` | the same `registry:`, `downloading` and `installed` lines as 9, into `$D` |
| 5, the registry directory with a wrong digest | `firecracker is not installed: downloading it (...)`<br>`registry: .../session-dai/reg5`<br>`downloading firecracker 1.0.0-dev.1 for linux/amd64 from https://github.com/.../warden-driver-firecracker-linux-amd64`<br>`ERROR: firecracker 1.0.0-dev.1 for linux/amd64: https://github.com/buildwarden/buildwarden-driver-firecracker/releases/download/v1.0.0-dev.1/warden-driver-firecracker-linux-amd64: its SHA-256 is 4ff4f32bc465913402bf0122a559f2d58f57b38ffeb6a61d3080d9fd81747aab, and the registry lists 4ff4f32bc405913402bf0122a559f2d58f57b38ffeb6a61d3080d9fd81747aab`<br>`To fix: tell the registry's operator; nothing was installed` |
| 6, build a | `firecracker is not installed: downloading it (...)`, `registry: https://buildwarden.github.io/buildwarden-registry`, `downloading firecracker 1.0.0-dev.1 ...`, `installed firecracker 1.0.0-dev.1: .../D/warden-driver-firecracker` |
| 6, build b | `firecracker is not installed: downloading it (...)`<br>`firecracker 1.0.0-dev.1 is installed now, by another warden: using it` |
| 11, `--driver qemu` | `qemu is not installed: downloading it ([drivers] install = "never" turns this off)`<br>`registry: https://buildwarden.github.io/buildwarden-registry`<br>`downloading qemu 1.0.0-dev.1 for linux/amd64 from https://github.com/buildwarden/buildwarden-driver-qemu/releases/download/v1.0.0-dev.1/warden-driver-qemu-linux-amd64`<br>`installed qemu 1.0.0-dev.1: .../session-dai/D/warden-driver-qemu` |
| 11, `--guest container:linux` | `podman is not installed: downloading it ([drivers] install = "never" turns this off)`<br>`registry: https://buildwarden.github.io/buildwarden-registry`<br>`downloading podman 1.0.0-dev.1 for linux/amd64 from https://github.com/buildwarden/buildwarden-driver-container/releases/download/v1.0.0-dev.1/warden-driver-container-linux-amd64`<br>`installed podman 1.0.0-dev.1: .../session-dai/D/warden-driver-podman` |
| 10, `warden driver install firecracker`, `XDG_DATA_HOME` moved | `registry:` and `downloading` as in 9; `installed firecracker 1.0.0-dev.1: .../session-dai/xdg/warden/drivers/warden-driver-firecracker` |

| Case | Seen |
|---|---|
| 1 | `$A/warden driver which`, exit 0: `driver: firecracker for vm:linux/amd64 (driver: first that fits; guest: this machine's own)`, with `firecracker fits (would download 1.0.0-dev.1 from https://buildwarden.github.io/buildwarden-registry)`, vz and hyperv `runs on ..., not linux/amd64`, the rest `not considered`. `doctor`, exit 1: `doctor checks an installed driver, and firecracker is not installed: a build here would download firecracker 1.0.0-dev.1`, `To fix: warden driver install firecracker, then warden doctor`. `clean`, exit 0: `no installed driver fits vm:linux/amd64 (this machine's own), so there are no builds to clean up after; ...`. `$D` was empty after each. Then `$A/warden build -vh` and `$A/warden build --help=true` each exit 0 and print build's help (58 lines), and `$A/warden --version build` exits 0 with `warden version dev`; `$D` was empty after each. `<build>`: the messages above, `starting relay on slot 0`, SUCCEEDED in 9 s. The file's SHA-256 is `4ff4f32bc465913402bf0122a559f2d58f57b38ffeb6a61d3080d9fd81747aab`, the live entry's `sha256:` exactly. driver.json has `"found":"installed"` and `installed_from` `{registry: https://buildwarden.github.io/buildwarden-registry, location: .../warden-driver-firecracker-linux-amd64, digest: sha256:4ff4f32b...}` |
| 2 | `<build>` with `WARDEN_REGISTRIES=https://registry.invalid` (firecracker installed): SUCCEEDED; 0 `registry:` lines; driver.json has no `installed_from` |
| 3 | `$D` emptied, `[drivers]` `install = "never"` in `./warden.toml`: exit 1 in 0 s, `no installed driver fits vm:linux/amd64 (this machine's own), and [drivers] install is "never" in .../ctx/warden.toml:`, then each of the seven `not installed`, and `To fix: warden driver install firecracker, which runs vm:linux/amd64`; `$D` empty. That line, run: exit 0 (above). `<build>` then SUCCEEDED |
| 4 | `$D` emptied, no `warden.toml`, `WARDEN_REGISTRIES=https://registry.invalid`: exit 1 in 0 s, `no installed driver fits vm:linux/amd64 (this machine's own): https://registry.invalid/drivers/vz.json: no such host`, `To fix: connect this machine to the network, set WARDEN_REGISTRIES to a registry it can reach, which can be a directory, or install the driver ahead of time with warden driver install`; `$D` empty |
| 5 | `$D` emptied, `WARDEN_REGISTRIES` a directory holding the live `drivers/firecracker.json` with its digest's 11th digit `6` changed to `0`: exit 1 in 1 s with both digests (above); `$D` then holds only `.lock`: no driver, no scratch directory |
| 6 | `$D` emptied, two `<build>`s at once: one `downloading firecracker` line between them (a's); b used it, `installed now, by another warden`; both SUCCEEDED, on slots 0 and 1 |
| 9 | The driver picked is Firecracker (`driver which`, case 1). `warden driver install firecracker` (above), then `sudo env WARDEN_DRIVER_DIR=$D9 $A/warden setup --driver firecracker`: exit 0, `firecracker: 16 slot(s) for jeff (uid 1000), uplink eth0`, `slots numbered 16 and up removed: 0`; 64 wfc links |
| 10 | `XDG_DATA_HOME` an empty `.scratch/session-dai/xdg`, given to sudo too, with `HOME=/home/jeff`. `sudo warden doctor --driver firecracker`: exit 1, `driver "firecracker" is not installed for jeff, and warden downloads no driver under sudo (searched PATH, then .../xdg/warden/drivers, where warden installs drivers, then .../session-dai/A, where warden is installed)`, `To fix: warden driver install firecracker, without sudo, then this command again`; nothing created under xdg, 0 files owned by root. After `warden driver install firecracker` as jeff (above): `sudo warden doctor --driver firecracker` exit 0, ending `ok`. `sudo warden driver list` with the same environment shows `firecracker 1.0.0-dev.1 .../xdg/warden/drivers/warden-driver-firecracker installed`. 0 files owned by root under xdg |
| 11 | `<build> --driver qemu`: downloads the separate qemu driver (above), SUCCEEDED; driver.json has `installed_from`. `$A/warden build --guest container:linux --script build.sh --image alpine:3.20`: `driver: podman for container:linux/amd64 (driver: first that fits; guest: --guest)`, downloads podman's (above), pulls `docker.io/library/alpine:3.20` (its holder and netns images were already there from the round at c4e6d25), SUCCEEDED |
| 12 | `dist/warden build --driver container --script build.sh` from `make build`'s `dist/`, with an empty `WARDEN_DRIVER_DIR`: exit 1 in 0 s, `--driver is "container", which warden no longer runs: it is now three drivers, finch, podman and docker, each named for its container runtime`, `To fix: name the runtime you have, as --driver docker; or name no driver and ask for a Linux container with --guest container:linux`. The drivers' folder still had 0 entries, and `~/.local/share/warden` does not exist |

11's qemu build ran in a directory whose script is `echo` alone: the direct-boot guest of the qemu driver has no `uname`, which the Firecracker builds' script also runs.

Not run: cases 7 and 8 (`macos-vz`'s) and 13 and 14 (`windows-hyperv`'s).

## End state

- `sudo systemctl restart warden-firecracker.service` exit 0: 64 wfc links. `sudo warden doctor
  --driver firecracker` (driver-firecracker's `dist/`) ends `ok`.
- 0 firecracker, 0 QEMU, no slot pid files, no podman containers left.
- The round's driver folders (`D`, `D9`, `D12`, `xdg`) are scratch under `.scratch/session-dai`;
  nothing was written to `~/.local/share/warden`. The worktree is clean.
