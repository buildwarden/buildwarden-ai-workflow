# driver-selection: validate/linux-kvm

- **Machine:** `linux-amd64-tester1` (host `buildwarden-linux-kvm-tester1`), Ubuntu 24.04 on
  x86-64. KVM, QEMU 8.2.2, and Firecracker v1.18.0 at `/usr/local/bin/firecracker`. The host's
  16 Firecracker slots were used and not changed.
- **Session:** `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-26 23:50 to 23:58 UTC.
- **Head:** buildwarden/buildwarden `feat/driver-selection` at
  `af57807daf3b818740e148fbdedfdce057462a66` (PR 217), the head of the second build and
  review marks. The worktree was clean and detached at `origin/feat/driver-selection`.
- **Nothing was configured:** no `warden.toml`, and `WARDEN_DRIVER`, `WARDEN_GUEST`,
  `WARDEN_DRIVER_PREFER`, `WARDEN_CTR_CLI` and `WARDEN_CONFIG` were unset.
- **What ran:** `dist/warden` from the worktree, with nothing run as root. "A PATH without
  firecracker" is `PATH=/usr/sbin:/usr/bin:/sbin:/bin`, since `firecracker` sits in
  `/usr/local/bin`. `command -v firecracker` finds nothing there.

## Result: fail on one case

Every selection the design names comes out as written. The case "a build uses [qemu]"
does not pass with this `warden` alone. warden's linked qemu copy is selected, but it
cannot boot a VM on an x86-64 host, and the trunk fails the same way. With the qemu
driver from its own repository on that `PATH`, the same build passes.

## Setup

- `make build` exited 0. `make relay-vm` exited 0.
- The linked copies' boot assets came from the source tree, as their errors say. The first
  default build stopped with "firecracker boot assets ... not found", and its fix line
  names the scripts. I ran them:
  - `ARCH=x86_64 NO_MODULES=1 tools/relay-vm/build-initramfs.sh`
  - `tools/firecracker-vm/build-initramfs.sh`
  - `tools/build-vm/build-initramfs.sh`

  Each exited 0.
- The kernel `tools/firecracker-vm/output/vmlinux` is a copy of the one built for the
  v0.7.0-dev.8 pin worktree earlier today. `git diff v0.7.0-dev.8 HEAD --
  tools/firecracker-vm` is empty.
- The first tries, before the assets were built, are in `logs/first-try/`.

## The design's linux-kvm cases

1. **The default build uses Firecracker.** `warden build -o o1 .` of a directory with a
   `build.sh`:

   ```
   [warden] driver: firecracker for vm:linux/amd64 (driver: first that fits; guest: this machine's own)
   warden: build SUCCEEDED (output: o1)
   ```

   - The guest printed `Linux version 6.1.191`. `inspect` found all 7 signatures valid.
   - `driver.json`: `{"name": "firecracker", "version": "dev", "contract": 1, "path":
     ".../dist/warden", "found": "linked", "shadowed": []}`.
   - `--verbose` adds `passed over vz: not installed` and `passed over hyperv: runs on
     windows/amd64, not linux/amd64` before the line.

   `warden driver which --json`, with nothing configured, exit 0:

   ```
   {"guest":"vm:linux/amd64","guest_source":"this machine's own","driver":"firecracker","driver_source":"first that fits",
    "candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed"},
     {"name":"hyperv","path":".../dist/warden","found":"linked","state":"passed-over","reason":"runs on windows/amd64, not linux/amd64"},
     {"name":"firecracker","path":".../dist/warden","found":"linked","state":"selected","reason":""},
     {"name":"qemu",...,"state":"not-considered"},{"name":"container",...,"state":"not-considered"}]}
   ```

2. **Without `firecracker` on PATH, `driver which` gives qemu**, exit 0:

   ```
   driver: qemu for vm:linux/amd64 (driver: first that fits; guest: this machine's own)
     vz           not installed
     hyperv       runs on windows/amd64, not linux/amd64
     firecracker  firecracker is not on PATH
     qemu         fits (linked into warden)
     container    not considered
   ```

   In `--json`, firecracker is `passed-over` with "firecracker is not on PATH", and qemu is
   `selected`.

3. **A build then uses qemu: the line is right, but the build fails.**

   `env PATH=... warden build -o o2 .` exited 1 after 90 s:

   ```
   [warden] driver: qemu for vm:linux/amd64 (driver: first that fits; guest: this machine's own)
   [warden] ERROR: connecting to relay: relaycfg: relay at 127.0.0.1:44201 never accepted the tunnel: context deadline exceeded (last error: dial tcp 127.0.0.1:44201: connect: connection refused)
   ```

   `driver.json`: `"name": "qemu", "found": "linked"`.

   - **The cause.** With the full PATH, `warden build --driver qemu --verbose` fails the
     same way, and shows `qemu-system-x86_64: unsupported machine type`. The linked copy
     always starts QEMU with `-machine virt,accel=...` (`driver/qemu/vm.go:38` and `:110`).
     That is an Arm machine, and `qemu-system-x86_64 -machine help` has no `virt`.
     `driver/qemu` is unchanged by this item: `git diff --stat
     origin/program/componentization...HEAD -- driver/qemu` is empty.
   - **The trunk.** `origin/program/componentization` 00d479d, `warden build --driver qemu
     --script build.sh` with its own assets built the same way: exit 1, with the same
     "relay ... never accepted the tunnel".
   - **With the qemu driver from its own repository.** That is driver-statement's head
     2fd9e18, whose `dist/` holds `warden-driver-qemu` and its guest files. It was put first
     on the same PATH without firecracker:
     - `driver which` gives `qemu fits (.../buildwarden-driver-qemu/driver-statement/dist/warden-driver-qemu)`.
     - The default build SUCCEEDED in 14 s on that driver (`"found": "PATH"`, shadowing the
       linked copy). `inspect` found all 7 signatures valid.

   So the selection is right. What fails is that Decision 9's table states the linked qemu
   copy for "every host". On linux/amd64, a Linux host without firecracker or a qemu driver
   binary now gets that copy by default, and every build on it fails. Before this change,
   the default there was a container build. Settling it is the build's job: state the
   linked qemu only on arm64 hosts, or have the case use the qemu driver's binary, or
   something else.

4. **`--driver firecracker` on that PATH stops with the reason**, exit 1, with no VMM
   started:

   ```
   [warden] ERROR: driver "firecracker": firecracker is not on PATH
     To fix: install firecracker
   ```

5. **`warden doctor --driver firecracker` still runs on that PATH.** Exit 1, the full
   report:
   - `FAIL firecracker` (not on PATH), with the install fix;
   - `FAIL boot assets`, run before they were built;
   - `ok` for /dev/kvm, disk-image tools, 16 slots, sysctls, firewalld, DNS and orphaned
     VMMs;
   - `warn` for reflink.
6. **`driver which --guest windows` gives qemu**, exit 0:

   ```
   driver: qemu for vm:windows/amd64 (driver: first that fits; guest: --guest)
     firecracker  runs vm:linux/amd64, not vm:windows/amd64
     qemu         fits (linked into warden)
   ```

Also checked: `warden build --guest-os windows` is refused with "ERROR: --guest-os is now
--guest / To fix: write --guest windows", exit 1.

## End state

- 0 firecracker and 0 QEMU processes. 64 `wfc` links, as found.
- The trunk worktree used for the comparison was removed.
- The `driver-selection` worktree is clean: its built assets are git-ignored.
- Logs are in `.scratch/session-dsel/logs/`.
