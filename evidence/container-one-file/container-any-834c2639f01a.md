# container-one-file: validate/container-any at driver-container 834c2639f01a

Session `macbook.attended-20261227T020402Z`, 2026-12-27 02:08 to 02:20Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64; finch, its VM already running, its
configuration unchanged. Worktree detached and clean at the pushed head, which had not moved:
buildwarden-driver-container `834c2639f01addd2d1d7ce5d7551e215e02a9af8` (PR 10). No sudo, no install.

## Result: **fail**, by one message; every other case passes

**One-file case 3.** `dist/`'s driver copied alone is refused, with the fix, before the relay is
asked for, and nothing is made. But AGENTS.md has the refusal name `./cmd/warden-pause`, and it does not:

```
AGENTS.md, docs/guide.md, docs/how-it-works.md:
[warden] ERROR: holder image: building ./cmd/warden-pause from source: <driver> (version dev) is not inside a buildwarden-driver-container source tree
seen:
[warden] ERROR: <scratch>/cof.lbha/dev/warden-driver-container (version dev) is not inside a buildwarden-driver-container source tree
  To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use its dist/warden-driver-container
```

The driver's error does hold those words (`resolveSupportImages`, `goBuildLinux`). The kit's
`drivercmd.ErrorObject` finds the `FixableError` inside it and sends that one's own message, so
whatever wraps it is lost. The unit test checks `goBuildLinux`'s error and not what `warden`
prints. The trunk, 59367ac668be, loses its words the same way (its guide has `building
.../cmd/warden-io from source`): this change did not bring the fault, but it wrote the case and
the guide's text anew. Either the text follows what is printed, or the driver puts the words in
the `FixableError`'s own message.

## The cases

| Case | Seen |
|---|---|
| host | `driver list`: beside warden; doctor `ok` |
| relay 1, twice | exit 0; the first downloads relay 1.0.0-dev.1 and builds its image, the second neither; 18 signatures valid, HTTP, HTTPS and the artifact |
| relay 2 | the binary, then a directory with `relay_verify = "manifest"`: exit 0 both, 18 signatures valid |
| relay 3 | the guide's image builds and is used; a missing reference fails and tries nothing else; `alpine:3.20` `cannot be run`, with the fix; finch's own `run` of it exits 1 |
| relay 4 | `relay_image` with `relay_source`, and `"dev"`: refused, exit 1 in 0 s |
| one file 1 | the driver alone, helper images named, no `go` on `PATH`: list names the copy, doctor `ok`, a build exit 0, 18 signatures valid; one file still there; no helper image built |
| one file 2 | a junk `warden-io` beside it: exit 0, 18 signatures valid |
| one file 3 | **fails**, above |
| one file 4 | plain `go build`: doctor and a build refused with the message and fix; no container seen |
| interruptions | SIGINT exit 130, SIGTERM exit 1, driver killed exit 1, warden killed exit 137; after `warden clean`, no container or network left |
| the suite | `--driver-arg=--runtime=finch --base-image alpine:3.20 --skip shell`: exit 0, 177 s, 35 ok, `guest linux: pass` |

- One-file 1 and 2 first failed (`relay isolation failed: exit status 127`) by my script's
  mistake: it named the oldest helper images on the Mac, not this driver's. Run again with
  `warden-holder:8acfb574a95db000` and `warden-netns:79d0135912564fc4`, they pass.
- Each `warden clean` exits 1 for an older build's record, `lp86b2lk`, whose driver's worktree
  is gone from this Mac; it is not this change's.
- Not run: the comparison with buildwarden's copy, which this host's list does not name.
- The relay release's directory is its published manifest and the binary warden had downloaded,
  matched by the manifest's digest.

