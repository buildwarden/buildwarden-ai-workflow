# round-proof: validate/macos-qemu at buildwarden 706f88bb7702

Session `macbook.attended-20270102T021235Z`, 2027-01-02 02:12 to 02:17Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple M5 Max,
macOS 27.2.1. Worktree detached and clean at the pushed head `706f88bb770259d8621cb395ffbb7fdc4a951715` (PR 231), which had not moved at
the end. No sudo, no install, no setting changed.

## Result: **pass**

The item's command, run twice, each time in a new directory and beside the other two drivers' steps: exit 0 both times,
`macos-qemu: every check passed`. In the first run the relay 1.0.0-dev.2 was in warden's cache already, from the drivers' own rounds.
Before the second, the cache's `relay` directory was removed: the vz and finch steps, which ran at the same time, each say `Downloading relay`, and this one does not: it used the VM relay that the vz step had just downloaded.

The second run:

```
Installing BuildWarden v0.7.0-dev.11 (darwin/arm64)...
Installed: ~/buildwarden-loop/.scratch/rp-qemu-2/bin/warden (v0.7.0-dev.11)
Add to your PATH: export PATH="~/buildwarden-loop/.scratch/rp-qemu-2/bin:$PATH"
== ok: buildwarden_0.7.0-dev.11_darwin_arm64.tar.gz is the file checksums.txt names, 56e97bc2082545d35326f5599442f4809aa339a9dc7b956d05a552ae56e753f8
== ~/buildwarden-loop/.scratch/rp-qemu-2/bin/warden --version
warden version 0.7.0-dev.11
== exit 0
== ok: warden is v0.7.0-dev.11
== ~/buildwarden-loop/.scratch/rp-qemu-2/bin/warden driver which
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
== ~/buildwarden-loop/.scratch/rp-qemu-2/bin/warden driver which --driver qemu
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: qemu for vm:linux/arm64 (driver: --driver; guest: the driver's first)
  qemu  fits (would download 1.0.0-dev.2 from https://buildwarden.github.io/buildwarden-registry)
== exit 0
== ~/buildwarden-loop/.scratch/rp-qemu-2/bin/warden build --driver qemu --script direct.sh -o out-qemu .
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: qemu for vm:linux/arm64 (driver: --driver; guest: the driver's first)
[warden] qemu is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading qemu 1.0.0-dev.2 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-qemu/releases/download/v1.0.0-dev.2/warden-driver-qemu-darwin-arm64
[warden] installed qemu 1.0.0-dev.2: ~/buildwarden-loop/.scratch/rp-qemu-2/drivers/warden-driver-qemu
[warden] input: script direct.sh (--script)
[warden] preparing build environment...
[warden] starting relay...
[warden] starting build...
[warden] running...
artifact stored: page (577 bytes)
warden: build SUCCEEDED (output: out-qemu)
== exit 0
== ok: qemu 1.0.0-dev.2 is downloaded
== ok: out-qemu/driver.json has installed_from, with the digest of the file that ran
== ok: out-qemu/driver.json names qemu 1.0.0-dev.2
2027-01-02T02:15:23.517Z INFO relay 1.0.0-dev.2 started: mode vm, claim address 10.0.2.15:8301, build interface eth0
== ~/buildwarden-loop/.scratch/rp-qemu-2/bin/warden inspect out-qemu
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    qemu linux/arm64
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.3 MB  sha256:fc69f9d96369  local
    seed     1 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (763 bytes)
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (89 bytes)
✅ GET http://example.com/ (577 bytes)
✅ ARTIFACT POST /page (577 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 13 records, 5 requests, 2.6 KB audited, 1 artifact(s)
  SIGNATURES: ✅ All 14 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
== exit 0
== ok: the ledger has the fetch of http://example.com/
== ~/buildwarden-loop/.scratch/rp-qemu-2/bin/warden build --driver qemu --image alpine:3.21 --script build.sh -o out-qemu-image .
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: qemu for vm:linux/arm64 (driver: --driver; guest: the driver's first)
[warden] input: script build.sh in alpine:3.21 (--script, --image)
[warden] image: alpine:3.21, already prepared: ~/Library/Caches/warden/images/alpine_3_21.qcow2
[warden] preparing build environment...
[warden] starting relay...
[warden] starting build...
[warden] running...
artifact stored: page (577 bytes)
warden: build SUCCEEDED (output: out-qemu-image)
== exit 0
== ok: out-qemu-image/driver.json names qemu 1.0.0-dev.2
2027-01-02T02:15:24.520Z INFO relay 1.0.0-dev.2 started: mode vm, claim address 10.0.2.15:8301, build interface eth0
== ~/buildwarden-loop/.scratch/rp-qemu-2/bin/warden inspect out-qemu-image
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    qemu linux/arm64
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
    seed     5 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (895 bytes)
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (185 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /page (577 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 13 records, 5 requests, 2.8 KB audited, 1 artifact(s)
  SIGNATURES: ✅ All 14 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
== exit 0
== ok: the ledger has the fetch of https://example.com/
== macos-qemu: every check passed
```

driver.json of the first build:

```
{
  "name": "qemu",
  "version": "1.0.0-dev.2",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/rp-qemu-2/drivers/warden-driver-qemu",
  "sha256": "0bb47ab79842c0036ba76cd78b2df4bbe59dceb3dc010dff9e60b407db5b1695",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-qemu/releases/download/v1.0.0-dev.2/warden-driver-qemu-darwin-arm64",
    "digest": "sha256:0bb47ab79842c0036ba76cd78b2df4bbe59dceb3dc010dff9e60b407db5b1695"
  }
}
```
