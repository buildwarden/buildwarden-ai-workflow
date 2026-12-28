# container-micro-drivers: validate/macos-finch at driver-container d171420c1d6d, buildwarden 66397fb5daac

Session `macbook.attended-20261228T061317Z`, 2026-12-28 06:13 to 06:31Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac,
Apple M5 Max, macOS 27.2.1, finch v1.19.0. Worktrees detached and clean at the pushed heads, which had not moved at the
end: buildwarden-driver-container PR 12, whose kit pin is buildwarden PR 221's head. No sudo, no install, no setting changed.

## Result: **pass**

| Case | Seen |
|---|---|
| list, which, doctor | finch, podman and docker beside warden; `which` picks finch, `first that fits`; doctor `ok` |
| no driver named | `driver: finch for container:linux/arm64 (driver: first that fits; ...)`; HTTP, HTTPS and an artifact in the ledger, 18 signatures valid; driver.json `finch`, `beside-warden` |
| relay 1 to 4 | the first build downloads the relay and builds its image, the second neither; binary, directory with `manifest` and named image build; the missing image, `alpine:3.20`, both keys and `dev` fail with the errors asked for; `finch run` of alpine:3.20 exits 1 |
| one file 1 to 4 | as asked; no helper image built, no container seen for the plain `go build` driver |
| names 1 to 3 | `--driver podman`, not installed here, refused with the guide's link; the file as warden-driver-container refused, naming the three; `WARDEN_CTR_CLI`, `[driver.container] relay_image`, `--runtime` and `[build.driver.container]` refused with what to write; no output directory for any |
| names 4, and finch's VM stopped | `start_vm = false`: exit 1 with the error, VM still stopped; doctor `ok` and starts nothing; unset: the build says so, starts the VM and passes. finch is the only runtime here, so that no other is tried is not shown. The VM held no container when it was stopped, and is running again |
| input 1 to 4 | as asked, with the new driver and with the old copy |
| shell | under `script`, exit codes 7 and 0 passed on, with both |
| old copy 1, 2 | `--driver container --runtime finch` builds; a build of each at once, and `clean` of each driver while both ran: both finish, exit 0, ledgers valid |
| SIGINT, SIGTERM, driver killed, warden killed | exit 130, 1, 1, 137, with both; no container or network left 3 s later |
| `make driver-conformance RUNTIME=finch`, `--base-image alpine:3.20 --skip shell` | exit 0, 173 s, 35 ok, `guest linux: pass` |
| `make build-link RUNTIME=finch` | exit 0, 305 s: 16 pass, 0 fail; `4-engine` not run, as finch has no remote engine |

Two things that failed and are not the item's:

- The first `make build-link` exited 2 after 1 s, before any case: the session's script had put `dist/` on `PATH`, which the
  program refuses. Run again without it, whole; that run is the one above.
- `clean --driver container` exits 1 each time, after it has cleaned: this Mac has a record of a dead build, lp86b2lk, from
  the build-link-container round, whose driver file is gone. The record was there before this item and is left.

Old copy 1 without its `--runtime` was run after the rest: exit 0, `driver: container`, build SUCCEEDED.

