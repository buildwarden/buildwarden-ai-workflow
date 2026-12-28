# firecracker-release: validate/linux-kvm at buildwarden-driver-firecracker b2ac75ce82da

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-28 02:08 to 03:11Z, on
`buildwarden-linux-kvm-tester1`: Ubuntu 24.04, Linux 6.8.0-155, x86-64, 2 vCPU, 8 GB, KVM,
Firecracker v1.18.0, Go 1.27.5.

The worktree is detached and clean at the pushed head `b2ac75ce82daa653a52dcd8f26801c4ddd6bc332`
(PR 7, label `release`). Its kit pin is buildwarden `63ff63c1b2d8`, the merge of PR 218. That
pin predates explicit-build-input, so the Ubuntu builds are still a Containerfile `FROM
ubuntu:24.04` with a `COPY` and an HTTPS fetch.

Logs: `.scratch/session-frl/logs`, build link `.scratch/session-frl/bl` (on the machine).

Ran as root:
- `sudo dist/warden setup --driver firecracker --slots 2` (case 1, and case 5 for both
  warden binaries);
- `sudo dist/warden doctor` (case 1, and at the end);
- `sudo dist/build-link` (case 6);
- `sudo systemctl restart warden-firecracker.service` at the end, which put back the host's
  16 slots (64 `wfc` links, as at the start).

## Result: pass

`make build` exit 0; `GOFLAGS=-count=1 make test` exit 0, 5 packages ok.

| Case | Seen |
|---|---|
| 1 setup, doctor | at the start: the service's 16 slots (64 wfc links), firewalld installed, inactive and disabled. `sudo setup --slots 2`: `2 slot(s) for jeff`, `slots numbered 2 and up removed: 14`, 8 wfc links. doctor as root and as the user end `ok`. driver list: `firecracker .../dist/warden-driver-firecracker beside warden` |
| 2 builds | direct-boot SUCCEEDED, inspect 7 valid. Ubuntu 24.04 with COPY and HTTPS: SUCCEEDED, `hello-copy`, `fetched-https`, `inspect --verify-disks` 13 valid and the disk `[ok]`. `image prepare --driver firecracker`: `Base image ready: ...ubuntu_24_04-8b30889c4dd7.raw`. `image list` exit 0. `image verify` exit 1, see the note below |
| 3 ends | SIGINT 130, SIGTERM 1, VMMs killed 1 (`the relay VM stopped (firecracker signal: killed)`), kill -9 warden (the driver tore down), kill -9 driver (warden reaped): after each, work root 0, firecracker 0, driver 0. STOP driver and kill warden: clean `Removed firecracker work dir`, `Removed 3 resource(s)`, then a second clean says `Nothing to clean`. `--keep-vms`: after the driver ended, firecracker 1 (the relay alone), driver 0, and the work dir with the consoles is kept; `warden clean` `Removed 2 resource(s)`, then work root 0 and firecracker 0 |
| 4 suite | `DRIVER_CONFORMANCE_FLAGS="--base-image ubuntu:24.04 --exit-script $S/exit.sh"` (`reboot -f`), both tiers: exit 0 in 432 s, 37 ok, guest linux pass; skips: ext (not listed) and shell (false) |
| 5 comparison | against `warden` at the pin 63ff63c (worktree, `make build`, `make relay-vm ARCH=x86_64 NO_MODULES=1`, the four files copied into its `dist/` as the case says). setup, doctor, image list, image verify and the direct build all exit 0 on both. They differ only by: setup's `slots numbered 2 and up removed: 0`; doctor's `guest files` line in place of `boot assets`, the `build link:` lines and host firewall posture line in place of `slot sysctls`/`firewalld`/`rules`, and the final `ok`; image list printing firecracker's lines before qemu's; image verify listing the pin's `dist/` kernel and initramfs (cached by the pin's build just before); and the pin's build hashing its `dist/` files on first use. All of these are in the case's list |
| 6 build link | `make build-link`, then `sudo dist/build-link` on 2 slots, firewalld installed (inactive): exit 0, 21 lines pass, 0 fail, 0 not run. That covers 1, 2 and 3 for disk and direct, `2 upstream-allow`, 4.1 to 4.13 and `the host is left sound` |
| 7 relay release | cache moved aside: the first build says `Downloading relay 1.0.0-dev.1`, the second does not; inspect passes; relay.log `relay 1.0.0-dev.1 started: mode vm` with `<claim token>` twice. The token (64 chars, read from `relay.json` while the build ran) is in neither relay.log nor the build log. Clock: the `-v` build's host time 02:39:45.845Z against the relay's own 02:39:44.837Z, within 2 s. A local copy with `manifest` builds; a wrong `sha256:` is refused in 1 s, 0 firecracker. Cache restored: 3 entries |
| 8 no boot | empty `linux-vm_amd64_initramfs`: exit 1 in 1 s, `the relay VM stopped (firecracker exit status 1)`, the console's last lines and relay.log's path; firecracker after 0; a default build then took slot 0 |
| 9 relay size | `machine-config` while running, default `vcpu_count 1, mem_size_mib 512` (2-CPU host), build passes; 1024/2 `vcpu_count 2, mem_size_mib 1024`, build passes; 256 MiB and 33 CPUs refused, 0 firecracker; `relay_cpus = 0` refused by doctor |
| 10 timing | `time -p` of a direct `true` build, the first not counted. Merge base 66b0b51 (`make build` there): 7.63, 7.56, 7.84 s, mean 7.68. Head: 7.89, 7.81, 7.44 s, mean 7.71. Both on the same 2 slots |
| 11 one file | no go on PATH: doctor `ok guest files`, `ok`. Direct (7 valid) and Ubuntu (13 valid) pass; driver.json names the copy, its dir one file. Digests are guestfiles': vmlinux a0f37947 in both, initramfs f7bc6d7d in the direct one, warden-io de53a197 in both. The same with junk files and a go.mod above. `image verify` exit 0 and names no work dir. Plain `go build`: doctor `FAIL guest files`, a build refused, both with `built without its guest files` and the fix, 0 firecracker |
| 12 release file | dry run 52206136581 (green at b2ac75c), artifact `release`, chmod +x, linux-amd64 sha256 902552aa. `driver-release check` says `describe was run`, exit 0. Alone, the static tier gives 21 ok, 1 skip (ext), 0 FAIL. On PATH with no go: doctor `ok`; direct (7 valid) and Ubuntu 24.04 (13 valid, `hello-copy`, `fetched-https`) pass with inspect; driver.json version `0.0.0-dryrun`, the copy's path. The kernel recorded is sha256 b669d78f, not this host's a0f37947: GitHub's |

Note on case 2's `image verify`, exit 1 with `12 cached layer(s) changed or missing`:
- Every `missing` line is a file in a `dist/` of a worktree that someone else removed since earlier
  rounds: driver-statement-firecracker, fcr-mergebase, firecracker-relay-vm, fof-mergebase,
  pin-529d25b and pin-v0.7.0-dev.8.
- Every file that exists is `ok`.
- The next `image verify`, in case 11 (and both in case 5), exits 0 with only `ok` lines. The
  missing entries are gone by then, and nothing of this head's is missing.

## End state

- `sudo systemctl restart warden-firecracker.service` exit 0, 64 wfc links (16 slots, as found).
- `sudo dist/warden doctor --driver firecracker` ends `ok`.
- firewalld is inactive and disabled, as found.
- No firecracker processes and no work directories are left; the relay cache has 3 entries.
- The pin and merge-base worktrees stay in `.scratch` (unpushed).

Not run: nothing.
