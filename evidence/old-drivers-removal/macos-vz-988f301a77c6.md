# old-drivers-removal: validate/macos-vz at buildwarden 988f301a77c6

Session `macbook.attended-20261229T023737Z`, 2026-12-29 02:37 to 02:47Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the pushed heads, which had not moved at the end:

- buildwarden `988f301a77c6bf8e68d8e471872b7afc4c528703` (PR 224)
- buildwarden-specs `1839dcf10eaf774ae9a2bcad4debdc6ef2c01f5c` (PR 35), prose alone, and buildwarden-relay
  `c0cf9759e403e551842764f20138fe099e90a549` (PR 35), `AGENTS.md` and `docs/` alone: nothing was run in these two

No sudo, no setting changed.

## Result: **pass**

`warden` was copied alone to an empty folder, with an empty `WARDEN_DRIVER_DIR`, and run straight from the session's shell.

1. `warden build --script build.sh` downloads the separate vz 1.0.0-dev.1 from the live registry and builds in the prepared image:
   exit 0, 11 signatures valid, no driver process or work directory left.
2. `image list` shows the two prepared images, the active one first, and `image verify` finds every file of both `ok`; the same with
   `--driver vz`. Before the driver is there, `image list` says that no image is prepared, exit 0.

The output, whole:

```
Tue Dec 29 02:39:31 UTC 2026
1fe61b123b1c8aff3955f5360c4a0e000f163502c269624781e0f59373636b95  A/warden
folder A: warden
drivers' folder:

$ <round>/A/warden --color never driver list   (in w)
NAME           VERSION  RUNS  FOUND
finch          -        -     not found
podman         -        -     not found
docker         -        -     not found
qemu           -        -     not found
vz             -        -     not found
hyperv         -        -     not found
firecracker    -        -     not found
warden driver install puts drivers in <round>/D
no driver is named: `warden driver which` shows the one a build would use
exit 0

$ <round>/A/warden --color never image list   (in w)
No prepared images. Run 'warden image prepare --driver <driver>'.
exit 0

$ <round>/A/warden --color never build --script build.sh -o <round>/out/b1   (in w)
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
[warden] vz is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading vz 1.0.0-dev.1 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64
[warden] installed vz 1.0.0-dev.1: <round>/D/warden-driver-vz
[warden] input: script build.sh (--script)
27.2.1
build ok
warden: build SUCCEEDED (output: <round>/out/b1)
exit 0
drivers' folder: .lock warden-driver-vz
{
  "name": "vz",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "<round>/D/warden-driver-vz",
  "sha256": "ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64",
    "digest": "sha256:ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35"
  }
}
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:b99439fb7d8d  prepared by warden dev from 1 input(s)
✅ ENVIRONMENT  (2264 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed

$ <round>/A/warden --color never image list   (in w)
vz      macos    ~/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
vz      macos    ~/.cache/warden/images/macos-a139c218a2010753  older   UniversalMac_27.2_26B123_Restore.ipsw
exit 0

$ <round>/A/warden --color never image verify   (in w)
[warden] hashing aux-storage (32.0 MiB)...
[warden] hashing disk.img (64.0 GiB)...
[warden] hashing hardware-model (132 B)...
[warden] hashing machine-id (60 B)...
[warden] hashing aux-storage (32.0 MiB)...
[warden] hashing disk.img (64.0 GiB)...
[warden] hashing hardware-model (132 B)...
[warden] hashing machine-id (60 B)...
vz      ok       ~/.cache/warden/images/macos-0181f7e0b146845c/aux-storage
vz      ok       ~/.cache/warden/images/macos-0181f7e0b146845c/disk.img
vz      ok       ~/.cache/warden/images/macos-0181f7e0b146845c/hardware-model
vz      ok       ~/.cache/warden/images/macos-0181f7e0b146845c/machine-id
vz      ok       ~/.cache/warden/images/macos-a139c218a2010753/aux-storage
vz      ok       ~/.cache/warden/images/macos-a139c218a2010753/disk.img
vz      ok       ~/.cache/warden/images/macos-a139c218a2010753/hardware-model
vz      ok       ~/.cache/warden/images/macos-a139c218a2010753/machine-id
exit 0

$ <round>/A/warden --color never image list --driver vz   (in w)
vz      macos    ~/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
vz      macos    ~/.cache/warden/images/macos-a139c218a2010753  older   UniversalMac_27.2_26B123_Restore.ipsw
exit 0

$ <round>/A/warden --color never image verify --driver vz   (in w)
[warden] hashing aux-storage (32.0 MiB)...
[warden] hashing disk.img (64.0 GiB)...
[warden] hashing hardware-model (132 B)...
[warden] hashing machine-id (60 B)...
[warden] hashing aux-storage (32.0 MiB)...
[warden] hashing disk.img (64.0 GiB)...
[warden] hashing hardware-model (132 B)...
[warden] hashing machine-id (60 B)...
vz      ok       ~/.cache/warden/images/macos-0181f7e0b146845c/aux-storage
vz      ok       ~/.cache/warden/images/macos-0181f7e0b146845c/disk.img
vz      ok       ~/.cache/warden/images/macos-0181f7e0b146845c/hardware-model
vz      ok       ~/.cache/warden/images/macos-0181f7e0b146845c/machine-id
vz      ok       ~/.cache/warden/images/macos-a139c218a2010753/aux-storage
vz      ok       ~/.cache/warden/images/macos-a139c218a2010753/disk.img
vz      ok       ~/.cache/warden/images/macos-a139c218a2010753/hardware-model
vz      ok       ~/.cache/warden/images/macos-a139c218a2010753/machine-id
exit 0

$ <round>/A/warden --color never driver list   (in w)
NAME           VERSION      RUNS                                                                     FOUND
finch          -            -                                                                        not found
podman         -            -                                                                        not found
docker         -            -                                                                        not found
qemu           -            -                                                                        not found
vz             1.0.0-dev.1  <round>/D/warden-driver-vz  installed
hyperv         -            -                                                                        not found
firecracker    -            -                                                                        not found
warden driver install puts drivers in <round>/D
no driver is named: `warden driver which` shows the one a build would use
exit 0

driver processes: 0; work directories: 0
Tue Dec 29 02:41:20 UTC 2026
```

