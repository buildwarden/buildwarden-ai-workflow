# k2-vz-binary: macos-vz at 829dcf93cd26

Machine macbook (Apple silicon, macOS 27.2, Go 1.26.5), attended session
macbook.attended-20261210T221846Z, 2026-12-10, Jeff at the Mac. buildwarden/buildwarden
feat/k2-vz-binary at 829dcf93cd262813ab300f3ffcd8e55c80e160ef (PR 181), worktree
`.scratch/buildwarden/buildwarden/k2-vz-binary`, clean. Trunk for comparison:
origin/program/componentization at 480069a287922c760d3c7f17e5a5018a4edf2841, worktree
`.scratch/buildwarden/buildwarden/k2-vz-binary-trunk`. `make build` in each, exit 0: the item
signs `warden-driver-vz` ("Signed warden-driver-vz with virtualization entitlement (identity:
-)"), the trunk signs `warden`. No `warden` or `warden-driver-vz` on PATH: `warden driver list`
shows vz at `<item>/dist/warden-driver-vz`, found `beside warden`. `$SP` below is the session's
scratch directory; the build project is a `build.sh` that runs `sw_vers`, `curl
https://example.com/` and `warden-io post`.

## Case 1: unknown 1, the entitlement - holds

| Command | Exit | Seen |
|---|---|---|
| `go version -m dist/warden` | 0 | `build CGO_ENABLED=0` |
| `go version -m dist/warden-driver-vz` | 0 | `build CGO_ENABLED=1` |
| `codesign -d --entitlements - dist/warden` | 0 | `Executable=...` only: no entitlements |
| `codesign -d --entitlements - dist/warden-driver-vz` | 0 | `[Key] com.apple.security.virtualization` `[Bool] true` |
| `dist/warden build --driver vz --script $SP/proj/build.sh -o $SP/out-item $SP/proj` | 0 | guest `ProductVersion: 27.2.1` `BuildVersion: 26B131`, `artifact stored: out.txt (9 bytes)`, `warden: build SUCCEEDED` |
| trunk `dist/warden build` (same arguments, `-o $SP/out-trunk`) | 0 | `warden: build SUCCEEDED` |
| `dist/warden inspect $SP/out-item` | 0 | `LEDGER ... ✅`, `ENVIRONMENT vm-disk-chain/v1 payload verified`, `vz macos/arm64`, 4 layers `prepared by warden dev`, `SIGNATURES: ✅ All 14 signatures valid`, `COMPLETENESS: ✅ All channels closed` |

Compared with the trunk build: `environment.json` identical (json.tool diff empty); `warden
inspect --color never` output identical (each binary on its own output, both exit 0);
`build-output.log` and `artifacts/out.txt` identical. `driver.json` differs in exactly three
fields: `path` (trunk `.../dist/warden`, item `.../dist/warden-driver-vz`), `sha256`, and `found`
(`linked` -> `beside-warden`).

Restore. Jeff moved the image cache aside in his terminal (`mv ~/.cache/warden/images
~/.cache/warden/images.k2-aside`; the session's own move was refused by its permission
classifier), then ran, typing his password himself:

`sudo ./dist/warden image prepare --driver vz 2>&1 | tee prepare.log` -> exit 0:

```
Latest macOS IPSW: https://updates.cdn-apple.com/2026FallFCS/c202a724-db7e-4d56-917b-110aa0226507/UniversalMac_27.2.1_26B131_Restore.ipsw
Downloading IPSW...
Restoring macOS from IPSW (this takes 10-20 minutes)...
Running first boot (macOS initial setup)...
Waiting for macOS first boot (90s)...
First boot complete.
Hashing ipsw-0181f7e0b146845c.ipsw... (and disk.img, aux-storage, hardware-model, machine-id)
macOS image ready at /Users/jeff/.cache/warden/images/macos-0181f7e0b146845c
Base image ready: /Users/jeff/.cache/warden/images/macos-0181f7e0b146845c
```

Build from the restored image, `dist/warden build --driver vz ... -o $SP/out-restored`: exit 0,
`build SUCCEEDED`; `inspect`: exit 0, disk `sha256:ee80af0a21ff` (new restore), each of the 4
layers `prepared by warden dev from 1 input(s)`, 14 signatures valid, all channels closed. Jeff
then put the original cache back (`mv images images.k2-restored && mv images.k2-aside images`);
the restored image is kept at `~/.cache/warden/images.k2-restored` for him to keep or delete.
The VM started under the driver child in every build, and the restore ran in it: unknown 1 holds.

## Case 2: unknown 2, the VM does not outlive the driver - holds

Each step recorded `ps -A -ww -o pid,ppid[,pgid,stat],lstart,args` before, during and after,
filtered to lines matching `warden|Virtualization` (no other process listed), and the build's
`--tmpdir` (`$SP/wtmp`). The script sleeps 900 s; kills come once it prints its marker. During
each build: `warden build`, its child `warden-driver-vz run`, the driver's child
`warden-relay-<id> --mode=host`, the framework's VM process
`.../Virtualization.framework/.../com.apple.Virtualization.VirtualMachine` (ppid 1) and
`com.apple.Virtualization.AppleVirtualPlatformIdentity`, and `warden-vz-<id>-*` in the tmpdir.
A VirtualMachine process (pid 26327, started Nov 29, before this session) was present
throughout and is not this session's: left alone.