```
Mon Dec 28 06:15:25 UTC 2026
## host
== list: exit 0 in 1s
NAME           VERSION  RUNS                                                                                                                              FOUND
finch          dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden-driver-finch   beside warden
podman         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden-driver-podman  beside warden
docker         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden-driver-docker  beside warden
qemu           dev      (the old copy compiled into warden)                                                                                               linked
vz             -        -                                                                                                                                 not found
hyperv         dev      (the old copy compiled into warden)                                                                                               linked
firecracker    dev      (the old copy compiled into warden)                                                                                               linked
container      -        -                                                                                                                                 not found
warden driver install puts drivers in ~/Library/Application Support/warden/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
== which: exit 0 in 0s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
{"guest":"container:linux/arm64","guest_source":"--guest","driver":"finch","driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed"},{"name":"hyperv","path":"~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden","found":"linked","state":"passed-over","reason":"the copy linked into warden runs on windows/a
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
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden-driver-finch",
  "sha256": "3929ad7100d1e7adcaecab4761125deeeec7edf2bf44353609a3244664f7efcb",
  "found": "beside-warden",
  "shadowed": []
}
total 15832
-rw-r--r--@ 1 jeff  staff     3795 Dec 27 22:13 relay-release.json
-rwxr-xr-x@ 1 jeff  staff  8099672 Dec 27 22:15 relay_linux_arm64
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
     To fix: check that [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/c3b.toml names an image the container runtime has or can pull
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
[warden] Pulling relay image: ghcr.io/buildwarden/crr-no-such-relay:v0
   output directory EXISTS for c3b
== c3c: exit 1 in 4s
   [warden] ERROR: the relay (alpine:3.20) cannot be run: time="2026-12-27T22:16:13-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
     To fix: check that [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/c3c.toml names a relay for this machine, or an image whose entry point is one
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: alpine:3.20
   output directory EXISTS for c3c
== c4a: exit 1 in 0s
   [warden] ERROR: [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/c4a.toml and [driver.finch] relay_source in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/c4a.toml are both set: a named relay image is not taken from a release
     To fix: remove one of them; to keep relay_source for other drivers, set it under their own [driver.<name>] tables
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   no output directory for c4a
== c4b: exit 1 in 0s
   [warden] ERROR: [driver.finch] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/c4b.toml is "dev": the driver no longer builds a relay from source
     To fix: remove it to use the released relay, or set relay_source to a relay binary you built
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   no output directory for c4b
finch run alpine:3.20 exit 1
time="2026-12-27T22:16:14-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
after relay cases: 0 containers, 0 warden networks
## one file
holder warden-holder:68a9276833cf0d48 netns warden-netns:79d0135912564fc4
warden-holder                68a9276833cf0d48                                                    3e553db749f1    47 seconds ago    linux/arm64    2.146MB    1.215MB
warden-holder                3c69bba9b9608046                                                    d8b2273b9bb0    10 hours ago      linux/arm64    2.146MB    1.215MB
warden-holder                e535162b973743ee                                                    97a53bb67b62    10 hours ago      linux/arm64    2.146MB    1.215MB
named build 0
plain build 0
go there: none
== o1-list: exit 0 in 0s
NAME           VERSION  RUNS                                                                             FOUND
finch          dev      /private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/d/warden-driver-finch  PATH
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
  "path": "/private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/d/warden-driver-finch",
  "sha256": "3ff717dc9298748e48f0f96226f57c8de014a1925b33d9fe69e0cca973a7d6b4",
  "found": "PATH",
3ff717dc9298748e48f0f96226f57c8de014a1925b33d9fe69e0cca973a7d6b4  /private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/d/warden-driver-finch
driver directory: warden-driver-finch
no helper image built
== o2: exit 0 in 8s
== inspect-o2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "/private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/junk/warden-driver-finch",
== o3: exit 1 in 0s
   [warden] ERROR: holder image: building ./cmd/warden-pause from source: /private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/dev/warden-driver-finch (version dev) is not inside a buildwarden-driver-container source tree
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
## names
== n1: exit 1 in 0s
   [warden] ERROR: driver "podman": podman is not on PATH
     To fix: see https://github.com/buildwarden/buildwarden-driver-container/blob/main/docs/guide.md#requirements
   exit 1
   no output directory for n1
== n2: exit 1 in 0s
   [warden] ERROR: driver defect: the driver "container" (/private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/bad/warden-driver-container) exited 1 from describe
     The driver's last output:
       [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
         To fix: name it warden-driver-finch, warden-driver-podman or warden-driver-docker
   
       [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver defect: the driver "container" (/private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/bad/warden-driver-container) exited 1 from describe
  The driver's last output:
    [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
      To fix: name it warden-driver-finch, warden-driver-podman or warden-driver-docker

  This is a bug in the driver "container" (/private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/bad/warden-driver-container); report it to whoever provides it

exit 1
   no output directory for n2
== n2-doctor: exit 1 in 0s
   [warden] ERROR: driver defect: the driver "container" (/private/tmp/claude-501/s/502874315209/scratchpad/cmd-one/bad/warden-driver-container) exited 1 from describe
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
     [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/oldkey.toml: write it as [driver.finch] relay_image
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
   [warden] ERROR: [build.driver.container] in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/cases/projold/warden.toml is the input of the old container driver, and this build uses finch
     To fix: write it as [build.driver.finch], or as [build] for every driver
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   no output directory for n3d
after names: 0 containers, 0 warden networks
## input
### n: ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden build --guest container:linux --driver finch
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
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden-driver-finch",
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
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-finch/cmd/out/in-n-proj)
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
### o: ~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-micro-drivers/dist/warden build --guest container:linux --driver container --runtime finch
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
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-micro-drivers/dist/warden-driver-container",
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
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-finch/cmd/out/in-o-proj)
== in-o-norelay: exit 1 in 1s
   [warden] ERROR: driver "container" (~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-micro-drivers/dist/warden-driver-container): error pulling image localhost/ebi-no-such-relay:v0: exit status 1
     The driver's last output:
       [warden] Build ID: 8adm1bg1
       [warden] Using relay image: localhost/ebi-no-such-relay:v0
       time="2026-12-27T22:17:29-08:00" level=info msg="fetch failed" error="failed to do request: Head \"http://localhost/v2/ebi-no-such-relay/manifests/v0\": dial tcp [::1]:80: connect: connection refused" host=localhost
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
/work # echo in-shell-$((6*7))
in-shell-42
FATA[0018] exec failed with exit code 7                 
[warden] Tearing down environment...
shell n exit 0: 0
[warden] Dropping into shell (exit to tear down)...
/work # echo in-shell-$((6*7))
in-shell-42
[warden] Tearing down environment...
shell o exit 7: 7
[warden] Dropping into shell (exit to tear down)...
/work # echo in-shell-$((6*7))
in-shell-42
FATA[0020] exec failed with exit code 7                 
[warden] Tearing down environment...
shell o exit 0: 0
[warden] Dropping into shell (exit to tear down)...
/work # echo in-shell-$((6*7))
in-shell-42
[warden] Tearing down environment...
after shell: 0 containers, 0 warden networks
## old copy beside the new, clean of each
== list-old: exit 0 in 0s
NAME           VERSION  RUNS                                                                                                                              FOUND
finch          dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden-driver-finch   PATH
podman         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden-driver-podman  PATH
docker         dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-micro-drivers/dist/warden-driver-docker  PATH
qemu           dev      (the old copy compiled into warden)                                                                                               linked
vz             dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-micro-drivers/dist/warden-driver-vz                       beside warden
hyperv         dev      (the old copy compiled into warden)                                                                                               linked
firecracker    dev      (the old copy compiled into warden)                                                                                               linked
container      dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden/container-micro-drivers/dist/warden-driver-container                beside warden
                          the old container driver, used only when named: finch, podman and docker replace it
warden driver install puts drivers in ~/Library/Application Support/warden/drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0
both running: 6 containers, 2 warden networks
== two-clean-old: exit 1 in 1s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
  To fix: reap it with the driver's file named: warden clean --driver /path/to/warden-driver-container
exit 1
== two-clean-new: exit 0 in 0s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85718 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
exit 0
after both cleans: 6 containers, 2 warden networks
== two-old: exit 0 in 31s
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
== clean-o-INT: exit 1 in 1s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
o TERM running: 3 containers, 1 warden networks
o TERM: exit 1; left: 0 containers, 0 warden networks
== clean-o-TERM: exit 1 in 0s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
o KILL-driver running: 3 containers, 1 warden networks
o KILL-driver: exit 1; left: 0 containers, 0 warden networks
== clean-o-KILL-driver: exit 1 in 1s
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
== conformance: exit 0 in 173s
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
guest linux: pass (skipped with --skip: shell)
ok 35
after the suite: 0 containers, 0 warden networks
## build link
== build-link: exit 2 in 1s
make: *** [build-link] Error 2
exit 2
after build link: 0 containers, 0 warden networks
### net before 06:15:25Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1
### net after 06:25:03Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 8 bridge: 1
Mon Dec 28 06:25:03 UTC 2026
```

