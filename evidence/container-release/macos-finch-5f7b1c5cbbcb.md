# container-release: validate/macos-finch at driver-container 5f7b1c5cbbcb

Session `macbook.attended-20261228T191359Z`, 2026-12-28 19:15 to 20:10Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, finch v1.19.0 (nerdctl v2.2.2). Worktree detached and clean at the pushed head `5f7b1c5cbbcb42102c17e677e17e03965d26789a`
(PR 13), which had not moved at the end; the old copy from buildwarden 66397fb5daac, the kit pin. The release's files are the
artifact `release` of dry run 52366897985, whose head is this one. No sudo, no install, no setting changed. This session also
built this head, after its own fail at 57d68c2bbcb2.

## Result: **pass**

The whole round again, nothing carried over.

**"A release's file", case 4, which failed at 57d68c2bbcb2.** `ghcr.io/buildwarden/holder@sha256:c0abf7ad...` was not on the
machine. The first build pulls it and passes; the second passes and its log names no helper image, so nothing of ghcr.io is
pulled. 18 signatures valid in each. (Each build still asks Docker Hub for its base image, as every build does.)

**A build with the helper image's registry out of reach.** ghcr.io itself was not blocked, as that would change the Mac or
finch's VM. The holder image was pulled by digest from a pass-through to ghcr.io on this machine, which was then stopped:

| Driver, with `HOLDER_IMAGE=192.168.5.2:5599/holder@sha256:c0abf7ad...` | Seen |
|---|---|
| 57d68c2bbcb2 | exit 1, `holder image: pulling 192.168.5.2:5599/holder@sha256:...: exit status 1` |
| this head | exit 0, 18 signatures valid, no pull of it in the log |

The network isolation image was the machine's own by tag, as in case 4: an earlier try with buildwarden's published
v0.7.0-dev.10 image got past the lookup of both and stopped later (`relay isolation failed: exit status 127`), as that old image
has no `nft`. finch's own answers, which the new test holds:

```
finch image inspect ghcr.io/buildwarden/holder@<digest>                            exit 1, no such image
finch image inspect --format '{{json .RepoDigests}}' <digest>                      ["ghcr.io/buildwarden/holder@<digest>"]
the same, with the image also tagged localhost/other-holder:x                      both names in the list
```

| Case | Seen |
|---|---|
| list, which, doctor | finch, podman and docker beside warden; `which` picks finch, `first that fits`; doctor `ok` |
| no driver named | uses finch and says so; HTTP, HTTPS and an artifact in the ledger, 18 signatures valid; driver.json `finch`, `beside-warden` |
| a release's file 1 | the entries of finch, podman and docker for darwin-arm64: `ok`, `describe was run` |
| a release's file 2 | the static tier exits 0, 20 ok; the file runs with its ad-hoc signature |
| a release's file 3 | `0.0.0-dryrun` on PATH, doctor `ok`; the build fails as it pulls the holder by digest (404); no image built, no container or network left |
| a release's file 4 | above |
| relay 1 to 4 | the first build downloads the relay and builds its image, the second neither; binary, directory and named image build; the four refusals as asked; `finch run` of alpine:3.20 exits 1 |
| one file 1 to 4 | as asked; no helper image built, no container seen for the plain `go build` driver |
| names 1 to 4 | as asked; `start_vm = false` stops the build with the error, doctor starts nothing, unset starts the VM and passes. finch is the only runtime here, so that no other is tried is not shown |
| input 1 to 4, shell | as asked, with the new driver and the old copy; exit codes 7 and 0 passed on |
| old copy 1, 2 | `--driver container` builds with and without `--runtime finch`; a build of each driver at once and `clean` of each: both finish |
| SIGINT, SIGTERM, driver killed, warden killed | exit 130, 1, 1, 137, with both; no container or network left |
| `make driver-conformance RUNTIME=finch`, `--base-image alpine:3.20 --skip shell` | exit 0, 35 ok, `guest linux: pass` |
| `make build-link RUNTIME=finch` | exit 0, 308 s: 16 pass, 0 fail; `4-engine` not run, as finch has no remote engine |

No log has a 429. Docker Hub still showed 100 of 100 pulls after the round, so the earlier evidence is wrong to say that the
round at 57d68c2bbcb2 spent the allowance: who did is not known, and it is counted for this network's address, which other
machines share.

`clean --driver container` exits 1 after it has cleaned, for a dead build's record (lp86b2lk) that was here before this item.

The proof with the registry stopped (the last two builds have the ghcr.io name):

