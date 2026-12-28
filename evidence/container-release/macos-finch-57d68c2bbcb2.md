# container-release: validate/macos-finch at driver-container 57d68c2bbcb2

Session `macbook.attended-20261228T170936Z`, 2026-12-28 17:25 to 17:39Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, finch v1.19.0 (nerdctl v2.2.2). Worktree detached and clean at the pushed head `57d68c2bbcb27ab5067ff44caca850b5706efea5`
(PR 13); the old copy from buildwarden 66397fb5daac, the kit pin. The release's files are the artifact `release` of dry run
52340839162, whose head is this one. No sudo, no install, no setting changed.

## Result: **fail**

**"A release's file", case 4: the second build pulls the holder image again.** The case says that it pulls nothing. The build
passes, but its log shows `ghcr.io/buildwarden/holder@sha256:c0abf7ad...` resolved at the registry a second time, with the
image already in `finch images`.

The cause: `supportImage` (internal/container/images.go) skips the pull when `imageExists` finds the image, by `<runtime> image
inspect <name>@sha256:<digest>`. finch does not find an image by that name; it does by the digest alone:

```
finch image inspect ghcr.io/buildwarden/holder@sha256:c0abf7ad...          exit 1, no such image
finch image inspect ghcr.io/buildwarden/relay@sha256:a066f0eb...           exit 1, no such image (an older image, pulled by tag)
finch image inspect sha256:c0abf7ad...                                      exit 0, RepoDigests holds the name asked for
finch image inspect --mode=native ghcr.io/buildwarden/holder@sha256:c0ab... exit 0
```

So with a released driver on finch, every build asks ghcr.io for the helper images, and fails when it does not answer, though
they are on the machine. `imageExists` is the same on origin/program/componentization, where a development driver gives it a
tag, which finch finds: the item's release is what gives it a digest. docker and podman were not looked at; neither is here.

