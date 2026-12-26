# driver-selection: validate/macos-vz at buildwarden af57807daf3b

Session `macbook.attended-20261226T234135Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing needed
Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktree detached and clean at the
pushed head, which had not moved at the end: buildwarden `af57807daf3b818740e148fbdedfdce057462a66`
(PR 217). No sudo, no install, no privacy setting changed.

Run from Terminal, from a script the session opened with `open -g -a Terminal`, with no
`warden.toml` and no `WARDEN_*` variable; no prompt had to be answered. The vz driver is the one
`make build` makes and signs in buildwarden.

## Result: **pass**

The scope is the item's design, "Tests", native, `macos-vz`; both its cases ran, and none was
left out.

| Case | Seen |
|---|---|
| `warden build` of a directory with a `build.sh`, nothing configured | exit 0 in 10 s, one macOS VM; it prints `driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)`; driver.json names vz, its digest the binary's; inspect exit 0, 7 signatures valid, all channels closed; nothing left |
| `driver which --guest linux` | exit 0, qemu, linked into warden; with a `PATH` that lacks it, exit 1, `qemu-img is not on PATH; qemu-system-aarch64 is not on PATH`, and the build's error |
| `driver which --json`, nothing configured | exit 0, vz selected, the rest `not-considered`; below |

```
Sat Dec 26 23:43:12 UTC 2026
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
  hyperv       runs on windows/amd64, not darwin/arm64
  firecracker  runs on linux/amd64, not darwin/arm64
  qemu         fits (linked into warden)
  container    not considered
exit 0
{"guest":"vm:linux/arm64","guest_source":"--guest","driver":"qemu","driver_source":"first that fits","candidates":[{"name":"vz","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-vz","found":"beside-warden","state":"passed-over","reason":"runs vm:darwin/arm64, not vm:linux/arm64"},{"name":"hyperv","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden","found":"linked","state":"passed-over","reason":"runs on windows/amd64, not darwin/arm64"},{"name":"firecracker","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden","found":"linked","state":"passed-over","reason":"runs on linux/amd64, not darwin/arm64"},{"name":"qemu","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden","found":"linked","state":"selected","reason":""},{"name":"container","path":"","found":"","state":"not-considered","reason":""}]}

## the same, qemu-img not on PATH
/opt/homebrew/bin/qemu-img
qemu-img not found
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: none for vm:linux/arm64 (driver: first that fits; guest: --guest)
  vz           runs vm:darwin/arm64, not vm:linux/arm64
  hyperv       runs on windows/amd64, not darwin/arm64
  firecracker  runs on linux/amd64, not darwin/arm64
  qemu         qemu-img is not on PATH; qemu-system-aarch64 is not on PATH
  container    runs container:linux/arm64, not vm:linux/arm64
[warden] ERROR: no driver fits vm:linux/arm64 (--guest):
  vz: runs vm:darwin/arm64, not vm:linux/arm64
  hyperv: runs on windows/amd64, not darwin/arm64
  firecracker: runs on linux/amd64, not darwin/arm64
  qemu: qemu-img is not on PATH; qemu-system-aarch64 is not on PATH
  container: runs container:linux/arm64, not vm:linux/arm64
  To fix: install what one of them lacks, ask for another guest with --guest, or name a driver with --driver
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
  "sha256": "4f213a02af3ea883ad9056ecf165100c79cc131500807daf6e46e244022d73ef",
  "found": "beside-warden",
  "shadowed": []
}
4f213a02af3ea883ad9056ecf165100c79cc131500807daf6e46e244022d73ef  ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-selection/dist/warden-driver-vz
   inspect exit 0:  SIGNATURES: ✅ All 7 signatures valid; COMPLETENESS: ✅ All channels closed;
VMs left 0; driver runs 0; work dirs 
Sat Dec 26 23:43:23 UTC 2026

### net before 23:43:12Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 23:43:23Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
