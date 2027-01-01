# round-container: validate/macos-finch at driver-container 5ec9edff16f1

Session `macbook.attended-20270101T145302Z`, 2027-01-01 15:38 to 15:52Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, finch version v1.19.0. Worktree detached and clean at the pushed head
`5ec9edff16f1b2021a14709d4e8a40b5efa1ae14` (PR 17), which had not moved at the end. The release's files are the artifact
`release` of dry run 53152654910, whose head is this one. No sudo, no install, no setting changed.

## Result: **pass**

Every case was run. Base images came from public.ecr.aws/docker/library. Docker Hub showed 100 of 100 pulls before and after, and no
log has a 429. warden in the tree is built from module v0.7.0-dev.11 and calls itself `dev`.

| Case | Seen |
|---|---|
| list, doctor | finch, podman and docker beside warden; doctor `ok` |
| no driver named | uses finch and says so (`first that fits`); HTTP, HTTPS and an artifact in the ledger, 18 signatures valid; driver.json `finch`, `beside-warden` (the first build of the relay cases) |
| **HTTPS on a Debian and a Red Hat based image** (asked for beside the cases) | python:3.12-slim-bookworm, Debian 12: Python's urllib, and curl after an apt install with `SSL_CERT_FILE` and `CURL_CA_BUNDLE` unset, both 200, 79 signatures valid. rockylinux:9, Rocky 9.9: curl with and without those two unset, both 200, 15 signatures valid. Each fetch is in the ledger |
| relay 1 to 4 | with the cache's `relay` and the relay image removed, the first build downloads 1.0.0-dev.2 and builds its image, the second neither; binary, directory with `manifest` and named image build; the four refusals as asked; `finch run` of alpine:3.20 exits 1 |
| one file 1 to 4 | as asked; no helper image built, no container seen for the plain `go build` driver |
| a release's file 1, 2 | the entries of finch, podman and docker: `ok`, `describe was run`; the static tier exits 0, 20 ok |
| a release's file 3 | `0.0.0-dryrun` on PATH, doctor `ok`; the build fails as it pulls the holder by digest (404); no image built, no container or network left |
| a release's file 4 | the published holder image was on the machine from an earlier round, so it was removed first; the first build pulls it, the second does not; both pass |
| names 1 to 4 | as asked; `start_vm = false` stops the build with the error, doctor starts nothing, unset starts the VM and passes. finch is the only runtime here, so that no other is tried is not shown |
| input 1 to 4, shell | as asked; exit codes 7 and 0 passed on |
| SIGINT, SIGTERM, driver killed, warden killed | exit 130, 1, 1, 137; no container or network left, before `clean` too |
| `make driver-conformance`, flags as in AGENTS.md | exit 0, 185 s, 35 ok, `guest linux: pass` |
| `make build-link RUNTIME=finch` | exit 0, 310 s: 16 pass, 0 fail; `4-engine` not run, as finch has no remote engine |

