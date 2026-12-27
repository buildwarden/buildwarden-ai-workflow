# driver-selection, validate/windows-hyperv, at af57807daf3b: pass

Session `windows-desktop.attended-20261226T234109Z`, 2026-12-26 23:42Z to 2026-12-27, machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300).
No elevated step.

## Set-up

- Worktree detached at af57807daf3b818740e148fbdedfdce057462a66, clean. `make build` and `make test` exit 0.
  `make build` writes `dist/warden` with no `.exe`, so it was copied to `warden.exe` beside itself.
- Nothing configured: no `WARDEN_*` variable, no `%APPDATA%\warden\config.toml`, no `warden.toml` in the working
  directory. Every command printed `config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply`.
- hyperv is the copy linked into `warden`. It used this host's durable network `warden-dev`, its default name.
- That copy's prepared Windows base (2026-11-21) was past its evaluation grace, and `doctor` said so
  (`Not ready`, exit 1). `warden image prepare`, with no driver named, picked hyperv and made
  `windows-server-2025-20261226T235942Z.vhdx` in 199 s, exit 0, deleting the superseded layer of 2026-11-19. `doctor`
  then exits 0.

## Cases

1. `warden build --guest windows <directory with build.ps1>`: exit 0, 97 s. `driver: hyperv for vm:windows/amd64
   (driver: first that fits; guest: --guest)`. `inspect` exits 0. Pass.
2. The same with no `--guest`: exit 0, 37 s. `driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this
   machine's own)`. `inspect` exits 0. Pass.
3. `warden driver which --guest linux`: exit 0. It passes hyperv over with `runs vm:windows/amd64, not
   vm:linux/amd64`, and gives qemu (installed here). Pass.

Also seen: `warden build --guest-os windows .` exits 1 with `--guest-os is now --guest`, `To fix: write --guest
windows`.

A first try of cases 1 and 2 exited 1 after 7 s, before any VM: `warden-io-windows-amd64.exe not found next to
warden, and no source tree to build it from`. The session had copied `warden` out of its source tree; the
selection line was the same. The passes above ran from the worktree's `dist`.

NAT, switches, VMs and vEthernet addresses are the same after as before. What stays: the new prepared base.
Every case ran.

## warden driver which --json, nothing configured

```json
{"guest":"vm:windows/amd64","guest_source":"this machine's own","driver":"hyperv","driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed"},{"name":"hyperv","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden.exe","found":"linked","state":"selected","reason":""},{"name":"firecracker","path":"","found":"","state":"not-considered","reason":""},{"name":"qemu","path":"","found":"","state":"not-considered","reason":""},{"name":"container","path":"","found":"","state":"not-considered","reason":""}]}

```

With `--guest linux`:

```json
{"guest":"vm:linux/amd64","guest_source":"--guest","driver":"qemu","driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed"},{"name":"hyperv","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r26\\selbin\\warden.exe","found":"linked","state":"passed-over","reason":"runs vm:windows/amd64, not vm:linux/amd64"},{"name":"firecracker","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r26\\selbin\\warden.exe","found":"linked","state":"passed-over","reason":"runs on linux/amd64, not windows/amd64"},{"name":"qemu","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r26\\selbin\\warden.exe","found":"linked","state":"selected","reason":""},{"name":"container","path":"","found":"","state":"not-considered","reason":""}]}

```

And its table:

```
driver: qemu for vm:linux/amd64 (driver: first that fits; guest: --guest)
  vz           not installed
  hyperv       runs vm:windows/amd64, not vm:linux/amd64
  firecracker  runs on linux/amd64, not windows/amd64
  qemu         fits (linked into warden)
  container    not considered
```

## driver.json, build guest-windows

```json
{
  "name": "hyperv",
  "version": "dev",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden.exe",
  "sha256": "d45b08d352fb630ff05c52af37ed530feb05f5434a29ed6aed129c3955e9227d",
  "found": "linked",
  "shadowed": []
}

```

## driver.json, build no-guest

```json
{
  "name": "hyperv",
  "version": "dev",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden.exe",
  "sha256": "d45b08d352fb630ff05c52af37ed530feb05f5434a29ed6aed129c3955e9227d",
  "found": "linked",
  "shadowed": []
}

```