finch's VM stopped:

```
Mon Dec 28 06:25:15 UTC 2026
vm: Running
== vmstop: exit 0 in 2s
vm: Stopped
== v-doctor: exit 0 in 1s
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
vm: Stopped
== v-false: exit 1 in 0s
   [warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
     To fix: start its VM: finch vm start, or choose another of finch, podman and docker with --driver; warden doctor --driver finch checks it; a build starts it itself when [driver.finch] start_vm is true, and it is false in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/nostart.toml
   exit 1
   [warden] driver: finch for container:linux/arm64 (driver: --driver; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   output directory EXISTS for v-false
vm: Stopped
== v-doctorfalse: exit 1 in 0s
[warden] driver finch: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
[warden] ERROR: container runtime finch is installed but its VM is not running (`finch vm status`: Stopped)
  To fix: start its VM: finch vm start, or choose another of finch, podman and docker with --driver; a build starts it itself when [driver.finch] start_vm is true, and it is false in ~/buildwarden-loop/.scratch/c-macos-finch/cmd/nostart.toml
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
Mon Dec 28 06:25:38 UTC 2026
```

The build link's second run:

```
Mon Dec 28 06:25:49 UTC 2026
no container driver on PATH
build-link 0 in 305s
   1 not run (finch
  16 pass
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
evidence: ~/buildwarden-loop/.scratch/c-macos-finch/cmd/bl
containers 0, warden networks 0
Mon Dec 28 06:30:54 UTC 2026
doctor warden doctor reports each part : pass
1 the relay answers, in build mode : pass
1s the relay answers, in shell mode : pass
2 nothing else answers, in build mode : pass
2s nothing else answers, in shell mode : pass
3 nothing of an earlier build is visible : pass
4-network-ipv6 a broken build network refuses the build : pass
4-network-member a broken build network refuses the build : pass
4-build-namespace-rule a broken build namespace refuses the build : pass
4-build-namespace-ipv6 a broken build namespace refuses the build : pass
4-resolver-rules a broken build namespace refuses the build : pass
4-relay-namespace-rule a broken relay namespace refuses the build : pass
4-relay-namespace-hook-rule a broken relay namespace refuses the build : pass
4-relay-namespace-ipv6 a broken relay namespace refuses the build : pass
4-net-raw a broken build container refuses the build : pass
4-host-mount a broken build container refuses the build : pass
4-engine a remote engine refuses the build : not run (finch has no remote engine; expected with finch)
```
