# driver-selection, validate/windows-hyperv, at aac35786c28a: pass

Session `windows-desktop.attended-20261227T075202Z`, 2026-12-27 07:52Z on, machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300). No elevated
step. The whole round, as the item's note has it; nothing carried from af57807.

## Set-up

- Worktree detached at aac35786c28a403e32e8453fa9cb210574e9b1c2, clean. `make build` exits 0, and so do
  `make test`'s two commands, `go test ./...` in the root and in `tools/tier1`, run side by side. `dist/warden`
  was copied to `warden.exe` beside itself.
- Nothing configured: no `WARDEN_*` variable, no `%APPDATA%\warden\config.toml`, no `warden.toml`. Every command
  printed `config: none ... defaults apply`. No `warden-driver-qemu` and no `warden-driver-hyperv` is installed;
  `qemu-img` is on `PATH`.
- hyperv is the copy linked into `warden`, on this host's durable network `warden-dev`, its default name. `doctor`
  exits 0; the prepared base is of 2026-12-26.

## Cases

1. `warden build --guest windows <directory with build.ps1>`: exit 0, 97 s. `driver: hyperv for vm:windows/amd64
   (driver: first that fits; guest: --guest)`. `inspect` exits 0, signatures valid, all channels closed. Pass.
2. The same with no `--guest`: exit 0, 38 s. `driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this
   machine's own)`. `inspect` the same. Pass.
3. `warden driver which --guest linux`: exit 1, also with `--json`, where `driver` is null. hyperv is passed over for
   its guests and qemu for its hosts, and the fix ends with `a container build is --guest container:linux`. Output
   below. Pass.

Every case ran. NAT, switches, VMs, vEthernet addresses and prepared bases are the same after as before.

## driver which --guest linux

```
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: none for vm:linux/amd64 (driver: first that fits; guest: --guest)
  vz           not installed
  hyperv       runs vm:windows/amd64, not vm:linux/amd64
  firecracker  the copy linked into warden runs on linux/amd64, not windows/amd64
  qemu         the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not windows/amd64
  container    runs container:linux/amd64, not vm:linux/amd64
[warden] ERROR: no driver fits vm:linux/amd64 (--guest):
  vz: not installed
  hyperv: runs vm:windows/amd64, not vm:linux/amd64
  firecracker: the copy linked into warden runs on linux/amd64, not windows/amd64
  qemu: the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not windows/amd64
  container: runs container:linux/amd64, not vm:linux/amd64
  To fix: install what one of them lacks, ask for another guest with --guest, or name a driver with --driver; a container build is --guest container:linux
```

```json
{"guest":"vm:linux/amd64","guest_source":"--guest","driver":null,"driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed"},{"name":"hyperv","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden.exe","found":"linked","state":"passed-over","reason":"runs vm:windows/amd64, not vm:linux/amd64"},{"name":"firecracker","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden.exe","found":"linked","state":"passed-over","reason":"the copy linked into warden runs on linux/amd64, not windows/amd64"},{"name":"qemu","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden.exe","found":"linked","state":"passed-over","reason":"the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not windows/amd64"},{"name":"container","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden-driver-container.exe","found":"beside-warden","state":"passed-over","reason":"runs container:linux/amd64, not vm:linux/amd64"}]}

```

## driver which --json, nothing configured

```json
{"guest":"vm:windows/amd64","guest_source":"this machine's own","driver":"hyperv","driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed"},{"name":"hyperv","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden.exe","found":"linked","state":"selected","reason":""},{"name":"firecracker","path":"","found":"","state":"not-considered","reason":""},{"name":"qemu","path":"","found":"","state":"not-considered","reason":""},{"name":"container","path":"","found":"","state":"not-considered","reason":""}]}

```

## driver.json, build guest-windows

```json
{
  "name": "hyperv",
  "version": "dev",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\driver-selection\\dist\\warden.exe",
  "sha256": "130a50f94c6b960e861bf1e2895c1a8be3805e590d34068c0b7ba241b7ab1133",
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
  "sha256": "130a50f94c6b960e861bf1e2895c1a8be3805e590d34068c0b7ba241b7ab1133",
  "found": "linked",
  "shadowed": []
}
```
