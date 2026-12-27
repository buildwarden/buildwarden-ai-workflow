# vz-one-file: macos-vz at driver-vz 5c9772cc8d92, cases 1 to 6 of the item's note

Session `macbook.attended-20261227T020402Z`, 2026-12-27 02:06 to 02:08Z, in the Claude desktop app over Remote Control, with
nobody at the Mac. Mac, Apple M5 Max, macOS 27.2.1; guest image `macos-0181f7e0b146845c`.
Worktree detached and clean at the pushed head, which had not moved: buildwarden-driver-vz
`5c9772cc8d92693d9d85c271d7fad043792c8d53` (PR 6). No sudo, no install, no privacy setting changed.
Builds were started from Terminal with `open -g -a Terminal`; no prompt had to be answered.

## Result: **not a pass: case 7 is left**, for Jeff to run under `sudo`

Cases 1 to 6 are each as the note says. Of AGENTS.md's list that is case 1 and case 13; its
cases 4 to 12, and case 2 with `dist/`'s own driver, were not run at this head: the round was
limited to the note's six. The step has no mark.

| Case of the note | Seen |
|---|---|
| 1 build | `make build`, `test-assets` (runs the embedded `warden-io`), `test` (6 packages ok, none cached) and `lint` (0 issues), each exit 0; the entitlement on the driver only; warden `CGO_ENABLED=0`; vz beside warden. The signed driver is 18,251,232 bytes |
| 2 the driver alone | no `go` on `PATH`: doctor `ok`; a build from the active image exit 0, 11 signatures valid; driver.json names that copy, its digest the binary's; the directory still holds one file. The image's own `warden-io` is 9b7b0482..., from an earlier prepare |
| 3 the embedded file | whole in the signed driver; SHA-256 6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6 |
| 4 `image prepare` without root | exit 1, `preparing a macOS base image needs root`, past the guest files |
| 5 a plain `go build` driver | doctor, a build and image prepare each refused with `built without its guest files` and the fix, unsigned and signed; no VM started |
| 6 the embedded `warden-io` in a guest | macOS allowed the attach and the copy with no prompt; the build from the clone exit 0, 11 signatures valid, and printed 6a514ea4..., the embedded file's digest. The clone is removed; the real image's files kept their sizes and times |

## Left: case 7

The two directories are kept, outside any source tree. In Terminal on this Mac:

```
sudo env PATH="$HOME/.cache/vz-one-file/driver:/usr/bin:/bin:/usr/sbin:/sbin" ~/.cache/vz-one-file/warden/warden image prepare --driver vz
```

Then a build as in case 2, without `sudo`, must print 6a514ea4.... If the head moves first, the
two copies are out of date.

```
Sun Dec 27 02:06:09 UTC 2026
## 1
== m-build: exit 0 in 3s; VMs seen 0
== m-test-assets: exit 0 in 0s; VMs seen 0
== m-test: exit 0 in 4s; VMs seen 0
== m-lint: exit 0 in 2s; VMs seen 0
   test ok 6 fail 0 cached 0
go test -tags guestfiles ./internal/vz/guestfiles
ok  	github.com/buildwarden/buildwarden-driver-vz/internal/vz/guestfiles	0.332s
0 issues.
-rwxr-xr-x@ 1 jeff  staff  5953010 Dec 26 18:06 ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/internal/vz/guestfiles/warden-io-darwin

~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist:
total 72360
-rwxr-xr-x@ 1 jeff  staff  18796274 Dec 26 18:06 warden
-rwxr-xr-x@ 1 jeff  staff  18251232 Dec 26 18:06 warden-driver-vz
driver entitlement 1, warden 0
	build	CGO_ENABLED=0
NAME            RUNS                                                                                                       FOUND
vz              ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/dist/warden-driver-vz  beside warden
## 2
go on PATH: none
== doctor: exit 0 in 1s; VMs seen 0
ok
== lone: exit 0 in 12s; VMs seen 2
9b7b0482af17b150eb9ed2380b3bc2c23e6e920ad1f741c0b93327e9c258c888  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/lone)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:8d9e062f1fd8  prepared by warden dev from 1 input(s)
    nvram    aux-storage  32.0 MB  sha256:24f2aa83611e  prepared by warden dev from 1 input(s)
    platform hardware-model  132 B  sha256:976e66740c64  prepared by warden dev from 1 input(s)
    platform machine-id  60 B  sha256:dc388cdbcd38  prepared by warden dev from 1 input(s)
✅ ENVIRONMENT  (2264 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/.cache/vz-one-file/driver/warden-driver-vz",
  "sha256": "3cc0651a7f5b1497f1ff45a98326d9331c4f4f2b95c695f6801b7accf92e6487",
  "found": "PATH",
  "shadowed": []
}
3cc0651a7f5b1497f1ff45a98326d9331c4f4f2b95c695f6801b7accf92e6487  ~/.cache/vz-one-file/driver/warden-driver-vz
6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/vz-one-file/internal/vz/guestfiles/warden-io-darwin
## 3
embedded whole: exit 0
## 4
== prepare: exit 1 in 0s; VMs seen 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver vz: preparing a macOS base image needs root (it installs root-owned system files into the image)
[warden] ERROR: preparing a macOS base image needs root (it installs root-owned system files into the image)
  To fix: sudo warden image prepare --driver vz
driver directory: warden-driver-vz
## 5
plain go build 0
-- unsigned: entitlement 0
== p-unsigned-doctor: exit 1 in 0s; VMs seen 0
== p-unsigned-build: exit 1 in 0s; VMs seen 0
== p-unsigned-prepare: exit 1 in 0s; VMs seen 0
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
plain/warden-driver-vz: replacing existing signature
codesign 0
-- signed: entitlement 1
== p-signed-doctor: exit 1 in 1s; VMs seen 0
== p-signed-build: exit 1 in 0s; VMs seen 0
== p-signed-prepare: exit 1 in 0s; VMs seen 0
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
   end: driver run 0; VMs 0; work dirs 
Sun Dec 27 02:06:33 UTC 2026
```

Case 6:

```
clone 0
attach 0
data volume: ~/.cache/vz-one-file/mnt/Data
-rwxr-xr-x@ 1 jeff  staff  8744194 Dec 17 20:28 ~/.cache/vz-one-file/mnt/Data/usr/local/bin/warden-io
9b7b0482af17b150eb9ed2380b3bc2c23e6e920ad1f741c0b93327e9c258c888  ~/.cache/vz-one-file/mnt/Data/usr/local/bin/warden-io
copy 0
6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6  ~/.cache/vz-one-file/mnt/Data/usr/local/bin/warden-io
-rwxr-xr-x@ 1 jeff  staff  5953010 Dec 26 18:07 ~/.cache/vz-one-file/mnt/Data/usr/local/bin/warden-io
detach /dev/disk4 0
Sun Dec 27 02:07:26 UTC 2026
== clone: exit 0 in 34s; VMs seen 2
6a514ea4c43aa53def9a38f75425d82b91d873cef89cd1c84dfaccb51f8289c6  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/clone)
   inspect exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:a2d1938b92b2  local
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
  "path": "~/.cache/vz-one-file/driver/warden-driver-vz",
   end: driver run 0; VMs 0; work dirs 
Sun Dec 27 02:08:00 UTC 2026
```

```
### net before 02:06:09Z
lo0 inet: 13
real	0m0.012s
HTTP/2 200 
utun: 6 bridge: 1
### net after 02:08:00Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