| Step | Result |
|---|---|
| (a) `kill -9` warden, plain | driver exited by itself within 30 s; after: no driver, VM, relay or `warden-vz-<id>-*` |
| (a) again with `--verbose` | same |
| (b) `kill -9` driver alone | warden exit 1: `[warden] warning: the driver's teardown failed: driver defect: the driver "vz" (...) ended with neither stopped nor failed`, `Removing .../warden-vz-rj7n1eng-...`, `build FAILED`, `ERROR: build failed: lost the connection to the relay`; after: nothing left |
| (c) as designed: `kill -STOP` driver, `kill -9` warden, `kill -9` driver | the driver was already gone at the second kill (`kill 61096 failed: no such process`): see below. After: no VM, no relay, the directory remained; `warden clean --driver vz` exit 0 `Removed 4 resource(s)` (this and (a)'s two builds); second clean exit 0 `Nothing to clean.` |
| (d) as designed: `kill -STOP` driver, `kill -9` warden | the same: driver, VM and relay gone 5 s later, before any clean; `warden clean --driver vz` exit 0 `Removed 2 resource(s)`, then nothing left |
| (c') `kill -9 <driver> <warden>` in one call | after 10 s: VM gone though nothing reaped; relay 61329 left (ppid 1); `warden clean --driver vz` exit 0: `Removing the build's relay, process 61329 (...)`, `Removing .../warden-vz-ofpchr6m-...`, `Removed 3 resource(s).`; second clean `Nothing to clean.`; nothing left |
| (d') `kill -9` warden, wait for its exit, then `kill -STOP` driver | driver alive in state `TN`, relay and VM alive; `warden clean --driver vz` exit 0: `Removing the build's driver, process 61406 (.../dist/warden-driver-vz)`, `Removing the build's relay, process 61411 (...)`, `Removing .../warden-vz-i473178x-...`, `Removed 4 resource(s).`; after: no driver, VM, relay or directory; second clean `Nothing to clean.` |

Why (c) and (d) needed (c') and (d'): warden starts the driver in its own process group
(`cmd/warden/drivercall_unix.go:12`, `Setpgid`). Killing warden orphans that group while it
holds a stopped process, so the kernel sends it SIGHUP then SIGCONT (POSIX orphaned process
group); the driver handles no SIGHUP and ends at once, without teardown. So (c) and (d) as
written still show the VM gone with the driver killed and nothing reaped, but (d) never left a
live `run` for clean. (c') kills both with SIGKILL at once; (d') stops the driver only once
warden has exited, so no orphan signal comes, and clean met a live stopped `run` and killed it
on the three-way match. A fact about the method, not the product; no VM outlived its driver in
any step. The `warden-stage-<id>` directories a killed warden leaves were removed by the next
`warden clean` ("Cleaning up after build <id> (vz)").

## Case 3: the suite - passes

`make driver-conformance DRIVER=dist/warden-driver-vz` with no `DRIVER_CONFORMANCE_FLAGS`
(`go run ./conformance/driver/cmd/driver-conformance --driver dist/warden-driver-vz`): exit 0.
Static: 14 ok, 5 skip (relay shapes: no compatible entry; config/relay keys and letter case: the
driver lists no key; ext: not listed). Lifecycle: ok probe, sequence, success, inputs, failure,
stop, end of input, orphaned, kill, reap, diagnostics, two at once, keep, doctor; skip clean
(not listed), shell (`capabilities.shell` false), exited (`capabilities.exited` false). `ok
lifecycle: keep (DRV-24, DRV-49)`: reap removes a kept build.

## Case 4: the commands - only `driver list` differs

Each run with `--color never`, item and trunk, on the same Mac and cache.

| Command | Item / trunk exit | Seen |
|---|---|---|
| `doctor --driver vz` | 0 / 0 | identical |
| `image list` | 0 / 0 | identical |
| `image list --driver vz` | 0 / 0 | identical |
| `image verify --driver vz` | 0 / 0 | identical (8 layers `ok`), at the second run |
| `image verify` | 0 / 0 | identical (18 `ok`), at the third run |
| `driver list` | 0 / 0 | differs: vz `(linked into warden)` `linked` -> `<item>/dist/warden-driver-vz` `beside warden`; container's path differs by worktree only |

The first `image verify --driver vz` (item, then trunk) differed: the item reported 8 layers
`missing` under `macos-90a1b1f94f64b00a` and `macos-f6022b9f5a7099f7`, image directories deleted
before this session, and exited 1 (`8 cached layer(s) changed or missing`); trunk, after it,
had none. `LayerCache.Verify` (`driver/layercache.go:208-209`, the same in both trees) marks a
missing layer and deletes its entry when it saves, so the first run on a stale `layers.json`
reports and prunes, and the second sees it clean (`layers.json` mtime 14:55:06 local = trunk's
end). The first `image verify` with no `--driver` did the same for 9 stale qemu entries
(`windows-arm64-...-vars.fd`, build-vm and relay-vm outputs of deleted
`~/src/buildwarden-native/.scratch` trees). On the same state the two agree: the item's change
is not the cause.
