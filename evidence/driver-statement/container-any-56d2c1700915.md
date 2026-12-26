# driver-statement: validate/container-any at driver-container 56d2c1700915, buildwarden 67f43c75913b

Session `macbook.attended-20261226T210932Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing needed
Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end. Unprivileged, no install.

- buildwarden-driver-container `56d2c17009151de95cf167afb312796946666e27` (PR 8), its kit pin the item's buildwarden head `67f43c75913b88577f657231869b2ff367099da0`

Runtime: finch, its VM already running, its configuration unchanged.

## Result: **pass**

The scope is the item's design, "Tests": `describe`'s output, the driver suite and one Linux
build. The rest of the driver's AGENTS.md list (interruptions, relay cases, runtime selection)
was not run. `make test` and `make build` are in `macos-any-67f43c75913b.md`.

| Case | Seen |
|---|---|
| describe | exit 0, below: host `darwin/arm64`, guests `container:linux/arm64`, no `external`, as the design's table; no `contract`, `guest_os` or `vm` |
| doctor, driver list | `ok`; the driver is beside warden |
| `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=finch --base-image alpine:3.20 --skip shell"` | exit 0, 177 s, 35 ok, one of them the new `statement (DRV-36, DRV-37)`; `guest linux: pass`; Docker Hub refused nothing; also skipped as not declared: the relay VM keys, ext, keep |
| Containerfile `FROM alpine:3.21`, a COPY and an HTTPS fetch | exit 0, 9 s; `inspect` exit 0, 13 signatures valid, all channels closed; driver.json `beside-warden`, its digest the binary's; relay 0.1.0-dev.2, the driver's default; no container left |

`--skip shell` is the driver's own instruction for this host.

```json
{"spec_version":[1],"name":"container","version":"dev","vendor":"buildwarden","bug_url":"https://github.com/buildwarden/buildwarden-driver-container/issues/new","host":"darwin/arm64","guests":["container:linux/arm64"],"commands":["run","reap","doctor","clean","attach"],"capabilities":{"shell":true,"keep":"none","exited":true,"containerfile":"translate","reserved_ranges":["100.64.87.0/24"],"relay_shapes":["binary:linux/native"]},"flags":[{"name":"runtime","value":true,"commands":["run","doctor","clean"],"usage":"container runtime (finch, podman, docker)"}],"keys":[{"key":"driver.container.cli","type":"string","aliases":["runtime.cli"],"commands":["run","reap","doctor","clean","attach"],"usage":"container runtime (finch, podman, docker)"},{"key":"driver.container.relay_image","type":"string","aliases":["runtime.relay_image"],"commands":["run","doctor"],"usage":"image whose entry point is the relay, in place of a relay from relay_source"},{"key":"driver.relay_source","type":"string","commands":["run","doctor"],"usage":"where the relay's release comes from, a path or an https URL (default https://github.com/buildwarden/buildwarden-relay/releases/download/v0.1.0-dev.2/)"},{"key":"driver.relay_shapes","type":"array","commands":["run","doctor"],"usage":"what to take from the relay's release, in order (default [\"binary:linux/native\"], the one entry this driver runs)"},{"key":"driver.relay_verify","type":"string","commands":["run","doctor"],"usage":"what to check of the relay's release: none (default), manifest or sha256:\u003chex\u003e"},{"key":"driver.container.start_finch_vm","type":"boolean","commands":["run","doctor"],"usage":"start a stopped finch VM for a build (default true)"}],"ext":[]}
```

```
### net before 21:14:18Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after-suite 21:17:16Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 6 bridge: 1
### net after 21:17:34Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
