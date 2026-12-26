# driver-statement-firecracker: validate/linux-kvm

- Machine: `linux-amd64-tester1` (host `buildwarden-linux-kvm-tester1`), Ubuntu 24.04 on
  x86-64, Linux 6.8.0-155-generic, KVM, Firecracker v1.18.0, 2 vCPUs, 8 GB.
- Session: `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-26 22:37 to 23:05 UTC.
- Head: buildwarden/buildwarden-driver-firecracker `feat/driver-statement-firecracker`
  729d3691c1bf51d197a9d04c84908a3d2d18c0eb (PR 5). This is the head the build and review
  marks name. It was unchanged at the end.
- Kit pin: buildwarden `00d479da2c8b`.
- The worktree was clean and detached at `origin/feat/driver-statement-firecracker`.
- Everything was built there: `make build` (exit 0, 11 s) and `make assets` (exit 0,
  1,071 s, a fresh kernel and initramfs).
- Nothing ran as root.
- The host's own slots were used: warden-firecracker.service, 16 slots, 64 `wfc*` links,
  untouched.

The round is the one the item's note gives ("Native round, linux-kvm"), not the whole
list in AGENTS.md. **Not run:** AGENTS.md cases 1, 2 except one direct build, 3 and 5 to
10, because no code that build, setup, doctor or clean runs changed.

## 1. describe and driver list

`dist/warden-driver-firecracker describe` exited 0. The statement:

```
"spec_version":[1],"host":"linux/amd64","guests":["vm:linux/amd64"],
"external":{"executables":["firecracker"],"instructions":"https://github.com/buildwarden/buildwarden-driver-firecracker/blob/main/docs/installation.md"}
```

- `contract`, `capabilities.vm` and `capabilities.guest_os` are absent.
- The capabilities are `shell false`, `keep running`, `exited true`, `containerfile
  translate`, `image_os [linux]` and `relay_shapes [linux-vm/v1]`.
- The commands are run, reap, doctor, setup, image-prepare, image-list, image-verify and
  clean.
- The full output is in `.scratch/session-dsf/logs/describe.log`.

`dist/warden driver list` exited 0 and shows `firecracker dist/warden-driver-firecracker
beside warden, shadows the driver linked into warden`.

## 2. The suite

```
$ make driver-conformance DRIVER_CONFORMANCE_FLAGS="--base-image ubuntu:24.04 --exit-script $S/exit.sh"
run: qualification; guests linux
```

- `exit.sh` is `reboot -f`.
- Exit 0 in 447 s. 37 `ok`: 21 static and 16 lifecycle. 0 FAIL. `guest linux: pass`.
- The new `ok static: statement (DRV-36, DRV-37)` is among them.
- Two were skipped: `ext with no request` (ext is not listed) and `shell` (shell is false).

## 3. One direct-boot build

- `dist/warden build --driver firecracker --script build.sh -o o3 .` SUCCEEDED in 8 s.
- `dist/warden inspect o3`: all 7 signatures valid, all channels closed.
- `driver.json` names the driver's file beside warden and keeps `"contract": 1`.

## End state

- 0 firecracker processes. 64 `wfc` links, as found.
- `make assets` rewrote `tools/firecracker-vm/kernel.config`, as in earlier rounds, and
  it was checked out again, so the worktree is clean.
