# driver-selection: validate/linux-kvm at aac3578

- **Machine:** `linux-amd64-tester1` (host `buildwarden-linux-kvm-tester1`), Ubuntu 24.04 on
  x86-64, KVM, QEMU 8.2.2, Firecracker v1.18.0 at `/usr/local/bin/firecracker`. The host's 16
  Firecracker slots were used and not changed.
- **Session:** `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-27 07:52 to 07:58
  UTC.
- **Head:** buildwarden/buildwarden `feat/driver-selection` at
  `aac35786c28a403e32e8453fa9cb210574e9b1c2` (PR 217), the head of the third build and review
  marks. A fresh worktree, clean and detached at `origin/feat/driver-selection`.
- **Nothing configured:** no `warden.toml`, and `WARDEN_DRIVER`, `WARDEN_GUEST`,
  `WARDEN_DRIVER_PREFER`, `WARDEN_CTR_CLI` and `WARDEN_CONFIG` unset.
- **What ran:** `dist/warden` from the worktree. Nothing ran as root.
- **The three PATHs:**
  - "full": `/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin`, with `firecracker` and no
    `warden-driver-qemu`.
  - "neither": `/usr/sbin:/usr/bin:/sbin:/bin`, with neither.
  - "with qemu": the qemu driver's `dist/` first, then "neither".

## Result: pass

Every case of the item's note for linux-kvm, 1 to 7, ran and showed what it says. There
were none not run.

## Setup

- `make build` and `make relay-vm` each exited 0. Then, as the linked Firecracker copy's
  fix line gives:
  - `ARCH=x86_64 NO_MODULES=1 tools/relay-vm/build-initramfs.sh`, exit 0;
  - `tools/firecracker-vm/build-initramfs.sh`, exit 0.
- **The kernel** `tools/firecracker-vm/output/vmlinux` is a copy of Linux 6.1.191, sha256
  `679a866725ea...`. It was compiled here at 02:19 by buildwarden-driver-firecracker's
  `make build` (firecracker-one-file's round), from the same pinned version and kernel
  config. The worktree's `tools/firecracker-vm` is unchanged since v0.7.0-dev.8.
- **warden-driver-qemu** is built from buildwarden-driver-qemu's
  `origin/program/componentization` 68bf1fe (the one-file driver) with `make build`, exit
  0. It sits in a worktree's `dist/`.
- **Also found:** `make build` here also puts `dist/warden-driver-container`, which `driver
  which` lists as `beside-warden`.

## The cases

1. **A build uses Firecracker.** Full PATH.

   `driver which --json`, exit 0:

   ```
   {"guest":"vm:linux/amd64","guest_source":"this machine's own","driver":"firecracker","driver_source":"first that fits",
    "candidates":[vz passed-over "not installed"; hyperv linked passed-over "the copy linked into warden runs on windows/amd64, not linux/amd64";
                  firecracker linked selected; qemu not-considered; container not-considered]}
   ```

   `warden build -o o1 .` of a directory with a `build.sh`:

   ```
   [warden] driver: firecracker for vm:linux/amd64 (driver: first that fits; guest: this machine's own)
   warden: build SUCCEEDED (output: o1)
   ```

   - The guest printed `Linux version 6.1.191`.
   - `driver.json`: `{"name":"firecracker","version":"dev","contract":1,"path":".../dist/warden","found":"linked","shadowed":[]}`.
   - `inspect`: exit 0, with the kernel `sha256:679a866725ea`.

2. **Neither `firecracker` nor `warden-driver-qemu`: `driver which` and a build exit 1.**

   `driver which`, exit 1:

   ```
   driver: none for vm:linux/amd64 (driver: first that fits; guest: this machine's own)
     vz           not installed
     hyperv       the copy linked into warden runs on windows/amd64, not linux/amd64
     firecracker  firecracker is not on PATH
     qemu         the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not linux/amd64
     container    runs container:linux/amd64, not vm:linux/amd64
   [warden] ERROR: no driver fits vm:linux/amd64 (this machine's own):
     ...
     To fix: install firecracker, or warden-driver-qemu (https://github.com/buildwarden/buildwarden-driver-qemu), ask for another guest with --guest, or name a driver with --driver; a container build is --guest container:linux
   ```

   - `--json`: exit 1, `"driver": null`, every candidate `passed-over` with the reasons
     above. Container's found is `beside-warden`.
   - `warden build -o o2 .`: exit 1 in 0 s, with the same error and fix.
   - Nothing was made: no output directory `o2` and no `/tmp/warden-*`. 0 firecracker and
     0 QEMU.

3. **`driver which --guest windows` on that PATH** exited 1:
   - firecracker: "runs vm:linux/amd64, not vm:windows/amd64".
   - qemu: "the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64,
     not linux/amd64".
   - The fix: "To fix: install warden-driver-qemu
     (https://github.com/buildwarden/buildwarden-driver-qemu), ask for another guest with
     --guest, or name a driver with --driver".

4. **With `warden-driver-qemu` on that PATH, `driver which` gives qemu from PATH.** Exit 0:

   ```
   driver: qemu for vm:linux/amd64 (driver: first that fits; guest: this machine's own)
     firecracker  firecracker is not on PATH
     qemu         fits (.../buildwarden-driver-qemu/dsel-qemu/dist/warden-driver-qemu)
     container    not considered
   ```

   - In `--json`, qemu is `found: "PATH"`, `selected`.
   - The build used it and SUCCEEDED in 13 s. The guest printed `Linux version
     6.12.120-0-virt`. `inspect` passed.
   - `driver.json`: `"path": ".../dsel-qemu/dist/warden-driver-qemu"`, `"found": "PATH"`,
     with the linked copy under `shadowed`.

5. **There, `driver which --guest windows` gives qemu.** Exit 0: `driver: qemu for
   vm:windows/amd64 (driver: first that fits; guest: --guest)`, qemu from PATH. `--json`
   agrees.

6. **Without `firecracker`, `build --driver firecracker`** exited 1 in 0 s, with at most 0
   firecracker:

   ```
   [warden] ERROR: driver "firecracker": firecracker is not on PATH
     To fix: install firecracker
   ```

7. **`doctor --driver firecracker` on that PATH still runs.** It gave its whole report and
   exited 1:
   - `FAIL firecracker` (not on PATH) with the install fix;
   - `ok` for /dev/kvm, boot assets, disk-image tools, 16 slots, sysctls, firewalld, DNS
     and orphaned VMMs;
   - `skip` rules (needs root);
   - `warn` reflink.

Also checked: `build --guest-os windows` was refused with "--guest-os is now --guest / To fix:
write --guest windows", exit 1.

## End state

- 0 firecracker and 0 QEMU processes. 64 `wfc` links, as found. No work directories.
- The qemu driver's worktree was removed afterwards.
- Logs are in `.scratch/session-dsel2/logs/`.
