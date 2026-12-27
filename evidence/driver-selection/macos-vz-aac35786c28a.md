# driver-selection: validate/macos-vz at buildwarden aac35786c28a

Session `macbook.attended-20261227T075225Z`, 2026-12-27, in the Claude desktop app over Remote Control; nothing needed Jeff.
Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktree detached and clean at the pushed head,
which had not moved at the end: buildwarden `aac35786c28a403e32e8453fa9cb210574e9b1c2` (PR 217). No sudo, no install, no privacy
setting changed.

Run from Terminal, from a script the session opened with `open -g -a Terminal`, with no
`warden.toml` and no `WARDEN_*` variable; no prompt had to be answered. The vz driver is the one
`make build` makes and signs in buildwarden.

## Result: pass

Both cases of the item's note ran, and none was left out.

| Case | Seen |
|---|---|
| 1 a build of a directory with a `build.sh`, nothing configured | exit 0, one macOS VM; prints `driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)`; driver.json names vz, its digest the binary's; inspect exit 0, 7 signatures valid, all channels closed; nothing left |
| 2 `driver which --guest linux` | exit 0, qemu, linked into warden; with a `PATH` that lacks its programs, exit 1, `qemu-img is not on PATH; qemu-system-aarch64 is not on PATH`, and the fix names both and the container build |
| `driver which --json`, nothing configured (the design keeps it) | exit 0, vz selected, the rest `not-considered` |

The round ran twice, both passing. The first started within a second of macos-any's own
`make build` rewriting `dist/` from the same source, so it was run again; this is the second.

```
Sun Dec 27 07:54:09 UTC 2026
config files here: 0; config env: 0
1
## which
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
  vz           fits (~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-vz)
  hyperv       not considered
  firecracker  not considered
  qemu         not considered
  container    not considered
exit 0
{"guest":"vm:darwin/arm64","guest_source":"this machine's own","driver":"vz","driver_source":"first that fits","candidates":[{"name":"vz","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-vz","found":"beside-warden","state":"selected","reason":""},{"name":"hyperv","path":"","found":"","state":"not-considered","reason":""},{"name":"firecracker","path":"","found":"","state":"not-considered","reason":""},{"name":"qemu","path":"","found":"","state":"not-considered","reason":""},{"name":"container","path":"","found":"","state":"not-considered","reason":""}]}

exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
## list
NAME           RUNS                                                                                                         FOUND
container      ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-container  beside warden
qemu           (linked into warden)                                                                                         linked
vz             ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-vz         beside warden
hyperv         (linked into warden)                                                                                         linked
firecracker    (linked into warden)                                                                                         linked
no driver is named: `warden driver which` shows the one a build would use
## which --guest linux
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: qemu for vm:linux/arm64 (driver: first that fits; guest: --guest)
  vz           runs vm:darwin/arm64, not vm:linux/arm64
  hyperv       the copy linked into warden runs on windows/amd64, not darwin/arm64
  firecracker  the copy linked into warden runs on linux/amd64, not darwin/arm64
  qemu         fits (linked into warden)
  container    not considered
exit 0
{"guest":"vm:linux/arm64","guest_source":"--guest","driver":"qemu","driver_source":"first that fits","candidates":[{"name":"vz","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-vz","found":"beside-warden","state":"passed-over","reason":"runs vm:darwin/arm64, not vm:linux/arm64"},{"name":"hyperv","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden","found":"linked","state":"passed-over","reason":"the copy linked into warden runs on windows/amd64, not darwin/arm64"},{"name":"firecracker","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden","found":"linked","state":"passed-over","reason":"the copy linked into warden runs on linux/amd64, not darwin/arm64"},{"name":"qemu","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden","found":"linked","state":"selected","reason":""},{"name":"container","path":"","found":"","state":"not-considered","reason":""}]}

## the same, qemu-img not on PATH
/opt/homebrew/bin/qemu-img
qemu-img not found
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: none for vm:linux/arm64 (driver: first that fits; guest: --guest)
  vz           runs vm:darwin/arm64, not vm:linux/arm64
  hyperv       the copy linked into warden runs on windows/amd64, not darwin/arm64
  firecracker  the copy linked into warden runs on linux/amd64, not darwin/arm64
  qemu         qemu-img is not on PATH; qemu-system-aarch64 is not on PATH
  container    runs container:linux/arm64, not vm:linux/arm64
[warden] ERROR: no driver fits vm:linux/arm64 (--guest):
  vz: runs vm:darwin/arm64, not vm:linux/arm64
  hyperv: the copy linked into warden runs on windows/amd64, not darwin/arm64
  firecracker: the copy linked into warden runs on linux/amd64, not darwin/arm64
  qemu: qemu-img is not on PATH; qemu-system-aarch64 is not on PATH
  container: runs container:linux/arm64, not vm:linux/arm64
  To fix: install qemu-img and qemu-system-aarch64, ask for another guest with --guest, or name a driver with --driver; a container build is --guest container:linux
exit 1
## build, nothing configured
== build: exit 0 in 10s; VMs seen 1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
direct-boot build ok
warden: build SUCCEEDED (output: out/build)
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-vz",
  "sha256": "8ed3c13090732b14ea9497bce55d93f749dac486f22517a98bc6574c28152645",
  "found": "beside-warden",
  "shadowed": []
}
8ed3c13090732b14ea9497bce55d93f749dac486f22517a98bc6574c28152645  ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-vz
   inspect exit 0:  SIGNATURES: ✅ All 7 signatures valid; COMPLETENESS: ✅ All channels closed;
VMs left 0; driver runs 0; work dirs 
Sun Dec 27 07:54:20 UTC 2026

### net before 07:54:09Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 07:54:19Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