**The build link is not shown at this head.** `make build-link RUNTIME=finch` exited 2: 4 pass, 12 fail, `4-engine` not run. The
build log of every one of the 12 stops at the pull of alpine or redis, on Docker Hub's `429 Too Many
Requests`; its headers then said 100 pulls an hour for this address and 0 left. This is the machine's limit, spent by this
round, and says nothing of the item. It is to be run again. warden ends that failure with `This is a bug in the driver "finch"`,
which a rate limit is not.

Everything else passes:

| Case | Seen |
|---|---|
| list, which, doctor | finch, podman and docker beside warden; `which` picks finch, `first that fits`; doctor `ok` |
| no driver named | uses finch and says so; HTTP, HTTPS and an artifact in the ledger, 18 signatures valid; driver.json `finch`, `beside-warden` |
| a release's file 1 | the entries of finch, podman and docker for darwin-arm64: `ok`, `describe was run` |
| a release's file 2 | the static tier exits 0, 20 ok; the file runs with its ad-hoc signature |
| a release's file 3 | `0.0.0-dryrun` on PATH, doctor `ok`; the build fails as it pulls `holder@sha256:2fe6574c...` (404); no image built, no container or network left |
| a release's file 4 | not there before; the first build pulls it, passes, 18 valid; **the second passes and asks the registry again** |
| relay 1 to 4 | the first build downloads the relay and builds its image, the second neither; binary, directory and named image build; the four refusals as asked; `finch run` of alpine:3.20 exits 1 |
| one file 1 to 4 | as asked; no helper image built, no container seen for the plain `go build` driver |
| names 1 to 4 | as asked; `start_vm = false` stops the build with the error, doctor starts nothing, unset starts the VM and passes. finch is the only runtime here |
| input 1 to 4, shell | as asked, with the new driver and the old copy; exit codes 7 and 0 passed on |
| old copy 2 | a build of each at once and `clean` of each: both finish |
| SIGINT, SIGTERM, driver killed, warden killed | exit 130, 1, 1, 137, with both; no container or network left |
| `make driver-conformance RUNTIME=finch` | exit 0, 166 s, 35 ok, `guest linux: pass` |

`clean --driver container` exits 1 after it has cleaned, for a dead build's record (lp86b2lk) that was here before this item.
Not run: old copy 1 without `--runtime`.

```
Mon Dec 28 17:25:37 UTC 2026
== build: exit 0 in 0s
== warden: exit 0 in 0s
3586687eee73d9a79468933d6a0f7fe42b5ef32f6743e9de0bed3b186e6ae3ac  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden
c0ebf620aaaa9180e3a945f91166e81fbb0a8bf28fe19f131ecf622a70b3bbc2  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-docker
c0ebf620aaaa9180e3a945f91166e81fbb0a8bf28fe19f131ecf622a70b3bbc2  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch
c0ebf620aaaa9180e3a945f91166e81fbb0a8bf28fe19f131ecf622a70b3bbc2  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-podman
## host
== list: exit 0 in 0s
NAME           VERSION  RUNS                                                                                                                        FOUND
finch          dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch   beside warden
podman         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-podman  beside warden
docker         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-docker  beside warden
qemu           dev      (the old copy compiled into warden)                                                                                         linked
vz             -        -                                                                                                                           not found
hyperv         dev      (the old copy compiled into warden)                                                                                         linked
firecracker    dev      (the old copy compiled into warden)                                                                                         linked
container      -        -                                                                                                                           not found
warden driver install puts drivers in ~/Library/Application Support/warden/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
== which: exit 0 in 0s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
{"guest":"container:linux/arm64","guest_source":"--guest","driver":"finch","driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed"},{"name":"hyperv","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden","found":"linked","state":"passed-over","reason":"the copy linked into warden runs on windows/amd64, not darwin/arm64"},{"name":"firecracker","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden","found":"linked","sta
exit 0
== doctor: exit 0 in 0s
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
## relay cases
removed warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06 0
relay images 0; cache 0
== c1-1: exit 0 in 9s
== c1-2: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
   [warden] Building relay image: warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06
   warden: build SUCCEEDED (output: out/c1-1)
== inspect-c1-1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
relay 1.0.0-dev.1 started: mode container
   [warden] driver: finch for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/c1-2)
== inspect-c1-2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
relay 1.0.0-dev.1 started: mode container
{
  "name": "finch",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch",
  "sha256": "c0ebf620aaaa9180e3a945f91166e81fbb0a8bf28fe19f131ecf622a70b3bbc2",
  "found": "beside-warden",
  "shadowed": []
}
total 15832
-rw-r--r--@ 1 jeff  staff     3795 Dec 28 09:11 relay-release.json
-rwxr-xr-x@ 1 jeff  staff  8099672 Dec 28 09:25 relay_linux_arm64
== imgbuild: exit 0 in 0s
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
== c3a: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: ebi-relay:local
   warden: build SUCCEEDED (output: out/c3a)
  SIGNATURES: ✅ All 18 signatures valid