```
make for before: exit 0
make for after: exit 0
make for afterghcr: exit 0
dist built again: exit 0
Mon Dec 28 19:16:55 UTC 2026
the registry: curl exit 7
== unreach-before: exit 1; log lines naming a helper image by digest: 7
[warden] ERROR: driver "finch" (~/buildwarden-loop/.scratch/c-macos-finch/fix/before/warden-driver-finch): holder image: pulling 192.168.5.2:5599/holder@sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3: exit status 1
  "path": "~/buildwarden-loop/.scratch/c-macos-finch/fix/before/warden-driver-finch",
== unreach-after: exit 0; log lines naming a helper image by digest: 0
warden: build SUCCEEDED (output: out/unreach-after)
  SIGNATURES: ✅ All 18 signatures valid
  "path": "~/buildwarden-loop/.scratch/c-macos-finch/fix/after/warden-driver-finch",
== ghcr-1: exit 0; log lines naming a helper image by digest: 0
warden: build SUCCEEDED (output: out/ghcr-1)
  SIGNATURES: ✅ All 18 signatures valid
  "path": "~/buildwarden-loop/.scratch/c-macos-finch/fix/afterghcr/warden-driver-finch",
== ghcr-2: exit 0; log lines naming a helper image by digest: 0
warden: build SUCCEEDED (output: out/ghcr-2)
  SIGNATURES: ✅ All 18 signatures valid
  "path": "~/buildwarden-loop/.scratch/c-macos-finch/fix/afterghcr/warden-driver-finch",
containers left: 0
Mon Dec 28 19:17:19 UTC 2026
```

The round:

