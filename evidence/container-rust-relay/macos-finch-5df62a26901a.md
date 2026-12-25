# container-rust-relay: validate/macos-finch at buildwarden-driver-container 5df62a26901a

Session `macbook.attended-20261224T203222Z` (attended; Jeff away), 2026-12-24 20:33 to 20:52Z, in the
Claude desktop app over Remote Control, after the f3 fix. Mac, Apple M5 Max,
macOS 27.2.1, finch v1.19.0 with its VM running. Heads detached and clean:
buildwarden-driver-container `5df62a26901a4164dcc43bdeacbf82c15212c0af`,
buildwarden `b02d34eddc14`; the frozen copy at the kit pin `84a205622f79`.
Unprivileged, no install. Same case files as the round at `950434127184`
(`macos-finch-950434127184.md`), all run again here.

## Result: **pass**, in three parts at the same heads

| Part | When (UTC) | Session | Outcome |
|---|---|---|---|
| relay cases 1 to 4, driver cases, frozen copy | 2026-12-24 20:33 to 20:52 | `macbook.attended-20261224T203222Z` | pass |
| `make driver-conformance`, base image from mirror.gcr.io | 2026-12-24 20:54 to 20:57 | `macbook.attended-20261224T205406Z` | pass |
| `make build-link`, as documented | 2026-12-25 03:00 to 03:06 | `macbook.attended-20261224T205406Z` | pass |

Both suites also ran in the first part and failed there on Docker Hub's rate
limit; that run is described next, and the two passing runs are at the end.
The heads were checked again before the last part and had not moved.

## The first part's suites: refused by Docker Hub, step given back then

Every case passed, f3's among them, but `make driver-conformance` and `make
build-link` failed for a reason outside the change and the machine: Docker
Hub refused this Mac's anonymous pulls of `alpine:3.20` with `429 Too Many
Requests` (30 times in their logs). `finch pull alpine:3.20` alone then
failed the same way. Conformance (exit 2, 127 s): 29 cases ok, 5 lifecycle
cases (kill, diagnostics, two at once, clean, exited) failed at `error
pulling image alpine:3.20`. build-link (exit 2, 632 s): every case failed on
the pulls but `doctor`, `4-engine` not run. Both passed in the round before,
before the limit. A rate limit is not a fail of the change, so the step goes
back to be run when Docker Hub allows; signing in to Docker Hub is Jeff's.

## What passed

- Relay case 1 as AGENTS.md now says it: no `relay` folder in the cache, no
  `warden-relay-image` image (both removed at the end of the round before).
  First build downloaded relay 0.1.0-dev.2 and built
  `warden-relay-image:a34df0cc...`; the second printed neither. Both: inspect
  exit 0, 18 signatures valid, GET http and https://example.com/, the artifact;
  relay.log names 0.1.0-dev.2; driver.json `beside-warden`.
- Case 2: `relay_source` as the binary, then the release directory with
  `relay_verify = "manifest"`: exit 0, inspect valid.
- Case 3: the guide's Containerfile image builds and is used; the missing
  reference fails with its fix and tries nothing else; and `alpine:3.20`
  now gives, exit 1 (f3 fixed):

```
[warden] ERROR: the relay (alpine:3.20) cannot be run: time="2026-12-24T12:36:02-08:00" level=fatal msg="failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"--mode=container\": executable file not found in $PATH"
  To fix: check that [driver.container] relay_image in /Users/jeff/buildwarden-loop/.scratch/c-macos-finch/crr2/c3c.toml names a relay for this machine, or an image whose entry point is one
```

  finch's own `run` of alpine:3.20 with the relay's arguments still exits 1.
- Case 4: both refusals, from build and doctor, exit 1, nothing created.
- Driver cases, the item's and the frozen copy's alike: driver list, doctor,
  shell under expect (exit 0 gives 0, exit 3 gives 3), runtime by flag, env
  and config, `dokcer` and `docker` refused, finch's VM stopped with
  start_finch_vm false (refused with the fix) and true (started, built).
  Interruptions: SIGINT 130, SIGTERM 1, driver killed 1, warden killed 137,
  nothing left after any. `warden clean` still exits 1 only for the old
  record `lp86b2lk`.

## Network state

```
### net before 20:33:13Z
lo0 inet: 13
real	0m0.021s
HTTP/2 200 
utun: 6 bridge: 1
### net after 20:51:42Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```

## driver-conformance, 2026-12-24 20:54 to 20:57Z (session `macbook.attended-20261224T205406Z`)

The step was claimed again to finish this round at the same heads, not to
repeat it; what passed above stands. The documented command was run with one
change, named here: `--base-image mirror.gcr.io/library/alpine:3.20` in
place of `alpine:3.20`, Google's mirror of the same Docker Hub image, as
Docker Hub still answered 429. Finch's own configuration was not changed (no
registry mirror set). `finch pull mirror.gcr.io/library/alpine:3.20` exit 0.

```
make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=finch --base-image mirror.gcr.io/library/alpine:3.20 --skip shell"   # exit 0, 170 s
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: relay shapes (DRV-71)
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
ok   static: config file and key refused (DRV-C6, DRV-C7, DRV-68)
ok   static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C7)
ok   static: a listed key in another letter case (DRV-C12, DRV-C7)
ok   static: reap with its config file gone (DRV-C10)
ok   static: probes (DRV-30, DRV-31)
ok   static: guests (DRV-84, DRV-30, DRV-31)
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
ok   lifecycle[linux]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[linux]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[linux]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[linux]: inputs (DRV-45)
ok   lifecycle[linux]: failure (DRV-45)
ok   lifecycle[linux]: stop (DRV-24, DRV-49)
ok   lifecycle[linux]: end of input (DRV-50, DRV-51)
ok   lifecycle[linux]: orphaned (DRV-51)
ok   lifecycle[linux]: kill (DRV-24, DRV-61, DRV-C10)
ok   lifecycle[linux]: reap (DRV-24)
ok   lifecycle[linux]: diagnostics (DRV-45)
ok   lifecycle[linux]: two at once (DRV-45)
ok   lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58)
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
ok   lifecycle[linux]: exited (DRV-48)
ok   lifecycle[linux]: doctor (DRV-25)
guest linux: pass (skipped with --skip: shell)
```

34 ok, no FAIL, no 429. `make build-link` had still to run: its base image is
docker.io's, so it waited for Docker Hub's limit to reset.

## build-link, 2026-12-25 03:00:59 to 03:06:16Z (session `macbook.attended-20261224T205406Z`)

Run once, as documented, pulling from Docker Hub, with no registry mirror in
finch. Docker Hub refused nothing.

```
make build-link RUNTIME=finch BUILD_LINK_OUT=<scratch>   # exit 0, 317 s
runtime finch on darwin/arm64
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

`4-engine` cannot run on finch by its nature (AGENTS.md, Makefile). No
container or warden network was left.

```
### net before 03:00:58Z
lo0 inet: 13
real	0m0.017s
HTTP/2 200 
utun: 6 bridge: 1
### net after 03:06:16Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
```
