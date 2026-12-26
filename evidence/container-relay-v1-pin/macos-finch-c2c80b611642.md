# container-relay-v1-pin: validate/macos-finch at driver-container c2c80b611642, buildwarden 68cdbb852d8a

Session `macbook.attended-20261226T223641Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing needed
Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end. No sudo, no install, no privacy setting changed.

- buildwarden-driver-container `c2c80b611642da792b60a2fce37356518405e43c` (PR 9), kit pin `v0.7.0-dev.8.0.20261226204822-67f43c75913b`
- buildwarden `68cdbb852d8a8456788a2a47f8dfc1a5fa96f392` (PR 215)

Runtime: finch, its VM already running, its configuration unchanged. The suite ran beside the
vz driver's round of driver-statement-vz; the builds ran after both, alone.

## Result: **pass**

The scope is the item's note, "What each native host runs". Before the first build the `relay`
directory of warden's cache and the `warden-relay-image` images were removed, and only those.

| Case | Seen |
|---|---|
| relay case 1, twice | exit 0 both; the first downloads relay 1.0.0-dev.1 and builds its image, the second prints neither line; inspect exit 0, 18 signatures valid, HTTP, HTTPS and the artifact recorded; relay.log names 1.0.0-dev.1; driver.json `beside-warden`, its digest the binary's |
| `trailing_download_timeout_seconds = 30` | exit 0; the script ended with 46,870,737 of 264,990,720 bytes fetched; relay.log has `wait at completion: up to 30s`, waited 3.8 s, `1 exchanges ended, 0 cut off`; the ledger holds all 264,990,720 bytes, the server's content-length, and all channels closed |
| the same with `relay_source` at v0.1.0-dev.2 | exit 1 at the claim, with the configuration page's error and fix |
| `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=finch --base-image alpine:3.20 --skip shell"` | exit 0, 181 s, 35 ok, `guest linux: pass`; also skipped as not declared: the relay VM keys, ext, keep; Docker Hub refused nothing |

No container was left. The download is alpine-standard-3.21.0-aarch64.iso, started in the
background by the last step. finch prints `failed to remove hosts file` warnings while builds
are torn down; no exit code changed.

