# driver-statement: validate/macos-qemu at driver-qemu 2fd9e18015ca, buildwarden 67f43c75913b

Session `macbook.attended-20261226T210932Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing needed
Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end. Unprivileged, no install.

- buildwarden-driver-qemu `2fd9e18015ca3d862b07874db71f9623ae59def0` (PR 5), its kit pin the item's buildwarden head `67f43c75913b88577f657231869b2ff367099da0`

## Result: **pass**

The scope is the item's design, "Tests": `describe`'s output, the driver suite and one Linux
build. The rest of the driver's AGENTS.md list (interruptions, comparison, build link, relay
cases) was not run. `make test` and `make build` are in `macos-any-67f43c75913b.md`; `make assets`
exit 0.

| Case | Seen |
|---|---|
| describe | exit 0, below: host `darwin/arm64`, guests `vm:linux/arm64` then `vm:windows/arm64`, external `qemu-system-aarch64` and `qemu-img`, as the design's table; no `contract`, `guest_os` or `vm` |
| doctor, driver list | `ok`; the driver is beside warden |
| `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--guest linux"` | exit 0, 17 s, 35 ok, one of them the new `statement (DRV-36, DRV-37)`; `guest linux: pass`; skipped as not declared: ext, clean, shell, exited |
| Containerfile `FROM alpine:3.21`, a COPY and an HTTPS fetch | exit 0, 15 s; `inspect --verify-disks` exit 0, 13 signatures valid, all channels closed, the disk's digest ok; driver.json `beside-warden`; no QEMU process left |

`guest windows` was not selected: Windows guests are not natively validated.

```json
{"spec_version":[1],"name":"qemu","version":"dev","vendor":"buildwarden","bug_url":"https://github.com/buildwarden/buildwarden-driver-qemu/issues/new","host":"darwin/arm64","guests":["vm:linux/arm64","vm:windows/arm64"],"external":{"executables":["qemu-system-aarch64","qemu-img"],"instructions":"https://github.com/buildwarden/buildwarden-driver-qemu/blob/main/docs/installation.md"},"commands":["run","reap","doctor","image-prepare","image-list","image-verify"],"capabilities":{"shell":false,"keep":"stopped","exited":false,"containerfile":"translate","image_os":["linux","windows"],"default_image_os":"linux","relay_shapes":["linux-vm/v1"]},"flags":[{"name":"force","value":false,"commands":["image-prepare"],"usage":"re-acquire even if a valid cached copy exists"},{"name":"edition","value":true,"commands":["image-prepare"],"usage":"Windows edition / install.wim image name (windows)"},{"name":"virtio","value":true,"commands":["image-prepare"],"usage":"virtio-win driver ISO path or URL (windows)"},{"name":"arch","value":true,"commands":["image-prepare"],"usage":"guest arch: arm64 or amd64 (default host arch)"},{"name":"keep-vms","value":false,"commands":["image-prepare"],"usage":"leave the prepare VM and its disk for inspection"}],"keys":[{"key":"driver.image_refresh_after","type":"string","aliases":["vm.image_refresh_after"],"commands":["run"],"usage":"age at which a prepared Windows layer is refreshed in the background"},{"key":"driver.image_min_grace","type":"string","aliases":["vm.image_min_grace"],"commands":["run"],"usage":"least evaluation grace a prepared Windows layer must still have"},{"key":"driver.relay_source","type":"string","commands":["run","doctor"],"usage":"where the relay's release comes from, a path or an https URL (default https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/)"},{"key":"driver.relay_shapes","type":"array","commands":["run","doctor"],"usage":"what to take from the relay's release, in order (default [\"linux-vm/v1\"], the one entry this driver runs)"},{"key":"driver.relay_verify","type":"string","commands":["run","doctor"],"usage":"what to check of the relay's release: none (default), manifest or sha256:\u003chex\u003e"},{"key":"driver.relay_memory_mb","type":"integer","commands":["run","doctor"],"usage":"the relay VM's memory in MiB (default and least: what the relay's release states)"},{"key":"driver.relay_cpus","type":"integer","commands":["run","doctor"],"usage":"the relay VM's CPUs, 1 to 32 (default 4, or half this host's, rounded up, whichever is lower)"}],"ext":[]}
```

```
### net before 21:13:29Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 21:14:01Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