```
Sun Dec 27 02:08:00 UTC 2026
## host
== list: exit 0 in 1s
container    *  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-one-file/dist/warden-driver-container  beside warden
== doctor: exit 0 in 0s
ok
## relay cases
removed warden-relay-image:a34df0cc4221ccd5739d46d6da8d42c7c80a1b4d9a000892f28b9035758a5508
removed warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06
relay images 0
== c1-1: exit 0 in 9s
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
[warden] Building relay image: warden-relay-image:0ec92c665712c278cd5b9625d4a74981871f79e6cf9ab7b438e7c59585a4eb06
== inspect-c1-1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
relay 1.0.0-dev.1 started: mode container
== c1-2: exit 0 in 8s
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
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/container-one-file/dist/warden-driver-container",
  "sha256": "9bf6209623271283d7c6e3652b8cfddfa73b53e2c67d131dac2ab47cae0f4175",
  "found": "beside-warden",
  "shadowed": []
}
relay_linux_arm64 in the manifest: b675f35c59dcd5ba3f6b24564467c465a323c754ffb85e36aa5f93456ce98a52
total 15832
-rw-r--r--@ 1 jeff  staff     3795 Dec 26 18:06 relay-release.json
-rwxr-xr-x@ 1 jeff  staff  8099672 Dec 26 18:08 relay_linux_arm64
== imgbuild: exit 0 in 0s
== c2a: exit 0 in 8s
  SIGNATURES: ✅ All 18 signatures valid
== c2b: exit 0 in 8s
  SIGNATURES: ✅ All 18 signatures valid
== c3a: exit 0 in 9s
[warden] Using relay image: cof-relay:local
  SIGNATURES: ✅ All 18 signatures valid
== c3b: exit 1 in 1s
[warden] Pulling relay image: ghcr.io/buildwarden/crr-no-such-relay:v0
[warden] ERROR: the relay image: error pulling image ghcr.io/buildwarden/crr-no-such-relay:v0: exit status 1
  To fix: check that [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-container-any/cof/c3b.toml names an image the container runtime has or can pull
== c3c: exit 1 in 3s
[warden] ERROR: the relay (alpine:3.20) cannot be run: time="2026-12-26T18:08:48-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
  To fix: check that [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-container-any/cof/c3c.toml names a relay for this machine, or an image whose entry point is one
== c4a: exit 1 in 0s
[warden] ERROR: [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-container-any/cof/c4a.toml and [driver.container] relay_source in ~/buildwarden-loop/.scratch/c-container-any/cof/c4a.toml are both set: a named relay image is not taken from a release
  To fix: remove one of them; to keep relay_source for other drivers, set it under their own [driver.<name>] tables
== c4b: exit 1 in 0s
[warden] ERROR: [driver.container] relay_image in ~/buildwarden-loop/.scratch/c-container-any/cof/c4b.toml is "dev": the driver no longer builds a relay from source
  To fix: remove it to use the released relay, or set relay_source to a relay binary you built
finch run alpine:3.20 exit 1
time="2026-12-26T18:08:49-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
## one file
finch
warden
warden-holder:8acfb574a95db000 47 seconds ago linux/arm64
warden-holder:f80b911e2bd02c98 3 hours ago linux/arm64
warden-holder:ce197bf4edbbfc52 5 hours ago linux/arm64
warden-holder:a60dda31d0ad3e3f 2 days ago linux/arm64
holder warden-holder:13337e3ff6d3d82f netns warden-netns:2fd9f98271cc972e
named build 0
plain build 0
go there: none
== o1-list: exit 0 in 0s
container    *  <scratch>/cof.lbha/d/warden-driver-container  PATH
== o1-doctor: exit 0 in 1s
ok
== o1: exit 1 in 4s
== inspect-o1: exit 1 in 0s
  "path": "<scratch>/cof.lbha/d/warden-driver-container",
  "sha256": "563ac885b422943aa7535a6dd2404bc2065b16893e17ad6c40c5dd3683b2c6a2",
  "found": "PATH",
563ac885b422943aa7535a6dd2404bc2065b16893e17ad6c40c5dd3683b2c6a2  <scratch>/cof.lbha/d/warden-driver-container
driver directory: warden-driver-container
no helper image built
== o2: exit 1 in 4s
== inspect-o2: exit 1 in 0s
  "path": "<scratch>/cof.lbha/junk/warden-driver-container",
== o3: exit 1 in 1s
[warden] ERROR: <scratch>/cof.lbha/dev/warden-driver-container (version dev) is not inside a buildwarden-driver-container source tree
  To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use its dist/warden-driver-container
== o4-doctor: exit 1 in 0s
[warden] ERROR: this warden-driver-container was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-container, which embeds them
== o4: exit 1 in 0s
[warden] ERROR: this warden-driver-container was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-container, which embeds them
containers seen 0
## interruptions
INT: exit 130; left: 
== clean-INT: exit 1 in 1s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
TERM: exit 1; left: 
== clean-TERM: exit 1 in 1s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
KILL-driver: exit 1; left: 
== clean-KILL-driver: exit 1 in 1s
Nothing to clean.
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
KILL-warden: exit 137; left: 
== clean-KILL-warden: exit 1 in 1s
Removed 1 resource(s).
[warden] ERROR: cleaning up after dead builds: build lp86b2lk: the driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/build-link-container/dist/warden-driver-container that ran build lp86b2lk does not exist
after clean: 0 containers, 0 warden networks
## suite
== conformance: exit 0 in 177s
skip static: relay VM keys together (DRV-72): the driver lists neither key
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
guest linux: pass (skipped with --skip: shell)
ok 35
containers 0
copies in <scratch>/cof.lbha
### net before 02:08:00Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 02:13:00Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
Sun Dec 27 02:13:00 UTC 2026
```

One-file 1 and 2, run again:

```
build with warden-holder:8acfb574a95db000 and warden-netns:79d0135912564fc4: 0
go there: none
== r1-list: exit 0 in 1s
container    *  <scratch>/cof2.Dtm5/d/warden-driver-container  PATH
== r1-doctor: exit 0 in 0s
ok
== r1: exit 0 in 10s
== inspect-r1: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "<scratch>/cof2.Dtm5/d/warden-driver-container",
  "sha256": "95849ffa6c85b63d0886815c06ec9c960f37a8b388b14939375a81f0e0796ed1",
  "found": "PATH",
95849ffa6c85b63d0886815c06ec9c960f37a8b388b14939375a81f0e0796ed1  <scratch>/cof2.Dtm5/d/warden-driver-container
driver directory: warden-driver-container
== r2: exit 0 in 8s
== inspect-r2: exit 0 in 0s
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /hello.txt (6 bytes)
  SIGNATURES: ✅ All 18 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "<scratch>/cof2.Dtm5/junk/warden-driver-container",
no helper image built
containers 0
```