```
doctor 0: ok
NAME            RUNS                                                                                                                                FOUND
container    *  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-relay-v1-pin/dist/warden-driver-container  beside warden
qemu            (linked into warden)                                                                                                                linked
vz              -                                                                                                                                   not found
hyperv          (linked into warden)                                                                                                                linked
firecracker     (linked into warden)                                                                                                                linked
removed warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06 0
removed warden-relay-image:a34df0cc4221ccd5739d46d6da8d42c7c80a1b4d9a000892f28b9035758a5508 0
relay images 0; relay dir 0
== c1-1: exit 0 in 9s
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
[warden] Building relay image: warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06
warden: build SUCCEEDED (output: out/c1-1)
   inspect exit 0
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (207 bytes)
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
2026-12-26T22:42:56.693Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== c1-2: exit 0 in 9s
warden: build SUCCEEDED (output: out/c1-2)
   inspect exit 0
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (207 bytes)
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
2026-12-26T22:43:05.876Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
{
  "name": "container",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-relay-v1-pin/dist/warden-driver-container",
  "sha256": "3ae4ff8df378537f8c1fe1099bcb07182c5449e0c344067a51ae09d101638c9f",
  "found": "beside-warden",
  "shadowed": []
}
3ae4ff8df378537f8c1fe1099bcb07182c5449e0c344067a51ae09d101638c9f  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-relay-v1-pin/dist/warden-driver-container
== trail: exit 0 in 13s
[warden] At completion the relay waits up to 30s for downloads in progress ([relay] trailing_download_timeout_seconds in trail.toml)
time="2026-12-26T14:43:15-08:00" level=warning msg="failed to remove hosts file for container \"e64492bd2fbeb414480255ff5d2e0bc9434377ba88d0c35e247e0f259598d039\"" error="hosts-store error\nnot found\nstat /var/lib/nerdctl/1935db59/etchosts/finch/e64492bd2fbeb414480255ff5d2e0bc9434377ba88d0c35e247e0
time="2026-12-26T14:43:15-08:00" level=warning msg="failed to remove hosts file for container \"63ffa8c218bf162c1d27dbfd7a0512027d6179613505f08251a4dee7fd4b456b\"" error="hosts-store error\nnot found\nstat /var/lib/nerdctl/1935db59/etchosts/finch/63ffa8c218bf162c1d27dbfd7a0512027d6179613505f08251a4d
time="2026-12-26T14:43:17-08:00" level=warning msg="failed to remove hosts file for container \"f52ead6978c5c794994fe9ae9be62ef66365b34ab6d3e3292ab654ce22183c85\"" error="hosts-store error\nnot found\nstat /var/lib/nerdctl/1935db59/etchosts/finch/f52ead6978c5c794994fe9ae9be62ef66365b34ab6d3e3292ab65
time="2026-12-26T14:43:17-08:00" level=warning msg="failed to remove hosts file for container \"e73ead74524fb91a6086b92706f17468359107b9e222a6d2ae18c81d3391a1e2\"" error="hosts-store error\nnot found\nstat /var/lib/nerdctl/1935db59/etchosts/finch/e73ead74524fb91a6086b92706f17468359107b9e222a6d2ae18c
-rw-r--r--    1 root     root      46870737 Dec 26 22:43 /tmp/iso
script ends with the download running: 15
warden: build SUCCEEDED (output: out/trail)
   inspect exit 0
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (253 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/alpine-standard-3.21.0-aarch64.iso (264990720 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
2026-12-26T22:43:14.451Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
2026-12-26T22:43:17.906Z INFO claimed: collector the tunnel, capture none
2026-12-26T22:43:17.906Z INFO resolvers from the claim: 192.168.5.2
2026-12-26T22:43:17.906Z INFO upstream roots: 150: SHA-256 018e13f0772532cf809bd1b17281867283fc48c6e13be9c69812854a490c1b05, SHA-256 cecddc905099d8dadfc5b1d209b737cbe2c18cfb2c10c0ff0bcf0d3286fc1aa2, SHA-256 6b9c08e86eb0f767cfad65cd98b62149e5494a67f5845e7bd1ed019f27b86bd6, SHA-256 1ba5b2aa8c65401a82960118f80bec4f62304d83cec4713a1
2026-12-26T22:43:17.906Z INFO relay address 100.64.87.2, build link none
2026-12-26T22:43:17.906Z INFO upstream exceptions: none
2026-12-26T22:43:17.906Z INFO wait at completion: up to 30s
2026-12-26T22:43:17.906Z INFO CA: RSA 2048, leaves ECDSA P-256, valid 2026-12-26T21:43:17Z to 2026-12-27T23:43:17Z, SHA-256 194778f1b1bf1dadf36ac3f151ec33d917117b42d3354d53b7dc65f69d6f38ce
2026-12-26T22:43:18.182Z INFO upstream dl-cdn.alpinelinux.org:443 at 167.82.14.132:443: TLSv1_3, group X25519MLKEM768, suite TLS13_AES_128_GCM_SHA256, certificate verified
2026-12-26T22:43:19.140Z INFO completion: waiting for 1 exchanges in progress
2026-12-26T22:43:22.971Z INFO completion: 1 exchanges ended, 0 cut off
2026-12-26T22:43:22.975Z INFO completed with exit code 0: the ledger finished and acknowledged, the completion delivered
== old: exit 1 in 9s
[warden] Downloading relay 0.1.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/
[warden] Building relay image: warden-relay-image:a34df0cc4221ccd5739d46d6da8d42c7c80a1b4d9a000892f28b9035758a5508
[warden] Pulling image: alpine:3.20
--
warden: build FAILED
[warden] ERROR: this driver's relay does not take [relay] trailing_download_timeout_seconds (relaycfg: claim rejected: HTTP 400: invalid claim: unknown field "trailing_download_timeout_seconds")
  To fix: remove [relay] trailing_download_timeout_seconds from old.toml, or set it to 0, for builds with this driver
containers left: 0
### net before 22:39:49Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 22:43:34Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