== c3b: exit 1 in 1s
   [warden] ERROR: the relay image: error pulling image ghcr.io/buildwarden/crr-no-such-relay:v0: exit status 1
     To fix: check that [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl/c3b.toml names an image the container runtime has or can pull
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
[warden] Pulling relay image: ghcr.io/buildwarden/crr-no-such-relay:v0
   output directory EXISTS for c3b
== c3c: exit 1 in 3s
   [warden] ERROR: the relay (alpine:3.20) cannot be run: time="2026-12-28T09:26:23-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
     To fix: check that [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl/c3c.toml names a relay for this machine, or an image whose entry point is one
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: alpine:3.20
   output directory EXISTS for c3c
== c4a: exit 1 in 0s
   [warden] ERROR: [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl/c4a.toml and [driver.finch] relay_source in ~/buildwarden-loop/.scratch/c-macos-finch/rl/c4a.toml are both set: a named relay image is not taken from a release
     To fix: remove one of them; to keep relay_source for other drivers, set it under their own [driver.<name>] tables
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   no output directory for c4a
== c4b: exit 1 in 0s
   [warden] ERROR: [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl/c4b.toml is "dev": the driver no longer builds a relay from source
     To fix: remove it to use the released relay, or set relay_source to a relay binary you built
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   no output directory for c4b
finch run alpine:3.20 exit 1
time="2026-12-28T09:26:25-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
after relay cases: 0 containers, 0 warden networks
## one file
holder warden-holder:dde7dcc2b70dc2ef netns warden-netns:79d0135912564fc4
warden-holder                dde7dcc2b70dc2ef                                                    83e97692d600    45 seconds ago    linux/arm64    2.146MB    1.215MB
warden-holder                df67d9e938035047                                                    b04ac672d28c    11 hours ago      linux/arm64    2.146MB    1.215MB
warden-holder                68a9276833cf0d48                                                    3e553db749f1    11 hours ago      linux/arm64    2.146MB    1.215MB
named build 0
plain build 0
go there: none
== o1-list: exit 0 in 0s
NAME           VERSION  RUNS                                                                            FOUND
finch          dev      $SCRATCH/rl-one/d/warden-driver-finch  PATH
podman         -        -                                                                               not found
docker         -        -                                                                               not found
qemu           dev      (the old copy compiled into warden)                                             linked
vz             -        -                                                                               not found
hyperv         dev      (the old copy compiled into warden)                                             linked
firecracker    dev      (the old copy compiled into warden)                                             linked
container      -        -                                                                               not found
warden driver install puts drivers in ~/Library/Application Support/warden/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
== o1-doctor: exit 0 in 0s
ok
== o1: exit 0 in 9s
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
  "path": "$SCRATCH/rl-one/d/warden-driver-finch",
  "sha256": "cd9264b8990098c3aaa52bf73075c01d65ff2ea65fc0f1020976634e0fa8e071",
  "found": "PATH",
cd9264b8990098c3aaa52bf73075c01d65ff2ea65fc0f1020976634e0fa8e071  $SCRATCH/rl-one/d/warden-driver-finch
driver directory: warden-driver-finch
no helper image built
== o2: exit 0 in 8s
== inspect-o2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "$SCRATCH/rl-one/junk/warden-driver-finch",
== o3: exit 1 in 0s
   [warden] ERROR: holder image: building ./cmd/warden-pause from source: $SCRATCH/rl-one/dev/warden-driver-finch (version dev) is not inside a buildwarden-driver-container source tree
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
total 182600
-rw-r--r--@ 1 jeff  wheel       566 Dec 28 09:12 registry-entry-docker-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Dec 28 09:12 registry-entry-docker-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 09:12 registry-entry-docker-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 09:12 registry-entry-docker-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       572 Dec 28 09:12 registry-entry-docker-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 09:12 registry-entry-finch-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 09:12 registry-entry-finch-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       562 Dec 28 09:12 registry-entry-finch-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       562 Dec 28 09:12 registry-entry-finch-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       570 Dec 28 09:12 registry-entry-finch-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Dec 28 09:12 registry-entry-podman-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Dec 28 09:12 registry-entry-podman-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 09:12 registry-entry-podman-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 09:12 registry-entry-podman-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       572 Dec 28 09:12 registry-entry-podman-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel    362133 Dec 28 09:12 third-party-licenses.txt
-rwxr-xr-x@ 1 jeff  wheel  19179488 Dec 28 09:12 warden-driver-container-darwin-amd64
-rwxr-xr-x@ 1 jeff  wheel  17924818 Dec 28 09:12 warden-driver-container-darwin-arm64
-rwxr-xr-x@ 1 jeff  wheel  18995317 Dec 28 09:12 warden-driver-container-linux-amd64
-rwxr-xr-x@ 1 jeff  wheel  17680653 Dec 28 09:12 warden-driver-container-linux-arm64
-rwxr-xr-x@ 1 jeff  wheel  19273216 Dec 28 09:12 warden-driver-container-windows-amd64.exe
a98673d712ee252815f937e97c4eb3bd95b7137b0527c6ea72d87e0a408a33fb  $SCRATCH/rl-release/warden-driver-container-darwin-arm64
CodeDirectory v=20400 size=139070 flags=0x20002(adhoc,linker-signed) hashes=4343+0 location=embedded
Signature=adhoc
com.apple.provenance
### 1
== r1-finch: exit 0 in 1s
$SCRATCH/rl-release/registry-entry-finch-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
== r1-podman: exit 0 in 0s
$SCRATCH/rl-release/registry-entry-podman-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
== r1-docker: exit 0 in 0s
$SCRATCH/rl-release/registry-entry-docker-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
### 2
== r2: exit 0 in 3s
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: ext with no request (DRV-34): ext is not listed
ok 20
### 3
== r3-list: exit 0 in 0s
NAME           VERSION       RUNS                                                                              FOUND
finch          0.0.0-dryrun  $SCRATCH/rl-one/rel/warden-driver-finch  PATH
== r3-doctor: exit 0 in 0s
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
== r3: exit 1 in 1s
   [warden] ERROR: driver "finch" ($SCRATCH/rl-one/rel/warden-driver-finch): holder image: pulling ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: exit status 1
     The driver's last output:
       [warden] Build ID: 29gzf0vg
       elapsed: 0.1 s                                                                                      total:   0.0 B (0.0 B/s)
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
elapsed: 0.1 s                                                                                      total:   0.0 B (0.0 B/s)
time="2026-12-28T09:26:47-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
elapsed: 0.2 s                                                                                      total:   0.0 B (0.0 B/s)
time="2026-12-28T09:26:48-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
time="2026-12-28T09:26:48-08:00" level=fatal msg="failed to resolve reference \"ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27\": ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: not found"
[warden] Tearing down environment...
[warden] driver finch: holder image: pulling ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: exit status 1
warden: build FAILED
[warden] ERROR: driver "finch" ($SCRATCH/rl-one/rel/warden-driver-finch): holder image: pulling ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: exit status 1
  The driver's last output:
    [warden] Build ID: 29gzf0vg
    elapsed: 0.1 s                                                                                      total:   0.0 B (0.0 B/s)
    time="2026-12-28T09:26:47-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
    elapsed: 0.2 s                                                                                      total:   0.0 B (0.0 B/s)
    time="2026-12-28T09:26:48-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
    time="2026-12-28T09:26:48-08:00" level=fatal msg="failed to resolve reference \"ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27\": ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: not found"
    [warden] Tearing down environment...
    [warden] driver finch: holder image: pulling ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: exit status 1

  This is a bug in the driver "finch" ($SCRATCH/rl-one/rel/warden-driver-finch) version 0.0.0-dryrun; report it at https://github.com/buildwarden/buildwarden-driver-container/issues/new

exit 1
5c5
< ebi-relay                    local                                                               sha256:285ca632a7d51ce50f2868ff53712eaf9777a5a8dec81c342fc5a60b9c8ad521    50 seconds ago        linux/arm64    8.106MB    2.842MB
---
> ebi-relay                    local                                                               sha256:285ca632a7d51ce50f2868ff53712eaf9777a5a8dec81c342fc5a60b9c8ad521    51 seconds ago        linux/arm64    8.106MB    2.842MB
after 3: 0 containers, 0 warden networks
### 4
published image there before: 0
ghcr.io/buildwarden/relay    v0.2.0                                                              sha256:a066f0eb145d023d821f051947584722c4c3d7b99f4c2e7ef298e738dff2b0ad    a066f0eb145d    5 weeks ago           linux/arm64    21.02MB    9.795MB
== r4-build: exit 0 in 1s
== r4-list: exit 0 in 0s
finch          0.0.0-native  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch   beside warden
== r4-1: exit 0 in 10s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/r4-1)
62:[warden] Pulling image: alpine:3.20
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
14:[warden] Pulling image: alpine:3.20
== inspect-r4-2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "version": "0.0.0-native",
  "sha256": "43a1962ea92de6ccf51927869c600171d2cd228caaea9a19b856b181ceb2179e",
ghcr.io/buildwarden/holder    <none>                                                              sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3    c0abf7ad061c    16 seconds ago        linux/arm64    1.384MB    569.5kB
ghcr.io/buildwarden/relay     v0.2.0                                                              sha256:a066f0eb145d023d821f051947584722c4c3d7b99f4c2e7ef298e738dff2b0ad    a066f0eb145d    5 weeks ago           linux/arm64    21.02MB    9.795MB
after 4: 0 containers, 0 warden networks
== r4-again: exit 0 in 0s
== r4-again-list: exit 0 in 1s
finch          dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch   beside warden
## names
== n1: exit 1 in 0s
   [warden] ERROR: driver "podman": podman is not on PATH
     To fix: see https://github.com/buildwarden/buildwarden-driver-container/blob/main/docs/guide.md#requirements
   exit 1
   no output directory for n1
== n2: exit 1 in 0s
   [warden] ERROR: driver defect: the driver "container" ($SCRATCH/rl-one/bad/warden-driver-container) exited 1 from describe
     The driver's last output:
       [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
         To fix: name it warden-driver-finch, warden-driver-podman or warden-driver-docker

       [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver defect: the driver "container" ($SCRATCH/rl-one/bad/warden-driver-container) exited 1 from describe
  The driver's last output:
    [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
      To fix: name it warden-driver-finch, warden-driver-podman or warden-driver-docker

  This is a bug in the driver "container" ($SCRATCH/rl-one/bad/warden-driver-container); report it to whoever provides it

exit 1
   no output directory for n2
== n2-doctor: exit 1 in 0s
   [warden] ERROR: driver defect: the driver "container" ($SCRATCH/rl-one/bad/warden-driver-container) exited 1 from describe
     The driver's last output:
       [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
         To fix: name it warden-driver-finch, warden-driver-podman or warden-driver-docker

       [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
== n3a: exit 1 in 0s
   [warden] ERROR: finch does not read the settings of the old container driver:
     WARDEN_CTR_CLI: unset it, and name the runtime as the driver, as --driver finch
     To fix: change each as its line says, or run the old copy with --driver container
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] ERROR: finch does not read the settings of the old container driver:
   no output directory for n3a
== n3b: exit 1 in 0s
   [warden] ERROR: finch does not read the settings of the old container driver:
     [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl/oldkey.toml: write it as [driver.finch] relay_image
     To fix: change each as its line says, or run the old copy with --driver container
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] ERROR: finch does not read the settings of the old container driver:
   no output directory for n3b
== n3c: exit 1 in 0s
   [warden] ERROR: unknown flag --runtime for driver "finch"
     To fix: name the runtime as the driver: --driver finch
   exit 1
     To fix: name the runtime as the driver: --driver finch
   no output directory for n3c
== n3d: exit 1 in 0s
   [warden] ERROR: [build.driver.container] in ~/buildwarden-loop/.scratch/c-macos-finch/rl/cases/projold/warden.toml is the input of the old container driver, and this build uses finch
     To fix: write it as [build.driver.finch], or as [build] for every driver
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   no output directory for n3d
after names: 0 containers, 0 warden networks
## input
### n: ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden build --guest container:linux --driver finch
== in-n-df: exit 0 in 8s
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
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch",
  "found": "beside-warden",
== in-n-si: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: script cases/si/build.sh in alpine:3.20 (--script, --image)
   script build ran in 3.20.10
   warden: build SUCCEEDED (output: out/in-n-si)
== in-n-proj: exit 0 in 8s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: Dockerfile ([build.driver.finch]; not used: [build])
   project Dockerfile ran
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-finch/rl/out/in-n-proj)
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
### o: ~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-release/dist/warden build --guest container:linux --driver container --runtime finch
== in-o-df: exit 0 in 8s
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Building relay from source...
   warden: build SUCCEEDED (output: out/in-o-df)
== inspect-in-o-df: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "name": "container",
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-release/dist/warden-driver-container",
  "found": "beside-warden",
== in-o-si: exit 0 in 6s
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: script cases/si/build.sh in alpine:3.20 (--script, --image)
   [warden] Building relay from source...
   script build ran in 3.20.10
   warden: build SUCCEEDED (output: out/in-o-si)
== in-o-proj: exit 0 in 6s
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: Dockerfile ([build.driver.container]; not used: [build])
   [warden] Building relay from source...
   project Dockerfile ran
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-finch/rl/out/in-o-proj)
== in-o-norelay: exit 1 in 1s
   [warden] ERROR: driver "container" (~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-release/dist/warden-driver-container): error pulling image localhost/ebi-no-such-relay:v0: exit status 1
     The driver's last output:
       [warden] Build ID: nxomn9gi
       [warden] Using relay image: localhost/ebi-no-such-relay:v0
       time="2026-12-28T09:28:03-08:00" level=info msg="fetch failed" error="failed to do request: Head \"http://localhost/v2/ebi-no-such-relay/manifests/v0\": dial tcp [::1]:80: connect: connection refused" host=localhost
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: localhost/ebi-no-such-relay:v0
       [warden] Using relay image: localhost/ebi-no-such-relay:v0
== in-o-unused: exit 0 in 6s
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile; not used: WARDEN_IMAGE)
   [warden] Building relay from source...
   warden: build SUCCEEDED (output: out/in-o-unused)
== in-o-sonly: exit 1 in 0s
   [warden] ERROR: cases/si/build.sh (--script) needs an image to run in container:linux/arm64
     To fix: name one with it, as --image alpine:3.21
   exit 1
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
== in-o-ionly: exit 1 in 0s
   [warden] ERROR: --image names an image, and --script names no script to run in it
     To fix: give --script too, or drop --image
   exit 1
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
== in-o-none: exit 1 in 0s
   [warden] ERROR: nothing names what to build in container:linux/arm64
     To fix: name a Containerfile with --dockerfile, WARDEN_DOCKERFILE, or dockerfile in [build], [build.guest.linux] or [build.driver.container] of warden.toml; or a script and its image, as --script build.sh --image alpine:3.21
   exit 1
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   no output directory for in-o-sonly
   no output directory for in-o-ionly
   no output directory for in-o-none
after input o: 0 containers, 0 warden networks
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
shell o exit 7: 7
[warden] Dropping into shell (exit to tear down)...
/work # [6necho in-shell-$((6*7))
in-shell-42
FATA[0020] exec failed with exit code 7
[warden] Tearing down environment...
shell o exit 0: 0
[warden] Dropping into shell (exit to tear down)...
/work # [6necho in-shell-$((6*7))
in-shell-42
[warden] Tearing down environment...
after shell: 0 containers, 0 warden networks
## old copy beside the new, clean of each
== list-old: exit 0 in 1s
NAME           VERSION  RUNS                                                                                                                        FOUND
finch          dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch   PATH
podman         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-podman  PATH
docker         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-docker  PATH
qemu           dev      (the old copy compiled into warden)                                                                                         linked
vz             dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-release/dist/warden-driver-vz                       beside warden
hyperv         dev      (the old copy compiled into warden)                                                                                         linked
firecracker    dev      (the old copy compiled into warden)                                                                                         linked
container      dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-release/dist/warden-driver-container                beside warden
                          the old container driver, used only when named: finch, podman and docker replace it
warden driver install puts drivers in ~/Library/Application Support/warden/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
both running: 6 containers, 2 warden networks
== two-clean-old: exit 1 in 0s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
  To fix: reap it with the driver's file named: warden clean --driver /path/to/warden-driver-container
exit 1
== two-clean-new: exit 0 in 0s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85730 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
exit 0
after both cleans: 6 containers, 2 warden networks
== two-old: exit 0 in 31s
== two-new: exit 0 in 32s
1
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/mid/Dockerfile (--dockerfile)
   [warden] Building relay from source...
   warden: build SUCCEEDED (output: out/two-old)
== inspect-two-old: exit 0 in 1s
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/mid/Dockerfile (--dockerfile)
   warden: build SUCCEEDED (output: out/two-new)
== inspect-two-new: exit 0 in 0s
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
after both: 0 containers, 0 warden networks
## interruptions
n INT running: 3 containers, 1 warden networks
n INT: exit 130; left: 0 containers, 0 warden networks
== clean-n-INT: exit 0 in 0s
Nothing to clean.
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
o INT running: 3 containers, 1 warden networks
o INT: exit 130; left: 0 containers, 0 warden networks
== clean-o-INT: exit 1 in 0s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
o TERM running: 3 containers, 1 warden networks
o TERM: exit 1; left: 0 containers, 0 warden networks
== clean-o-TERM: exit 1 in 1s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
o KILL-driver running: 3 containers, 1 warden networks
o KILL-driver: exit 1; left: 0 containers, 0 warden networks
== clean-o-KILL-driver: exit 1 in 0s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
o KILL-warden running: 3 containers, 1 warden networks
o KILL-warden: exit 137; left: 0 containers, 0 warden networks
== clean-o-KILL-warden: exit 1 in 1s
Removed 1 resource(s).
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
## suite
== conformance: exit 0 in 166s
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
guest linux: pass (skipped with --skip: shell)
ok 35
after the suite: 0 containers, 0 warden networks
### net before 17:25:36Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1
### net after 17:35:24Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1
Mon Dec 28 17:35:24 UTC 2026
Mon Dec 28 17:35:24 UTC 2026
vm: Running
== vmstop: exit 0 in 3s
vm: Stopped
== v-doctor: exit 0 in 0s
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
vm: Stopped
== v-false: exit 1 in 0s
   [warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
     To fix: start its VM: finch vm start, or choose another of finch, podman and docker with --driver; warden doctor --driver finch checks it; a build starts it itself when [driver.finch] start_vm is true, and it is false in ~/buildwarden-loop/.scratch/c-macos-finch/rl/nostart.toml
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   output directory EXISTS for v-false
vm: Stopped
== v-doctorfalse: exit 1 in 0s
[warden] driver finch: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
[warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
  To fix: start its VM: finch vm start, or choose another of finch, podman and docker with --driver; a build starts it itself when [driver.finch] start_vm is true, and it is false in ~/buildwarden-loop/.scratch/c-macos-finch/rl/nostart.toml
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
Mon Dec 28 17:35:47 UTC 2026
Mon Dec 28 17:35:47 UTC 2026
no container driver on PATH
build-link 2 in 226s
  12 fail
   1 not run (finch
   4 pass
2s nothing else answers, in shell mode : fail
3 nothing of an earlier build is visible : fail
4-network-ipv6 a broken build network refuses the build : fail
4-network-member a broken build network refuses the build : fail
4-build-namespace-rule a broken build namespace refuses the build : fail
4-build-namespace-ipv6 a broken build namespace refuses the build : fail
4-resolver-rules a broken build namespace refuses the build : fail
4-relay-namespace-rule a broken relay namespace refuses the build : fail
4-relay-namespace-hook-rule a broken relay namespace refuses the build : fail
4-relay-namespace-ipv6 a broken relay namespace refuses the build : fail
4-net-raw a broken build container refuses the build : fail
4-host-mount a broken build container refuses the build : fail
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
evidence: ~/buildwarden-loop/.scratch/c-macos-finch/rl/bl
make: *** [build-link] Error 1
containers 0, warden networks 0
Mon Dec 28 17:39:34 UTC 2026
```
