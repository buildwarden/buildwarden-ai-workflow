# round-proof: validate/macos-finch at buildwarden 706f88bb7702

Session `macbook.attended-20270102T021235Z`, 2027-01-02 02:12 to 02:17Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple M5 Max,
macOS 27.2.1. Worktree detached and clean at the pushed head `706f88bb770259d8621cb395ffbb7fdc4a951715` (PR 231), which had not moved at
the end. No sudo, no install, no setting changed.

## Result: **pass**

The item's command, run twice, each time in a new directory and beside the other two drivers' steps: exit 0 both times,
`macos-finch: every check passed`. In the first run the relay 1.0.0-dev.2 was in warden's cache already, from the drivers' own rounds.
Before the second, the cache's `relay` directory was removed, so that the relay is downloaded too.

The second run:

```
Installing BuildWarden v0.7.0-dev.11 (darwin/arm64)...
Installed: ~/buildwarden-loop/.scratch/rp-finch-2/bin/warden (v0.7.0-dev.11)
Add to your PATH: export PATH="~/buildwarden-loop/.scratch/rp-finch-2/bin:$PATH"
== ok: buildwarden_0.7.0-dev.11_darwin_arm64.tar.gz is the file checksums.txt names, 56e97bc2082545d35326f5599442f4809aa339a9dc7b956d05a552ae56e753f8
== ~/buildwarden-loop/.scratch/rp-finch-2/bin/warden --version
warden version 0.7.0-dev.11
== exit 0
== ok: warden is v0.7.0-dev.11
== ~/buildwarden-loop/.scratch/rp-finch-2/bin/warden driver which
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
== ~/buildwarden-loop/.scratch/rp-finch-2/bin/warden driver which --driver finch
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: finch for container:linux/arm64 (driver: --driver; guest: the driver's first)
  finch  fits (would download 1.0.0-dev.2 from https://buildwarden.github.io/buildwarden-registry)
== exit 0
== ~/buildwarden-loop/.scratch/rp-finch-2/bin/warden build --driver finch --image public.ecr.aws/docker/library/alpine:3.20 --script build.sh -o out-finch .
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: finch for container:linux/arm64 (driver: --driver; guest: the driver's first)
[warden] finch is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading finch 1.0.0-dev.2 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-container/releases/download/v1.0.0-dev.2/warden-driver-container-darwin-arm64
[warden] installed finch 1.0.0-dev.2: ~/buildwarden-loop/.scratch/rp-finch-2/drivers/warden-driver-finch
[warden] input: script build.sh in public.ecr.aws/docker/library/alpine:3.20 (--script, --image)
[warden] Build ID: jye0d8m8
[warden] Downloading relay 1.0.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
public.ecr.aws/docker/library/alpine:3.20: resolving      |--------------------------------------| 
elapsed: 0.1 s                             total:   0.0 B (0.0 B/s)                                         
public.ecr.aws/docker/library/alpine:3.20: resolving      |--------------------------------------| 
elapsed: 0.2 s                             total:   0.0 B (0.0 B/s)                                         
public.ecr.aws/docker/library/alpine:3.20: resolving      |--------------------------------------| 
elapsed: 0.3 s                             total:   0.0 B (0.0 B/s)                                         
public.ecr.aws/docker/library/alpine:3.20: resolving      |--------------------------------------| 
elapsed: 0.4 s                             total:   0.0 B (0.0 B/s)                                         
public.ecr.aws/docker/library/alpine:3.20: resolving      |--------------------------------------| 
elapsed: 0.5 s                             total:   0.0 B (0.0 B/s)                                         
public.ecr.aws/docker/library/alpine:3.20: resolving      |--------------------------------------| 
elapsed: 0.6 s                             total:   0.0 B (0.0 B/s)                                         
public.ecr.aws/docker/library/alpine:3.20: resolving      |--------------------------------------| 
elapsed: 0.7 s                             total:   0.0 B (0.0 B/s)                                         
public.ecr.aws/docker/library/alpine:3.20:                                        resolved       |++++++++++++++++++++++++++++++++++++++| 
index-sha256:d9e853e87e55526f6b2917df91a2115c36dd7c696a35be12163d44e6e2a4b6bc:    done           |++++++++++++++++++++++++++++++++++++++| 
manifest-sha256:45e09956dc667c5eff3583c9d94830261fb1ca0be10a0a7db36266edf5de9e1d: done           |++++++++++++++++++++++++++++++++++++++| 
config-sha256:ab3fe4defd29ba6231229a4d41440ac8bde8218e85870e53876277faa24b35c4:   done           |++++++++++++++++++++++++++++++++++++++| 
elapsed: 0.8 s                                                                    total:   0.0 B (0.0 B/s)                                         
[warden] Allocating network...
[warden] Starting relay...
time="2027-01-01T18:15:15-08:00" level=warning msg="failed to remove hosts file for container \"b1150ba581af22f60c49b7bde6d29ef7e716f0e27fadd618a4e41f4f533b57d0\"" error="hosts-store error\nnot found\nstat /var/lib/nerdctl/1935db59/etchosts/finch/b1150ba581af2
time="2027-01-01T18:15:16-08:00" level=warning msg="failed to remove hosts file for container \"3c93776f535454e296e37099f2578789938dcf43b042f7eb76ef3d5d34c8c675\"" error="hosts-store error\nnot found\nstat /var/lib/nerdctl/1935db59/etchosts/finch/3c93776f53545
time="2027-01-01T18:15:18-08:00" level=warning msg="failed to remove hosts file for container \"81766b707fe74baef5b750d6626ddb10bd668d1d107612af23d5965eab303e38\"" error="hosts-store error\nnot found\nstat /var/lib/nerdctl/1935db59/etchosts/finch/81766b707fe74
time="2027-01-01T18:15:18-08:00" level=warning msg="failed to remove hosts file for container \"fe285241c064721b71225b302789a3bb2d9378ae558d31d1d8deb0acd1fbefe0\"" error="hosts-store error\nnot found\nstat /var/lib/nerdctl/1935db59/etchosts/finch/fe285241c0647
[warden] Starting build container...
[warden] Executing build...
artifact stored: page (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: out-finch)
== exit 0
== ok: finch 1.0.0-dev.2 is downloaded
== ok: out-finch/driver.json has installed_from, with the digest of the file that ran
== ok: out-finch/driver.json names finch 1.0.0-dev.2
2027-01-02T02:15:15.345Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== ~/buildwarden-loop/.scratch/rp-finch-2/bin/warden inspect out-finch
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  oci-image/v1  payload verified
    public.ecr.aws/docker/library/alpine:3.20 sha256:d9e853e87e55526f6b2917df91a2115c36dd7c696a35be12163d44e6e2a4b6bc (not the payload's own hash: the runtime re-serialized the manifest, or the digest names an index)
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT public.ecr.aws/docker/library/alpine:3.20 (902 bytes)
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
== macos-finch: every check passed
```

driver.json of the first build:

```
{
  "name": "finch",
  "version": "1.0.0-dev.2",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/rp-finch-2/drivers/warden-driver-finch",
  "sha256": "a475c826dcaef8265ff875ade32d3dcd0c29b8d3234e9e1b8943424b77ce4870",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-container/releases/download/v1.0.0-dev.2/warden-driver-container-darwin-arm64",
    "digest": "sha256:a475c826dcaef8265ff875ade32d3dcd0c29b8d3234e9e1b8943424b77ce4870"
  }
}
```