```
Mon Dec 28 19:19:04 UTC 2026
no container driver on PATH
build-link 0 in 308s
   1 not run (finch
  16 pass
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
evidence: ~/buildwarden-loop/.scratch/c-macos-finch/rl2/bl
containers 0, warden networks 0
Mon Dec 28 19:24:12 UTC 2026
Mon Dec 28 20:00:04 UTC 2026
== build: exit 0 in 0s
== warden: exit 0 in 0s
a215feb5466641e735714f16cbf31f18bd4640ca548d767ddbf08a2b3697bf01  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/build-link-cases
shasum: ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/build-link-fault: Is a directory
27cb5b3364a8312d076f5009c44d0ff1e16c6bf9d65024ca6a13ba4f1d563f2e  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/driver-conformance
3586687eee73d9a79468933d6a0f7fe42b5ef32f6743e9de0bed3b186e6ae3ac  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden
986ab9402bb4982d8e630f9b239175ededa205901a4b1be3655982dcb37dcef6  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-docker
986ab9402bb4982d8e630f9b239175ededa205901a4b1be3655982dcb37dcef6  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch
986ab9402bb4982d8e630f9b239175ededa205901a4b1be3655982dcb37dcef6  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-podman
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
  "sha256": "986ab9402bb4982d8e630f9b239175ededa205901a4b1be3655982dcb37dcef6",
  "found": "beside-warden",
  "shadowed": []
}
total 15832
-rw-r--r--@ 1 jeff  staff     3795 Dec 28 11:19 relay-release.json
-rwxr-xr-x@ 1 jeff  staff  8099672 Dec 28 12:00 relay_linux_arm64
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
== c3a: exit 0 in 9s
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: ebi-relay:local
   warden: build SUCCEEDED (output: out/c3a)
  SIGNATURES: ✅ All 18 signatures valid
== c3b: exit 1 in 1s
   [warden] ERROR: the relay image: error pulling image ghcr.io/buildwarden/crr-no-such-relay:v0: exit status 1
     To fix: check that [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/c3b.toml names an image the container runtime has or can pull
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
[warden] Pulling relay image: ghcr.io/buildwarden/crr-no-such-relay:v0
   output directory EXISTS for c3b
== c3c: exit 1 in 3s
   [warden] ERROR: the relay (alpine:3.20) cannot be run: time="2026-12-28T12:00:51-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
     To fix: check that [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/c3c.toml names a relay for this machine, or an image whose entry point is one
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: alpine:3.20
   output directory EXISTS for c3c
== c4a: exit 1 in 0s
   [warden] ERROR: [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/c4a.toml and [driver.finch] relay_source in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/c4a.toml are both set: a named relay image is not taken from a release
     To fix: remove one of them; to keep relay_source for other drivers, set it under their own [driver.<name>] tables
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   no output directory for c4a
== c4b: exit 1 in 0s
   [warden] ERROR: [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/c4b.toml is "dev": the driver no longer builds a relay from source
     To fix: remove it to use the released relay, or set relay_source to a relay binary you built
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   no output directory for c4b
finch run alpine:3.20 exit 1
time="2026-12-28T12:00:53-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
after relay cases: 0 containers, 0 warden networks
## one file
holder warden-holder:4f3c2bbf3e7b0813 netns warden-netns:79d0135912564fc4
warden-holder                4f3c2bbf3e7b0813                                                    b6cca6ea4a51    3 hours ago       linux/arm64    2.146MB    1.215MB
warden-holder                dde7dcc2b70dc2ef                                                    83e97692d600    3 hours ago       linux/arm64    2.146MB    1.215MB
warden-holder                df67d9e938035047                                                    b04ac672d28c    14 hours ago      linux/arm64    2.146MB    1.215MB
named build 0
plain build 0
go there: none
== o1-list: exit 0 in 1s
NAME           VERSION  RUNS                                                                             FOUND
finch          dev      $SCRATCH/rl2-one/d/warden-driver-finch  PATH
podman         -        -                                                                                not found
docker         -        -                                                                                not found
qemu           dev      (the old copy compiled into warden)                                              linked
vz             -        -                                                                                not found
hyperv         dev      (the old copy compiled into warden)                                              linked
firecracker    dev      (the old copy compiled into warden)                                              linked
container      -        -                                                                                not found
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
  "path": "$SCRATCH/rl2-one/d/warden-driver-finch",
  "sha256": "5f3bd1dff12ccf0a0cf5058da79ef958cd5ab2700b6f613a74f410ec2dfe6e7a",
  "found": "PATH",
5f3bd1dff12ccf0a0cf5058da79ef958cd5ab2700b6f613a74f410ec2dfe6e7a  $SCRATCH/rl2-one/d/warden-driver-finch
driver directory: warden-driver-finch
no helper image built
== o2: exit 0 in 8s
== inspect-o2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "$SCRATCH/rl2-one/junk/warden-driver-finch",
== o3: exit 1 in 0s
   [warden] ERROR: holder image: building ./cmd/warden-pause from source: $SCRATCH/rl2-one/dev/warden-driver-finch (version dev) is not inside a buildwarden-driver-container source tree
     To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use a driver of its dist
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
== o4-doctor: exit 1 in 1s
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
total 182608
-rw-r--r--@ 1 jeff  wheel       566 Dec 28 11:25 registry-entry-docker-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Dec 28 11:25 registry-entry-docker-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 11:25 registry-entry-docker-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 11:25 registry-entry-docker-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       572 Dec 28 11:25 registry-entry-docker-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 11:25 registry-entry-finch-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 11:25 registry-entry-finch-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       562 Dec 28 11:25 registry-entry-finch-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       562 Dec 28 11:25 registry-entry-finch-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       570 Dec 28 11:25 registry-entry-finch-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Dec 28 11:25 registry-entry-podman-darwin-amd64.json
-rw-r--r--@ 1 jeff  wheel       566 Dec 28 11:25 registry-entry-podman-darwin-arm64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 11:25 registry-entry-podman-linux-amd64.json
-rw-r--r--@ 1 jeff  wheel       564 Dec 28 11:25 registry-entry-podman-linux-arm64.json
-rw-r--r--@ 1 jeff  wheel       572 Dec 28 11:25 registry-entry-podman-windows-amd64.json
-rw-r--r--@ 1 jeff  wheel    362133 Dec 28 11:25 third-party-licenses.txt
-rwxr-xr-x@ 1 jeff  wheel  19183616 Dec 28 11:25 warden-driver-container-darwin-amd64
-rwxr-xr-x@ 1 jeff  wheel  17924834 Dec 28 11:25 warden-driver-container-darwin-arm64
-rwxr-xr-x@ 1 jeff  wheel  18995440 Dec 28 11:25 warden-driver-container-linux-amd64
-rwxr-xr-x@ 1 jeff  wheel  17680984 Dec 28 11:25 warden-driver-container-linux-arm64
-rwxr-xr-x@ 1 jeff  wheel  19273728 Dec 28 11:25 warden-driver-container-windows-amd64.exe
a56818282b67b62338d0f2c23a7826bbc786bf51c4445e42528fd88a4506da40  $SCRATCH/rl2-release/warden-driver-container-darwin-arm64
CodeDirectory v=20400 size=139070 flags=0x20002(adhoc,linker-signed) hashes=4343+0 location=embedded
Signature=adhoc
com.apple.provenance
### 1
== r1-finch: exit 0 in 0s
$SCRATCH/rl2-release/registry-entry-finch-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
== r1-podman: exit 0 in 0s
$SCRATCH/rl2-release/registry-entry-podman-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
== r1-docker: exit 0 in 0s
$SCRATCH/rl2-release/registry-entry-docker-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
exit 0
### 2
== r2: exit 0 in 1s
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: ext with no request (DRV-34): ext is not listed
ok 20
### 3
== r3-list: exit 0 in 0s
NAME           VERSION       RUNS                                                                               FOUND
finch          0.0.0-dryrun  $SCRATCH/rl2-one/rel/warden-driver-finch  PATH
== r3-doctor: exit 0 in 0s
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
== r3: exit 1 in 0s
   [warden] ERROR: driver "finch" ($SCRATCH/rl2-one/rel/warden-driver-finch): holder image: pulling ghcr.io/buildwarden/holder@sha256:59feb5a91f5999d38823451c50d5c050a8e7f2d670e938ea89db34e657703b37: exit status 1
     The driver's last output:
       [warden] Build ID: eftwzwtr
       elapsed: 0.1 s                                                                                      total:   0.0 B (0.0 B/s)
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
elapsed: 0.1 s                                                                                      total:   0.0 B (0.0 B/s)
time="2026-12-28T12:01:15-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
elapsed: 0.2 s                                                                                      total:   0.0 B (0.0 B/s)
time="2026-12-28T12:01:15-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
time="2026-12-28T12:01:15-08:00" level=fatal msg="failed to resolve reference \"ghcr.io/buildwarden/holder@sha256:59feb5a91f5999d38823451c50d5c050a8e7f2d670e938ea89db34e657703b37\": ghcr.io/buildwarden/holder@sha256:59feb5a91f5999d38823451c50d5c050a8e7f2d670e938ea89db34e657703b37: not found"
[warden] Tearing down environment...
[warden] driver finch: holder image: pulling ghcr.io/buildwarden/holder@sha256:59feb5a91f5999d38823451c50d5c050a8e7f2d670e938ea89db34e657703b37: exit status 1
warden: build FAILED
[warden] ERROR: driver "finch" ($SCRATCH/rl2-one/rel/warden-driver-finch): holder image: pulling ghcr.io/buildwarden/holder@sha256:59feb5a91f5999d38823451c50d5c050a8e7f2d670e938ea89db34e657703b37: exit status 1
  The driver's last output:
    [warden] Build ID: eftwzwtr
    elapsed: 0.1 s                                                                                      total:   0.0 B (0.0 B/s)
    time="2026-12-28T12:01:15-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
    elapsed: 0.2 s                                                                                      total:   0.0 B (0.0 B/s)
    time="2026-12-28T12:01:15-08:00" level=info msg="fetch failed after status: 404 Not Found" host=ghcr.io
    time="2026-12-28T12:01:15-08:00" level=fatal msg="failed to resolve reference \"ghcr.io/buildwarden/holder@sha256:59feb5a91f5999d38823451c50d5c050a8e7f2d670e938ea89db34e657703b37\": ghcr.io/buildwarden/holder@sha256:59feb5a91f5999d38823451c50d5c050a8e7f2d670e938ea89db34e657703b37: not found"
    [warden] Tearing down environment...
    [warden] driver finch: holder image: pulling ghcr.io/buildwarden/holder@sha256:59feb5a91f5999d38823451c50d5c050a8e7f2d670e938ea89db34e657703b37: exit status 1

  This is a bug in the driver "finch" ($SCRATCH/rl2-one/rel/warden-driver-finch) version 0.0.0-dryrun; report it at https://github.com/buildwarden/buildwarden-driver-container/issues/new

exit 1
5c5
< ebi-relay                    local                                                               sha256:285ca632a7d51ce50f2868ff53712eaf9777a5a8dec81c342fc5a60b9c8ad521    51 seconds ago        linux/arm64    8.106MB    2.842MB
---
> ebi-relay                    local                                                               sha256:285ca632a7d51ce50f2868ff53712eaf9777a5a8dec81c342fc5a60b9c8ad521    52 seconds ago        linux/arm64    8.106MB    2.842MB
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
59:[warden] Pulling image: alpine:3.20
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
5:[warden] Pulling image: alpine:3.20
== inspect-r4-2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "version": "0.0.0-native",
  "sha256": "c6384b7b9793df5b386c9fd3004bcca3df959b983d7d3713b692caa3d1179685",
ghcr.io/buildwarden/holder    <none>                                                              sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3    c0abf7ad061c    15 seconds ago        linux/arm64    1.384MB    569.5kB
ghcr.io/buildwarden/relay     v0.2.0                                                              sha256:a066f0eb145d023d821f051947584722c4c3d7b99f4c2e7ef298e738dff2b0ad    a066f0eb145d    5 weeks ago           linux/arm64    21.02MB    9.795MB
after 4: 0 containers, 0 warden networks
== r4-again: exit 0 in 1s
== r4-again-list: exit 0 in 0s
finch          dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-release/dist/warden-driver-finch   beside warden
## names
== n1: exit 1 in 0s
   [warden] ERROR: driver "podman": podman is not on PATH
     To fix: see https://github.com/buildwarden/buildwarden-driver-container/blob/main/docs/guide.md#requirements
   exit 1
   no output directory for n1
== n2: exit 1 in 0s
   [warden] ERROR: driver defect: the driver "container" ($SCRATCH/rl2-one/bad/warden-driver-container) exited 1 from describe
     The driver's last output:
       [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
         To fix: name it warden-driver-finch, warden-driver-podman or warden-driver-docker

       [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver defect: the driver "container" ($SCRATCH/rl2-one/bad/warden-driver-container) exited 1 from describe
  The driver's last output:
    [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
      To fix: name it warden-driver-finch, warden-driver-podman or warden-driver-docker

  This is a bug in the driver "container" ($SCRATCH/rl2-one/bad/warden-driver-container); report it to whoever provides it

exit 1
   no output directory for n2
== n2-doctor: exit 1 in 0s
   [warden] ERROR: driver defect: the driver "container" ($SCRATCH/rl2-one/bad/warden-driver-container) exited 1 from describe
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
     [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/oldkey.toml: write it as [driver.finch] relay_image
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
   [warden] ERROR: [build.driver.container] in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/cases/projold/warden.toml is the input of the old container driver, and this build uses finch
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
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-finch/rl2/out/in-n-proj)
== in-n-norelay: exit 1 in 0s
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
== in-o-df: exit 0 in 6s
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
== in-o-si: exit 0 in 7s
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
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-finch/rl2/out/in-o-proj)
== in-o-norelay: exit 1 in 0s
   [warden] ERROR: driver "container" (~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-release/dist/warden-driver-container): error pulling image localhost/ebi-no-such-relay:v0: exit status 1
     The driver's last output:
       [warden] Build ID: h2dbkfpm
       [warden] Using relay image: localhost/ebi-no-such-relay:v0
       time="2026-12-28T12:02:29-08:00" level=info msg="fetch failed" error="failed to do request: Head \"http://localhost/v2/ebi-no-such-relay/manifests/v0\": dial tcp [::1]:80: connect: connection refused" host=localhost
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
== list-old: exit 0 in 0s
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
== two-old: exit 0 in 32s
== two-new: exit 0 in 33s
1
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/mid/Dockerfile (--dockerfile)
   [warden] Building relay from source...
   warden: build SUCCEEDED (output: out/two-old)
== inspect-two-old: exit 0 in 0s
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
== clean-n-TERM: exit 0 in 1s
Nothing to clean.
after clean: 0 containers, 0 warden networks
n KILL-driver running: 3 containers, 1 warden networks
n KILL-driver: exit 1; left: 0 containers, 0 warden networks
== clean-n-KILL-driver: exit 0 in 1s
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
== conformance: exit 0 in 169s
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
guest linux: pass (skipped with --skip: shell)
ok 35
after the suite: 0 containers, 0 warden networks
### net before 20:00:04Z
lo0 inet: 13
real	0m0.018s
HTTP/2 200 
utun: 8 bridge: 1
### net after 20:09:59Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1
Mon Dec 28 20:09:59 UTC 2026
== old1: exit 0 in 7s
   [warden] driver: container for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Building relay from source...
   warden: build SUCCEEDED (output: out/old1)
== inspect-old1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
after old copy 1: 0 containers, 0 warden networks
Mon Dec 28 20:10:06 UTC 2026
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
     To fix: start its VM: finch vm start, or choose another of finch, podman and docker with --driver; warden doctor --driver finch checks it; a build starts it itself when [driver.finch] start_vm is true, and it is false in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/nostart.toml
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   output directory EXISTS for v-false
vm: Stopped
== v-doctorfalse: exit 1 in 0s
[warden] driver finch: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
[warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
  To fix: start its VM: finch vm start, or choose another of finch, podman and docker with --driver; a build starts it itself when [driver.finch] start_vm is true, and it is false in ~/buildwarden-loop/.scratch/c-macos-finch/rl2/nostart.toml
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
Mon Dec 28 20:10:30 UTC 2026
```