```
## an HTTPS fetch on a Debian-based and a Red Hat-based image
== d-deb: exit 0 in 15s
distribution: Debian GNU/Linux 12 (bookworm)
python https 200 577
curl https 200, variables unset
warden: build SUCCEEDED (output: out/d-deb)
✅ GET https://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 79 signatures valid
  COMPLETENESS: ✅ All channels closed
== d-rh: exit 0 in 15s
distribution: Rocky Linux 9.9 (Blue Onyx)
curl https 200
curl https 200, variables unset
warden: build SUCCEEDED (output: out/d-rh)
✅ GET https://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 15 signatures valid
  COMPLETENESS: ✅ All channels closed
end: 0 containers, 0 warden networks
Fri Jan  1 15:38:47 UTC 2027
== build: exit 0 in 1s
== warden: exit 0 in 1s
f8da13d22917ace693b04e8949c21e9676f0c82c25fb83b89f69f74a9d80e34d  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden
fade1cfce5334605e4b5329c701b70e3d729aec74f7342c67ece7ab9125dc7e5  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-docker
fade1cfce5334605e4b5329c701b70e3d729aec74f7342c67ece7ab9125dc7e5  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-finch
fade1cfce5334605e4b5329c701b70e3d729aec74f7342c67ece7ab9125dc7e5  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-podman
## host
== list: exit 0 in 1s
NAME           VERSION  RUNS                                                                                                                      FOUND
finch          dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-finch   beside warden
podman         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-podman  beside warden
docker         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-docker  beside warden
qemu           -        -                                                                                                                         not found
vz             -        -                                                                                                                         not found
hyperv         -        -                                                                                                                         not found
firecracker    -        -                                                                                                                         not found
warden driver install puts drivers in ~/Library/Application Support/warden/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
== which: exit 0 in 0s
{"guest":"container:linux/arm64","guest_source":"--guest","driver":"finch","driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed","version":"","registry":""
exit 0
== doctor: exit 0 in 0s
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
## relay cases
removed warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06 0
relay images 0; cache 0
== c1-1: exit 0 in 11s
== c1-2: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Downloading relay 1.0.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/
   [warden] Building relay image: warden-relay-image:01df98cdcf9141f8f68535ca4fbd0ffd1448ab9cc6706443d84592b9ab2353ff
   warden: build SUCCEEDED (output: out/c1-1)
== inspect-c1-1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
relay 1.0.0-dev.2 started: mode container
   [warden] driver: finch for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/c1-2)
== inspect-c1-2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
relay 1.0.0-dev.2 started: mode container
{
  "name": "finch",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-finch",
  "sha256": "fade1cfce5334605e4b5329c701b70e3d729aec74f7342c67ece7ab9125dc7e5",
  "found": "beside-warden",
  "shadowed": []
}
total 335008
-rw-r--r--@ 1 jeff  staff      9010 Jan  1 07:01 hyperv-vm_amd64_contents.json
-rw-r--r--@ 1 jeff  staff  79691776 Jan  1 07:01 hyperv-vm_amd64_disk.vhdx
== imgbuild: exit 0 in 1s
== c2a: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/c2a)
  SIGNATURES: ✅ All 18 signatures valid
== c2b: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/c2b)
  SIGNATURES: ✅ All 18 signatures valid
== c3a: exit 0 in 9s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: ebi-relay:local
   warden: build SUCCEEDED (output: out/c3a)
  SIGNATURES: ✅ All 18 signatures valid
== c3b: exit 1 in 1s
   [warden] ERROR: the relay image: error pulling image ghcr.io/buildwarden/crr-no-such-relay:v0: exit status 1
     To fix: check that [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rc/c3b.toml names an image the container runtime has or can pull
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
[warden] Pulling relay image: ghcr.io/buildwarden/crr-no-such-relay:v0
   output directory EXISTS for c3b
== c3c: exit 1 in 3s
   [warden] ERROR: the relay (public.ecr.aws/docker/library/alpine:3.20) cannot be run: time="2027-01-01T07:39:40-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start c
     To fix: check that [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rc/c3c.toml names a relay for this machine, or an image whose entry point is one
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: public.ecr.aws/docker/library/alpine:3.20
   output directory EXISTS for c3c
== c4a: exit 1 in 0s
   [warden] ERROR: [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rc/c4a.toml and [driver.finch] relay_source in ~/buildwarden-loop/.scratch/c-macos-finch/rc/c4a.toml are both set: a na
     To fix: remove one of them; to keep relay_source for other drivers, set it under their own [driver.<name>] tables
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   no output directory for c4a
== c4b: exit 1 in 1s
   [warden] ERROR: [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rc/c4b.toml is "dev": the driver no longer builds a relay from source
     To fix: remove it to use the released relay, or set relay_source to a relay binary you built
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   no output directory for c4b
finch run alpine:3.20 exit 1
time="2027-01-01T07:39:41-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable fi
after relay cases: 0 containers, 0 warden networks
## one file
holder warden-holder:f86ab8ead7df5359 netns warden-netns:79d0135912564fc4
warden-holder                           f86ab8ead7df5359                                                    fe8d2fb949b0    49 seconds ago    linux/arm64    2.146MB    1.215MB
warden-holder                           3737f9c3834b4a59                                                    cc2ada18dcea    3 days ago        linux/arm64    2.146MB    1.215MB
warden-holder                           4f3c2bbf3e7b0813                                                    b6cca6ea4a51    3 days ago        linux/arm64    2.146MB    1.215MB
named build 0
plain build 0
go there: none
== o1-list: exit 0 in 0s
NAME           VERSION  RUNS                                                                            FOUND
finch          dev      <scratch>/rc-one/d/warden-driver-finch  PATH
podman         -        -                                                                               not found
docker         -        -                                                                               not found
qemu           -        -                                                                               not found
vz             -        -                                                                               not found
hyperv         -        -                                                                               not found
firecracker    -        -                                                                               not found
warden driver install puts drivers in ~/Library/Application Support/warden/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
== o1-doctor: exit 0 in 0s
ok
== o1: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/o1)
== inspect-o1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "name": "finch",
  "path": "<scratch>/rc-one/d/warden-driver-finch",
  "sha256": "e83a4aafe40e6f812ce4e623e98b0640ff7420d1b977e4976ca5b875be402a53",
  "found": "PATH",
e83a4aafe40e6f812ce4e623e98b0640ff7420d1b977e4976ca5b875be402a53  <scratch>/rc-one/d/warden-driver-finch
driver directory: warden-driver-finch
no helper image built
== o2: exit 0 in 8s
== inspect-o2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "<scratch>/rc-one/junk/warden-driver-finch",
== o3: exit 1 in 1s
   [warden] ERROR: holder image: building ./cmd/warden-pause from source: <scratch>/rc-one/dev/warden-driver-finch (version dev) is not inside a buildwarden-driver-container source tree
     To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use a driver of its dist
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
== o4-doctor: exit 1 in 0s
   [warden] ERROR: this container driver was built without its guest files
     To fix: build it with 'make build' in buildwarden-driver-container, which embeds them
   exit 1
== o4: exit 1 in 0s
   [warden] ERROR: this container driver was built without its guest files
     To fix: build it with 'make build' in buildwarden-driver-container, which embeds them
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
containers seen 0
## a release's file
total 326672
-rw-r--r--@ 1 jeff  wheel       566 Jan  1 07:03 registry-entry-docker-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Jan  1 07:03 registry-entry-docker-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       564 Jan  1 07:03 registry-entry-docker-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Jan  1 07:03 registry-entry-docker-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       572 Jan  1 07:03 registry-entry-docker-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Jan  1 07:03 registry-entry-finch-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Jan  1 07:03 registry-entry-finch-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       562 Jan  1 07:03 registry-entry-finch-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       562 Jan  1 07:03 registry-entry-finch-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       570 Jan  1 07:03 registry-entry-finch-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Jan  1 07:03 registry-entry-podman-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Jan  1 07:03 registry-entry-podman-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       564 Jan  1 07:03 registry-entry-podman-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Jan  1 07:03 registry-entry-podman-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       572 Jan  1 07:03 registry-entry-podman-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel    362168 Jan  1 07:03 third-party-licenses.txt
-rwxr-xr-x@ 1 jeff  wheel  19499712 Jan  1 07:03 warden-driver-container-darwin-amd64
-rwxr-xr-x@ 1 jeff  wheel  18272290 Jan  1 07:03 warden-driver-container-darwin-arm64
-rwxr-xr-x@ 1 jeff  wheel  19313977 Jan  1 07:03 warden-driver-container-linux-amd64
-rwxr-xr-x@ 1 jeff  wheel  18011945 Jan  1 07:03 warden-driver-container-linux-arm64
-rwxr-xr-x@ 1 jeff  wheel  72130560 Jan  1 07:03 warden-driver-container-sources.tar
-rwxr-xr-x@ 1 jeff  wheel  19591168 Jan  1 07:03 warden-driver-container-windows-amd64.exe
b6ea46f5e59b402f065dfbb34e49b24521680ae540a847b20877843ea9a59f47  <scratch>/rc-release/warden-driver-container-darwin-arm64
CodeDirectory v=20400 size=141758 flags=0x20002(adhoc,linker-signed) hashes=4427+0 location=embedded
Signature=adhoc
com.apple.provenance
### 1
== r1-finch: exit 0 in 0s
<scratch>/rc-release/registry-entry-finch-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
== r1-podman: exit 0 in 1s
<scratch>/rc-release/registry-entry-podman-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
== r1-docker: exit 0 in 0s
<scratch>/rc-release/registry-entry-docker-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
### 2
== r2: exit 0 in 2s
skip static: images by name (DRV-87): the driver lists no images
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: probes of a build's image (DRV-89, DRV-30, DRV-31): the driver lists no images
skip static: an image to come (DRV-91): the driver lists no images
skip static: ext with no request (DRV-34): ext is not listed
ok 20
### 3
== r3-list: exit 0 in 0s
NAME           VERSION       RUNS                                                                              FOUND
finch          0.0.0-dryrun  <scratch>/rc-one/rel/warden-driver-finch  PATH
== r3-doctor: exit 0 in 0s
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
== r3: exit 1 in 1s
   [warden] ERROR: driver "finch" (<scratch>/rc-one/rel/warden-driver-finch): holder image: pulling ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a60
     The driver's last output:
       [warden] Build ID: oyac2tao
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
time="2027-01-01T07:40:05-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
time="2027-01-01T07:40:05-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
time="2027-01-01T07:40:05-08:00" level=fatal msg="failed to resolve reference \"ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c\": ghcr.io/buildwarden/holder@sha256:72864ff3aa50f8
[warden] Tearing down environment...
[warden] driver finch: holder image: pulling ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: exit status 1
warden: build FAILED
[warden] ERROR: driver "finch" (<scratch>/rc-one/rel/warden-driver-finch): holder image: pulling ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa
  The driver's last output:
    [warden] Build ID: oyac2tao
    time="2027-01-01T07:40:05-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
    time="2027-01-01T07:40:05-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
    time="2027-01-01T07:40:05-08:00" level=fatal msg="failed to resolve reference \"ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c\": ghcr.io/buildwarden/holder@sha256:72864ff3aa
    [warden] Tearing down environment...
    [warden] driver finch: holder image: pulling ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: exit status 1

  This is a bug in the driver "finch" (<scratch>/rc-one/rel/warden-driver-finch) version 0.0.0-dryrun; report it at https://github.com/buildwarden/buildwarden-driver-container/issues/new

exit 1
5c5
< ebi-relay                               local                                                               sha256:017f3f2268da7dc356a4ec24194b244f10e5edc946b2d697b1b4382f4aed9d1a    53 seconds ago        linux/arm64    8.106MB 
---
> ebi-relay                               local                                                               sha256:017f3f2268da7dc356a4ec24194b244f10e5edc946b2d697b1b4382f4aed9d1a    54 seconds ago        linux/arm64    8.106MB 
after 3: 0 containers, 0 warden networks
### 4
time="2027-01-01T07:40:06-08:00" level=fatal msg="1 errors:\nno such image: ghcr.io/buildwarden/holder@sha256:c0abf7ad06
published image there before: 0
ghcr.io/buildwarden/netns               <none>                                                              sha256:eebc0af5dcbf4f40283cb97794aba4119e2db702b78f40d636f6081294a605cd    eebc0af5dcbf    3 days ago            linux/arm
ghcr.io/buildwarden/holder              <none>                                                              sha256:94df279ba687952345d8f4840f2ad9ae2a303a9e41d337a7347dbcca151ef9f7    94df279ba687    3 days ago            linux/arm
ghcr.io/buildwarden/relay               v0.2.0                                                              sha256:a066f0eb145d023d821f051947584722c4c3d7b99f4c2e7ef298e738dff2b0ad    a066f0eb145d    5 weeks ago           linux/arm
== r4-build: exit 0 in 1s
== r4-list: exit 0 in 0s
finch          0.0.0-native  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-finch   beside warden
== r4-1: exit 0 in 11s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/r4-1)
74:[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
== inspect-r4-1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
== r4-2: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/r4-2)
5:[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
== inspect-r4-2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "version": "0.0.0-native",
  "sha256": "f2412b5906101883f002777074b4a8020398a0545815f4c763c1d72d99c0e5d2",
ghcr.io/buildwarden/holder              <none>                                                              sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3    c0abf7ad061c    17 seconds ago        linux/arm
ghcr.io/buildwarden/netns               <none>                                                              sha256:eebc0af5dcbf4f40283cb97794aba4119e2db702b78f40d636f6081294a605cd    eebc0af5dcbf    3 days ago            linux/arm
ghcr.io/buildwarden/holder              <none>                                                              sha256:94df279ba687952345d8f4840f2ad9ae2a303a9e41d337a7347dbcca151ef9f7    94df279ba687    3 days ago            linux/arm
ghcr.io/buildwarden/relay               v0.2.0                                                              sha256:a066f0eb145d023d821f051947584722c4c3d7b99f4c2e7ef298e738dff2b0ad    a066f0eb145d    5 weeks ago           linux/arm
after 4: 0 containers, 0 warden networks
== r4-again: exit 0 in 0s
== r4-again-list: exit 0 in 1s
finch          dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-finch   beside warden
## names
== n1: exit 1 in 0s
   [warden] ERROR: driver "podman": podman is not on PATH
     To fix: see https://github.com/buildwarden/buildwarden-driver-container/blob/main/docs/guide.md#requirements
   exit 1
   no output directory for n1
== n2: exit 1 in 0s
   [warden] ERROR: --driver is "container", which warden no longer runs: it is now three drivers, finch, podman and docker, each named for its container runtime
     To fix: name the runtime you have, as --driver docker; or name no driver and ask for a Linux container with --guest container:linux
   exit 1
[warden] ERROR: --driver is "container", which warden no longer runs: it is now three drivers, finch, podman and docker, each named for its container runtime
  To fix: name the runtime you have, as --driver docker; or name no driver and ask for a Linux container with --guest container:linux
exit 1
   no output directory for n2
== n2-doctor: exit 1 in 0s
   [warden] ERROR: --driver is "container", which warden no longer runs: it is now three drivers, finch, podman and docker, each named for its container runtime
     To fix: name the runtime you have, as --driver docker; or name no driver and ask for a Linux container with WARDEN_GUEST=container:linux
   exit 1
== n3a: exit 1 in 0s
   [warden] ERROR: finch does not read the settings of the old container driver:
     WARDEN_CTR_CLI: unset it, and name the runtime as the driver, as --driver finch
     To fix: change each as its line says
   exit 1
   [warden] ERROR: finch does not read the settings of the old container driver:
   no output directory for n3a
== n3b: exit 1 in 0s
   [warden] ERROR: finch does not read the settings of the old container driver:
     [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rc/oldkey.toml: write it as [driver.finch] relay_image
     To fix: change each as its line says
   exit 1
   [warden] ERROR: finch does not read the settings of the old container driver:
   no output directory for n3b
== n3c: exit 1 in 0s
   [warden] ERROR: unknown flag --runtime for driver "finch"
     To fix: name the runtime as the driver: --driver finch
   exit 1
     To fix: name the runtime as the driver: --driver finch
   no output directory for n3c
after names: 0 containers, 0 warden networks
## input
### n: ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden build --guest container:linux --driver finch
== in-n-df: exit 0 in 9s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/in-n-df)
== inspect-in-n-df: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "name": "finch",
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/round-container/dist/warden-driver-finch",
  "found": "beside-warden",
== in-n-si: exit 0 in 9s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: script cases/si/build.sh in public.ecr.aws/docker/library/alpine:3.20 (--script, --image)
   script build ran in 3.20.10
   warden: build SUCCEEDED (output: out/in-n-si)
== in-n-proj: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: Dockerfile ([build.driver.finch]; not used: [build])
   project Dockerfile ran
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-finch/rc/out/in-n-proj)
== in-n-norelay: exit 1 in 1s
   [warden] ERROR: the relay image: error pulling image localhost/ebi-no-such-relay:v0: exit status 1
     To fix: check that WARDEN_RELAY_IMAGE names an image the container runtime has or can pull
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
== in-n-unused: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile; not used: WARDEN_IMAGE)
   warden: build SUCCEEDED (output: out/in-n-unused)
== in-n-sonly: exit 1 in 0s
   [warden] ERROR: cases/si/build.sh (--script) needs an image to run in container:linux/arm64
     To fix: name one with it, as --image alpine:3.21
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
== in-n-ionly: exit 1 in 0s
   [warden] ERROR: --image names an image, and --script names no script to run in it
     To fix: give --script too, or drop --image
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
== in-n-none: exit 1 in 0s
   [warden] ERROR: nothing names what to build in container:linux/arm64
     To fix: name a Containerfile with --dockerfile, WARDEN_DOCKERFILE, or dockerfile in [build], [build.guest.linux] or [build.driver.finch] of warden.toml; or a script and its image, as --script build.sh --image alpine:3.21
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   no output directory for in-n-sonly
   no output directory for in-n-ionly
   no output directory for in-n-none
after input n: 0 containers, 0 warden networks
## shell
shell n exit 7: 7
[warden] Dropping into shell (exit to tear down)...
/work # [6necho in-shell-$((6*7))
in-shell-42
FATA[0018] exec failed with exit code 7                 
[warden] Tearing down environment...
shell n exit 0: 0
[warden] Dropping into shell (exit to tear down)...
/work # [6necho in-shell-$((6*7))
in-shell-42
[warden] Tearing down environment...
after shell: 0 containers, 0 warden networks
## interruptions
n INT running: 3 containers, 1 warden networks
n INT: exit 130; left: 0 containers, 0 warden networks
== clean-n-INT: exit 0 in 0s
Removed 1 resource(s).
after clean: 0 containers, 0 warden networks
n TERM running: 3 containers, 1 warden networks
n TERM: exit 1; left: 0 containers, 0 warden networks
== clean-n-TERM: exit 0 in 0s
Nothing to clean.
after clean: 0 containers, 0 warden networks
n KILL-driver running: 3 containers, 1 warden networks
n KILL-driver: exit 1; left: 0 containers, 0 warden networks
== clean-n-KILL-driver: exit 0 in 0s
Nothing to clean.
after clean: 0 containers, 0 warden networks
n KILL-warden running: 3 containers, 1 warden networks
n KILL-warden: exit 137; left: 0 containers, 0 warden networks
== clean-n-KILL-warden: exit 0 in 1s
Removed 1 resource(s).
after clean: 0 containers, 0 warden networks
## suite
== conformance: exit 0 in 185s
skip static: images by name (DRV-87): the driver lists no images
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: probes of a build's image (DRV-89, DRV-30, DRV-31): the driver lists no images
skip static: an image to come (DRV-91): the driver lists no images
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
guest linux: pass (skipped with --skip: shell)
ok 35
after the suite: 0 containers, 0 warden networks
### net before 15:38:47Z
lo0 inet: 13
real	0m0.041s
HTTP/2 200 
utun: 8 bridge: 1
### net after 15:46:13Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1
Fri Jan  1 15:46:13 UTC 2027
Fri Jan  1 15:46:43 UTC 2027
vm: Running
== vmstop: exit 0 in 2s
vm: Stopped
== v-doctor: exit 0 in 0s
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
vm: Stopped
== v-false: exit 1 in 0s
   [warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
     To fix: start its VM: finch vm start, or choose another of finch, podman and docker with --driver; warden doctor --driver finch checks it; a build starts it itself when [driver.finch] start_vm is true, and it is false in /Use
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   output directory EXISTS for v-false
vm: Stopped
== v-doctorfalse: exit 1 in 0s
[warden] driver finch: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
[warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
  To fix: start its VM: finch vm start, or choose another of finch, podman and docker with --driver; a build starts it itself when [driver.finch] start_vm is true, and it is false in ~/buildwarden-loop/.scratch/c-macos-f
exit 1
vm: Stopped
== v-unset: exit 0 in 20s
   [warden] driver: finch for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/v-unset)
[warden] finch's VM is stopped; starting it (finch vm start), as [driver.finch] start_vm is true (the default)
== inspect-v-unset: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
vm: Running
end: 0 containers, 0 warden networks
Fri Jan  1 15:47:06 UTC 2027
build-link 0 in 310s
   1 not run (finch
  16 pass
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
evidence: ~/buildwarden-loop/.scratch/c-macos-finch/rc/bl
containers 0, warden networks 0
```
