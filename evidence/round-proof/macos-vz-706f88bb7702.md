# round-proof: validate/macos-vz at buildwarden 706f88bb7702

Session `macbook.attended-20270102T021235Z`, 2027-01-02 02:12 to 02:17Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple M5 Max,
macOS 27.2.1. Worktree detached and clean at the pushed head `706f88bb770259d8621cb395ffbb7fdc4a951715` (PR 231), which had not moved at
the end. No sudo, no install, no setting changed.

## Result: **pass**

The item's command, run twice, each time in a new directory and beside the other two drivers' steps: exit 0 both times,
`macos-vz: every check passed`. In the first run the relay 1.0.0-dev.2 was in warden's cache already, from the drivers' own rounds.
Before the second, the cache's `relay` directory was removed, so that the relay is downloaded too.

The second run:

```
Installing BuildWarden v0.7.0-dev.11 (darwin/arm64)...
Installed: ~/buildwarden-loop/.scratch/rp-vz-2/bin/warden (v0.7.0-dev.11)
Add to your PATH: export PATH="~/buildwarden-loop/.scratch/rp-vz-2/bin:$PATH"
== ok: buildwarden_0.7.0-dev.11_darwin_arm64.tar.gz is the file checksums.txt names, 56e97bc2082545d35326f5599442f4809aa339a9dc7b956d05a552ae56e753f8
== ~/buildwarden-loop/.scratch/rp-vz-2/bin/warden --version
warden version 0.7.0-dev.11
== exit 0
== ok: warden is v0.7.0-dev.11
== ~/buildwarden-loop/.scratch/rp-vz-2/bin/warden driver which
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
  vz           fits (would download 1.0.0-dev.2 from https://buildwarden.github.io/buildwarden-registry)
  hyperv       not considered
  firecracker  not considered
  qemu         not considered
  finch        not considered
  podman       not considered
  docker       not considered
== exit 0
== ~/buildwarden-loop/.scratch/rp-vz-2/bin/warden driver which --driver vz
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
  vz  fits (would download 1.0.0-dev.2 from https://buildwarden.github.io/buildwarden-registry)
== exit 0
== ~/buildwarden-loop/.scratch/rp-vz-2/bin/warden build --script build.sh -o out-vz .
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
[warden] vz is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading vz 1.0.0-dev.2 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.2/warden-driver-vz-darwin-arm64
[warden] installed vz 1.0.0-dev.2: ~/buildwarden-loop/.scratch/rp-vz-2/drivers/warden-driver-vz
[warden] input: script build.sh (--script)
[warden] Downloading relay 1.0.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/
[warden] the image has trust settings of its own: in this build the relay's certificate takes their place
artifact stored: page (577 bytes)
warden: build SUCCEEDED (output: out-vz)
== exit 0
== ok: vz 1.0.0-dev.2 is downloaded
== ok: out-vz/driver.json has installed_from, with the digest of the file that ran
== ok: out-vz/driver.json names vz 1.0.0-dev.2
2027-01-02T02:15:19.767Z INFO relay 1.0.0-dev.2 started: mode vm, claim address 192.168.64.3:8301, build interface eth0
== ~/buildwarden-loop/.scratch/rp-vz-2/bin/warden inspect out-vz
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    vz macos/arm64
    disk     disk.img  64.0 GB  sha256:56e424834db6  prepared by warden dev from 1 input(s)
    nvram    aux-storage  32.0 MB  sha256:24f2aa83611e  prepared by warden dev from 1 input(s)
    platform hardware-model  132 B  sha256:976e66740c64  prepared by warden dev from 1 input(s)
    platform machine-id  60 B  sha256:dc388cdbcd38  prepared by warden dev from 1 input(s)
    seed     1 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (2264 bytes)
✅ GET /bootstrap (39 bytes)
✅ GET /build-script (185 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /page (577 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 13 records, 5 requests, 4.1 KB audited, 1 artifact(s)
  SIGNATURES: ✅ All 14 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
== exit 0
== ok: the ledger has the fetch of https://example.com/
== macos-vz: every check passed
```

driver.json of the first build:

```
{
  "name": "vz",
  "version": "1.0.0-dev.2",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/rp-vz-2/drivers/warden-driver-vz",
  "sha256": "5de0a32757efd7f3993f213b718e410abf1bde0b604402465b7b77efb8bf645f",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.2/warden-driver-vz-darwin-arm64",
    "digest": "sha256:5de0a32757efd7f3993f213b718e410abf1bde0b604402465b7b77efb8bf645f"
  }
}
```