The script:

```sh
#!/bin/bash
# old-drivers-removal, macos-vz: warden alone, drivers' folder empty, straight from the shell.
cd "$(dirname "$0")" || exit 1
L=$PWD; unset WARDEN_REGISTRIES WARDEN_DRIVER_INSTALL WARDEN_CONFIG WARDEN_DRIVER
export PATH=/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin
mkdir -p A D w out; cp ~/buildwarden-loop/.scratch/buildwarden/buildwarden/old-drivers-removal/dist/warden A/; export WARDEN_DRIVER_DIR=$L/D; W=$L/A/warden
printf '#!/bin/sh\nset -e\nsw_vers -productVersion\ncurl -fsS -o /dev/null https://example.com/ && echo "build ok"\n' > w/build.sh
run() { echo; echo "$ ${*//$L/<round>}   (in w)"; (cd w && "$@") 2>&1; echo "exit $?"; }
date -u; shasum -a 256 A/warden; echo "folder A: $(ls A)"; echo "drivers' folder: $(ls -A D)"
run "$W" --color never driver list
run "$W" --color never image list
run "$W" --color never build --script build.sh -o "$L/out/b1"
echo "drivers' folder: $(ls -A D | tr '\n' ' ')"; cat out/b1/driver.json; "$W" --color never inspect out/b1 | grep -E 'SIGNATURES|COMPLETENESS|ENVIRONMENT|disk|GET https'
run "$W" --color never image list
run "$W" --color never image verify
run "$W" --color never image list --driver vz
run "$W" --color never image verify --driver vz
run "$W" --color never driver list
echo; echo "driver processes: $(ps -A -o args | grep -c '[w]arden-driver-vz run'); work directories: $(ls "${TMPDIR%/}" | grep -c '^warden-vz-')"; date -u
```
