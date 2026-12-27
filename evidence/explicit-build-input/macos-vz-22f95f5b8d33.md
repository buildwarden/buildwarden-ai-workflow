# explicit-build-input: validate/macos-vz at buildwarden 22f95f5b8d33

Session `macbook.attended-20261227T203409Z`, 2026-12-27 20:39Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end: buildwarden `22f95f5b8d33fe2429e4bcf396938223f26db017` (PR 219),
buildwarden-driver-container `5dc5cebc8de1c2d094326bfceeabb015c90a1b60` (PR 11), buildwarden-driver-qemu
`230d77fbd265f14b5116c4dd3843ee05c6054583` (PR 8). Both drivers pin that buildwarden head. No sudo, no install.

## Result: pass

The design's three cases, with buildwarden's `warden` and its old vz copy beside it, started from
Terminal, on the prepared macOS 27.2.1 image; each on its first run, none left out:

1. A `warden.toml` with `[build]` and `[build.guest.windows]` scripts builds `build.sh` and prints
   `input: script build.sh ([build])`; 11 signatures valid.
2. `--dockerfile` is refused, exit 1, with no VM and no output directory.
3. The no-input check, in a directory with a `Dockerfile` and a `build.sh`: exit 1, no VM, no output
   directory.

```
Sun Dec 27 20:39:14 UTC 2026
== list: exit 0 in 0s; VMs seen 0
vz             ~/buildwarden-loop/.scratch/buildwarden/buildwarden/explicit-build-input/dist/warden-driver-vz         beside warden
== doctor: exit 0 in 0s; VMs seen 0
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok
== build: exit 0 in 10s; VMs seen 1
[warden] config: ~/buildwarden-loop/.scratch/c-macos-vz/ebi/proj/warden.toml (found in the working directory)
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] input: script build.sh ([build])
27.2.1
     577 /tmp/h
vz project build ok
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/ebi/out/build)
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden/explicit-build-input/dist/warden-driver-vz",
  "sha256": "b02244cee03b3b0f52ae51617983c46b9604f14c8369d74027ccfd22cac46577",
  "found": "beside-warden",
  "shadowed": []
}
== inspect: exit 0 in 0s; VMs seen 0
  SIGNATURES: ✅ All 11 signatures valid
== df: exit 1 in 0s; VMs seen 0
[warden] config: ~/buildwarden-loop/.scratch/c-macos-vz/ebi/proj/warden.toml (found in the working directory)
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/ebi/noinput/Dockerfile (--dockerfile) is a Containerfile, which builds only in a container, and this build runs in vm:darwin/arm64 (the driver's first)
  To fix: use --guest container:linux and drop --driver, or name a script with --script or in [build.driver.vz] of warden.toml
== none: exit 1 in 0s; VMs seen 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] ERROR: nothing names what to build in vm:darwin/arm64
  To fix: name a script with --script, WARDEN_SCRIPT, or script in [build], [build.guest.darwin] or [build.driver.vz] of warden.toml; to build a Dockerfile, use --guest container:linux --dockerfile Dockerfile and drop --driver
no output directory for df
no output directory for none
VMs left 0; work dirs left: 
Sun Dec 27 20:39:28 UTC 2026
```
