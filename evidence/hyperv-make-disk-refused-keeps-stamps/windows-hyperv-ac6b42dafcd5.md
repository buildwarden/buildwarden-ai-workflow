# hyperv-make-disk-refused-keeps-stamps: validate/windows-hyperv at ac6b42dafcd5

Session windows-desktop.attended-20261219T233145Z, attended (Jeff at the machine), 2026-12-19, in the worktree
.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-make-disk-refused-keeps-stamps at origin/feat/hyperv-make-disk-refused-keeps-stamps (ac6b42d), on the durable network
warden-dev (no host network change). Windows 10 Pro build 26300.

## Result: pass

## Preparation (session, non-elevated)

| Command | Exit |
|---|---|
| make test | 0 |
| make build | 0 |
| make warden | 0 |
| sh tools/relay-disk/recipe_test.sh | 0 ("recipe_test.sh: ok") |
| make relay-disk | 0 (installed dist/hyperv-relay-boot.vhdx, core=v0.7.0-dev.7 recipe=72a1a140a9ba...) |

Service: Jeff, elevated, from this worktree's dist: `warden-hyperv-service.exe uninstall`, `install`.
Installed sha256 b9ab4bfeec4560c3e39b43cf50d45a9079aa02a62f9129d10c0c4ab8226828c8 = dist's; RUNNING. It stays installed.

dist before: vhdx 81c8a8abf855..., link-channel d2a28a054a13..., source 4792fdd682f0...

## Case 1: --force while a build holds the disk: pass

- `dist\warden.exe build --driver hyperv --keep-vms --network warden-dev -o ...\K-out ...\ctx\build.ps1`: exit 0,
  build SUCCEEDED; kept warden-relay-bkhhvwpo and warden-build-bkhhvwpo, both Running; the relay VM's disk is
  ...\warden-hyperv-bkhhvwpo-3644304896\relay.vhdx (on dist's disk).
- `sh tools/relay-disk/make-disk.sh --force`: built the disk, then
  "a build is using .../dist/hyperv-relay-boot.vhdx; run again when no build is running", **exit 1**.
- dist after: vhdx 81c8a8abf85542becec4b2f25cb134178236ab167048725f02a37aa140ddf93c,
  link-channel d2a28a054a1339d2cfc1cd8d9e306b9598c5bc5a9c9d69ab73939b42f030eb3e,
  source 4792fdd682f00d5a9357f38e14aac6751d799c20d0ab3f79b8578a80918ac00e: **all three equal to before**;
  the listing holds only those three files (no .old, no .new left).

## Case 2: a build then passes: pass

- `dist\warden.exe build --driver hyperv --network warden-dev -o ...\A-out ...\ctx\build.ps1` (K still kept):
  build lzs34gqx printed "stamp round", "build SUCCEEDED", exit 0.
  (Before the fix, k3's case 12 saw every build here refused for a missing link-channel stamp.)

## Case 3: --force with no build running installs and stamps: pass

- `dist\warden.exe clean --driver hyperv`: removed K's two VMs, switch and work directory, exit 0; no warden-* VM left.
- `sh tools/relay-disk/make-disk.sh --force`: "installed dist/hyperv-relay-boot.vhdx (core=v0.7.0-dev.7
  recipe=72a1a140a9ba...)", **exit 0**.
- dist after: vhdx 210e8a0516d75b5437a68e5dbce9b1398c56f9f97ffbd1cffb64142ae0b5b690 (the new disk), link-channel
  and source written (same content, same source), no .old left.
- A build on it: 84qux0ed "build SUCCEEDED", exit 0.

## After

No warden-<id> VM or switch; warden-dev-nat and warden-dev-0/-1 unchanged. Logs kept on the machine at
C:\Users\jeff\buildwarden-loop\.scratch\stamps-round\log.txt and log2.txt.
