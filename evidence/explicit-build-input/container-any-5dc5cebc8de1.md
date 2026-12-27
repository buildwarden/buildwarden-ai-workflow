# explicit-build-input: validate/container-any at driver-container 5dc5cebc8de1

Session `macbook.attended-20261227T203409Z`, 2026-12-27 20:39 to 20:51Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end: buildwarden `22f95f5b8d33fe2429e4bcf396938223f26db017` (PR 219),
buildwarden-driver-container `5dc5cebc8de1c2d094326bfceeabb015c90a1b60` (PR 11), buildwarden-driver-qemu
`230d77fbd265f14b5116c4dd3843ee05c6054583` (PR 8). Both drivers pin that buildwarden head. No sudo, no install.
Runtime: finch, its VM running.

## Result: pass

Every `container-any` case of AGENTS.md and of the design's "Tests":

- **Host**: `driver list` shows the driver beside warden; `doctor` ends `ok`, below.
- **The input's cases**, with the driver from its own repository and again with the old copy:
  `--dockerfile`; `--script` with `--image` and no Containerfile there; the design's project, whose
  `Dockerfile` is built with `not used: [build]`; `WARDEN_RELAY_IMAGE` naming no image fails at the
  relay (the old copy's message names no variable, only the image); `WARDEN_IMAGE` with
  `--dockerfile` says `not used: WARDEN_IMAGE` and the default relay runs. A script alone, an image
  alone and nothing named are refused, exit 1, with no output directory.
- **The relay's cases** 1 to 4 and **the one-file cases**: as AGENTS.md has them.
- **Interruptions**: SIGINT 130, SIGTERM 1, driver killed 1, warden killed 137; no container or
  network is left after `clean`.
- **Suite**: `make driver-conformance` with finch and `--skip shell`: exit 0, 35 ok.
- **`make build-link`** with finch: exit 0, 313 s; every case passes but `4-engine`, which finch does
  not have.

Not run: the interruptions with the old copy.

Two results that are this Mac's or the session's, not the change's:

- The round's `doctor --runtime finch` exited 1: it named no driver, and `warden` then checks the
  Mac's own guest, `vm:darwin/arm64`. With `--driver container` it is `ok`, second block below.
- `warden clean` exits 1 on this Mac for the record of build lp86b2lk, whose driver file is long
  gone; it was so before this change. It still removes what is there.

```
Sun Dec 27 20:39:29 UTC 2026
## host
== list: exit 0 in 0s
container      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/explicit-build-input/dist/warden-driver-container  beside warden
== doctor: exit 1 in 1s
## relay cases
## input
### n: ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/explicit-build-input/dist/warden
== in-n-df: exit 0 in 9s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
   warden: build SUCCEEDED (output: out/in-n-df)
== in-n-dfi: exit 0 in 0s
  SIGNATURES: ✅ All 18 signatures valid
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/explicit-build-input/dist/warden-driver-container",
  "found": "beside-warden",
== in-n-si: exit 0 in 8s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: script cases/si/build.sh in alpine:3.20 (--script, --image)
   script build ran in 3.20.10
   warden: build SUCCEEDED (output: out/in-n-si)
== in-n-proj: exit 0 in 9s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: Dockerfile ([build.driver.container]; not used: [build])
   project Dockerfile ran
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-container-any/ebi/out/in-n-proj)
== in-n-norelay: exit 1 in 1s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   warden: build FAILED
   [warden] ERROR: the relay image: error pulling image localhost/ebi-no-such-relay:v0: exit status 1
     To fix: check that WARDEN_RELAY_IMAGE names an image the container runtime has or can pull
== in-n-unused: exit 0 in 8s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile; not used: WARDEN_IMAGE)
   warden: build SUCCEEDED (output: out/in-n-unused)
relay 1.0.0-dev.1 started: mode container
== in-n-sonly: exit 1 in 0s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] ERROR: cases/si/build.sh (--script) needs an image to run in container:linux/arm64
     To fix: name one with it, as --image alpine:3.21
== in-n-ionly: exit 1 in 0s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] ERROR: --image names an image, and --script names no script to run in it
     To fix: give --script too, or drop --image
== in-n-none: exit 1 in 0s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] ERROR: nothing names what to build in container:linux/arm64
     To fix: name a Containerfile with --dockerfile, WARDEN_DOCKERFILE, or dockerfile in [build], [build.guest.linux] or [build.driver.container] of warden.toml; or a script and its image, as --script build.sh --image alpine:3.21
   no output directory for sonly
   no output directory for ionly
   no output directory for none
   containers left 0
### o: ~/buildwarden-loop/.scratch/buildwarden/buildwarden/explicit-build-input/dist/warden
== in-o-df: exit 0 in 8s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Building relay from source...
   warden: build SUCCEEDED (output: out/in-o-df)
== in-o-dfi: exit 0 in 0s
  SIGNATURES: ✅ All 18 signatures valid
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden/explicit-build-input/dist/warden-driver-container",
  "found": "beside-warden",
== in-o-si: exit 0 in 6s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: script cases/si/build.sh in alpine:3.20 (--script, --image)
   [warden] Building relay from source...
   script build ran in 3.20.10
   warden: build SUCCEEDED (output: out/in-o-si)
== in-o-proj: exit 0 in 6s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: Dockerfile ([build.driver.container]; not used: [build])
   [warden] Building relay from source...
   project Dockerfile ran
   warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-container-any/ebi/out/in-o-proj)
== in-o-norelay: exit 1 in 1s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile)
   [warden] Using relay image: localhost/ebi-no-such-relay:v0
   warden: build FAILED
   [warden] ERROR: driver "container" (~/buildwarden-loop/.scratch/buildwarden/buildwarden/explicit-build-input/dist/warden-driver-container): error pulling image localhost/ebi-no-such-relay:v0: exit status 1
       [warden] Using relay image: localhost/ebi-no-such-relay:v0
== in-o-unused: exit 0 in 6s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] input: cases/c1/Dockerfile (--dockerfile; not used: WARDEN_IMAGE)
   [warden] Building relay from source...
   warden: build SUCCEEDED (output: out/in-o-unused)
== in-o-sonly: exit 1 in 0s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] ERROR: cases/si/build.sh (--script) needs an image to run in container:linux/arm64
     To fix: name one with it, as --image alpine:3.21
== in-o-ionly: exit 1 in 0s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] ERROR: --image names an image, and --script names no script to run in it
     To fix: give --script too, or drop --image
== in-o-none: exit 1 in 0s
   [warden] driver: container for container:linux/arm64 (driver: first that fits; guest: --guest)
   [warden] ERROR: nothing names what to build in container:linux/arm64
     To fix: name a Containerfile with --dockerfile, WARDEN_DOCKERFILE, or dockerfile in [build], [build.guest.linux] or [build.driver.container] of warden.toml; or a script and its image, as --script build.sh --image alpine:3.21
   no output directory for sonly
   no output directory for ionly
   no output directory for none
   containers left 0
## relay image removal
removed warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06
relay images 0
== c1-1: exit 0 in 8s
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
[warden] Building relay image: warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06
== inspect-c1-1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
relay 1.0.0-dev.1 started: mode container
== c1-2: exit 0 in 9s
== inspect-c1-2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
relay 1.0.0-dev.1 started: mode container
{
  "name": "container",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/explicit-build-input/dist/warden-driver-container",
  "sha256": "9533f839d30faea75bcbe1d0998524fa77f25f8a947fa0422b35895e5a3f7f2a",
  "found": "beside-warden",
  "shadowed": []
}
relay_linux_arm64 in the manifest: b675f35c59dcd5ba3f6b24564467c465a323c754ffb85e36aa5f93456ce98a52
total 15832
-rw-r--r--@ 1 jeff  staff     3795 Dec 27 12:37 relay-release.json
-rwxr-xr-x@ 1 jeff  staff  8099672 Dec 27 12:40 relay_linux_arm64
== imgbuild: exit 0 in 0s
== c2a: exit 0 in 8s
  SIGNATURES: ✅ All 18 signatures valid
== c2b: exit 0 in 8s
  SIGNATURES: ✅ All 18 signatures valid
== c3a: exit 0 in 9s
[warden] Using relay image: ebi-relay:local
  SIGNATURES: ✅ All 18 signatures valid
== c3b: exit 1 in 1s
[warden] Pulling relay image: ghcr.io/buildwarden/crr-no-such-relay:v0
[warden] ERROR: the relay image: error pulling image ghcr.io/buildwarden/crr-no-such-relay:v0: exit status 1
  To fix: check that [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-container-any/ebi/c3b.toml names an image the container runtime has or can pull
== c3c: exit 1 in 3s
[warden] ERROR: the relay (alpine:3.20) cannot be run: time="2026-12-27T12:41:19-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
  To fix: check that [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-container-any/ebi/c3c.toml names a relay for this machine, or an image whose entry point is one
== c4a: exit 1 in 0s
[warden] ERROR: [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-container-any/ebi/c4a.toml and [driver.container] relay_source in ~/buildwarden-loop/.scratch/c-container-any/ebi/c4a.toml are both set: a named relay image is not taken from a release
  To fix: remove one of them; to keep relay_source for other drivers, set it under their own [driver.<name>] tables
== c4b: exit 1 in 0s
[warden] ERROR: [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-container-any/ebi/c4b.toml is "dev": the driver no longer builds a relay from source
  To fix: remove it to use the released relay, or set relay_source to a relay binary you built
finch run alpine:3.20 exit 1
time="2026-12-27T12:41:20-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
## one file
finch
warden
warden-holder:3c69bba9b9608046 About a minute ago
warden-holder:e535162b973743ee About a minute ago
warden-holder:8acfb574a95db000 19 hours ago linux/arm64
warden-holder:f80b911e2bd02c98 22 hours ago linux/arm64
holder warden-holder:3c69bba9b9608046 netns warden-netns:79d0135912564fc4
named build 0
plain build 0
go there: none
== o1-list: exit 0 in 0s
container      <scratch>/ctr.iuy5/d/warden-driver-container  PATH
== o1-doctor: exit 1 in 0s
== o1: exit 0 in 9s
== inspect-o1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "<scratch>/ctr.iuy5/d/warden-driver-container",
  "sha256": "ca37b91077cf670cba8d2c03edeccea306ded7954a82a56d678ff35286c4aa02",
  "found": "PATH",
ca37b91077cf670cba8d2c03edeccea306ded7954a82a56d678ff35286c4aa02  <scratch>/ctr.iuy5/d/warden-driver-container
driver directory: warden-driver-container
no helper image built
== o2: exit 0 in 8s
== inspect-o2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "<scratch>/ctr.iuy5/junk/warden-driver-container",
== o3: exit 1 in 1s
[warden] driver container: holder image: building ./cmd/warden-pause from source: <scratch>/ctr.iuy5/dev/warden-driver-container (version dev) is not inside a buildwarden-driver-container source tree
[warden] ERROR: holder image: building ./cmd/warden-pause from source: <scratch>/ctr.iuy5/dev/warden-driver-container (version dev) is not inside a buildwarden-driver-container source tree
  To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use its dist/warden-driver-container
== o4-doctor: exit 1 in 0s
[warden] ERROR: no driver fits vm:darwin/arm64 (this machine's own):
  vz: not installed
== o4: exit 1 in 0s
[warden] ERROR: this warden-driver-container was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-container, which embeds them
containers seen 0
## interruptions
INT: exit 130; left: 
== clean-INT: exit 1 in 0s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
TERM: exit 1; left: 
== clean-TERM: exit 1 in 0s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
KILL-driver: exit 1; left: 
== clean-KILL-driver: exit 1 in 0s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
KILL-warden: exit 137; left: 
== clean-KILL-warden: exit 1 in 1s
Removed 1 resource(s).
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
## suite
== conformance: exit 0 in 175s
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
guest linux: pass (skipped with --skip: shell)
ok 35
## build link
build-link 0 in 313s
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
containers 0
copies in <scratch>/ctr.iuy5
### net before 20:39:29Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 20:50:49Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
Sun Dec 27 20:50:50 UTC 2026
```

`doctor` with the driver named:

```
Sun Dec 27 20:51:18 UTC 2026
== own: warden doctor --driver container --runtime finch
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
container runtime: finch
build link: engine: sound (finch on this machine)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
== old: warden doctor --driver container --runtime finch
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
container runtime: finch
ok
exit 0
== one file, d first on PATH
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
container runtime: finch
build link: engine: sound (finch on this machine)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0
== one file, plain first on PATH
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
[warden] driver container: this warden-driver-container was built without its guest files
[warden] ERROR: this warden-driver-container was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-container, which embeds them
exit 1
```
