# explicit-build-input-firecracker: validate/linux-kvm at buildwarden-driver-firecracker 9bcaa6f5a16c

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-28 05:24 to 06:55Z, on
`buildwarden-linux-kvm-tester1`: Ubuntu 24.04, Linux 6.8.0-155, x86-64, 2 vCPU, 8 GB, KVM,
Firecracker v1.18.0, Go 1.27.5.

The worktree is detached and clean at the pushed head `9bcaa6f5a16c8deb447eddfdc4ada0931954e58c`
(PR 8, label `release`). Its kit pin is buildwarden `b75450546d52`. No other
`warden-driver-firecracker` was on PATH, and `~/.local/share/warden` (the install folder) did not
exist.

Logs: `.scratch/session-ebf/logs`. Build link: `.scratch/session-ebf/bl-try1` (the failing run)
and `.scratch/session-ebf/bl` (the rerun). All on the machine.

Ran as root:
- `sudo dist/warden setup --driver firecracker --slots 2` (case 1, case 5 for both binaries, and
  again before the build-link rerun);
- `sudo dist/warden doctor`;
- `sudo dist/build-link`, twice;
- `sudo systemctl restart warden-firecracker.service`, twice. The first restart failed while the
  VMM below held a slot; the second, after I stopped it, gave back the 16 slots.

## Result: fail

Case 6's first run failed. It left a kept relay VMM that `warden clean` did not stop. It did not
fail again in four more tries: a full rerun of case 6 and three targeted repeats. Every other case
passed on its only run.

### Case 6, first run (`bl-try1`, 06:25 to 06:31Z, straight after case 10)

`sudo dist/build-link` exit 1: 5 pass, 16 fail. The first two to fail:

- `3 disk`: `a build beside the kept one (exit 1) sees []; warden clean exited 0 and left 1
  VMM(s)`.
  - `014-keep-disk`: a `--keep-vms` build on the prepared image passed. It said `left the relay
    VM running on slot 0 (pid 2848694)` and `left the build VM running on slot 0 (pid 2848723)`.
    The build VM then exited by itself, as expected.
  - `015-look-kept-disk`: the next build went to slot 0, not slot 1, and was refused: `build
    link: slot interfaces: slot 0: wfc0r is held by a process no build of this user records`.
    That is `checkInterfaces`'s at-start carrier check (`internal/firecracker/buildlink.go:128`).
    So that build had no record of the kept build that holds slot 0.
  - `016-clean-disk` (as jeff): exit 0, `Removed firecracker work dir:
    ~/.cache/warden/firecracker/work/bjg84zdc`, `Removed 1 resource(s)`. There was no `Killed …
    VMM(s)`, the relay VMM 2848694 (jeff's) went on running, and the kept work dir under the
    `--tmpdir` stayed.
- `3 direct` and every case 4 line followed from that held slot: `1 VMM(s) running`, the
  refusals naming slot 0's state, `setup after it exited 1`. Then `the host is left sound`
  failed (setup and sudo doctor exit 1: `FAIL build link: slot interfaces`, `slot rules`).

I stopped the VMM (`kill 2848694`, one this session's build started), then restarted the service:
64 links, sudo doctor `ok`.

### What did not show it again

- **Case 6 rerun** (`bl`, after `sudo setup --slots 2`): exit 0, 21 pass, 0 fail, 0 not run.
  - `3 disk` and `3 direct` pass. In the rerun's own 016 clean, the kept relay is killed.
- **Three targeted repeats** of the same sequence by hand:
  - a `--keep-vms` build with `--tmpdir` and `--image` on the prepared file;
  - 15 s later one VMM is left (the relay), and the next build takes slot 1 and passes;
  - `warden clean` says `Killed 1 VMM(s) on firecracker slot 0`, and 0 are left.
- **Other `--keep-vms` builds**: kept builds in `/tmp` and in a `--tmpdir`, direct or on the
  image, were each found and killed by clean (`Killed 2 VMM(s)`), as was case 3's.

So the record of a kept build was missing once, in 1 of 5 such sequences, with nothing else
running. That is a fact, not a cause: I did not find what removed or skipped it. The same case
passed at firecracker-release's head b2ac75c in its one run. This head changed the disk builds to
`--image` on the prepared file, and that one run is all the trunk has.

### Every other case

`make build` exit 0. `GOFLAGS=-count=1 make test` exit 0, with 5 packages ok.

| Case | Seen |
|---|---|
| 1 | at the start, 16 slots (64 wfc), firewalld inactive and disabled. `sudo setup --slots 2`: `slots numbered 2 and up removed: 14`, 8 links. doctor as root and as the user end `ok`. driver list: `firecracker dev .../dist/warden-driver-firecracker beside warden` |
| 2 | direct `--script` SUCCEEDED, 7 valid. `image prepare --driver firecracker ubuntu:24.04` printed `Base image ready: ~/.cache/warden/firecracker/images/ubuntu_24_04-8b30889c4dd7.raw`. `--image` on it with `--script` (`input: script build.sh in …8b30889c4dd7.raw (--script, --image)`): SUCCEEDED, `hello-copy` from `warden-io fetch`, `fetched-https`, `inspect --verify-disks` 13 valid. `image list` is the same before and after (it converts nothing). `--dockerfile`: exit 1, `is a Containerfile, which builds only in a container`. Nothing named: exit 1, `nothing names what to build in vm:linux/amd64`. 0 Firecracker during each and no output dir. `image verify` exit 1, see the note |
| 3 | SIGINT 130, SIGTERM 1, VMMs killed 1, kill -9 warden 137 (the driver tore down), kill -9 driver 1 (reaped): each left work root 0, firecracker 0, driver 0. STOP+kill: clean `Removed 3 resource(s)`, then `Nothing to clean`. `--keep-vms`: the relay alone outlives the driver (firecracker 1), the consoles stay, and clean `Removed 2 resource(s)` |
| 4 | `DRIVER_CONFORMANCE_FLAGS="--image ~/.cache/warden/firecracker/images/ubuntu_24_04-8b30889c4dd7.raw --exit-script $S/exit.sh"`, both tiers: exit 0 in 436 s, 37 ok, guest linux pass, skips ext and shell |
| 5 | against the pin b754505's linked copy (`make build`, `make relay-vm ARCH=x86_64 NO_MODULES=1`, the four files in `dist/`): setup, doctor, image list, image verify and the direct build all exit 0 on both, and differ only as the case lists (as at b2ac75c) |
| 7 | `Downloading relay 1.0.0-dev.1` on the first build only; inspect passes; `started: mode vm`, `<claim token>` twice, the 64-char token in neither log. Clock: host 05:59:19.054 against the relay's 05:59:17.982 (1.1 s). `manifest` builds. A wrong `sha256:` is refused, 0 Firecracker. Cache restored: 3 |
| 8 | empty initramfs: exit 1 in 2 s, `the relay VM stopped (firecracker exit status 1)` with the console's lines; 0 Firecracker after; the next build took slot 0 |
| 9 | default `vcpu_count 1, mem_size_mib 512`; 1024/2 gives `vcpu_count 2, mem_size_mib 1024`; both pass. 256 MiB and 33 CPUs refused (0 Firecracker); `relay_cpus = 0` refused by doctor |
| 10 | merge base 9d0014c: 8.15, 8.38, 8.40 s (mean 8.31). Head: 8.42, 8.41, 8.07 s (mean 8.30). The first of each is not counted |
| 11 | no go on PATH: doctor `ok guest files`, `ok`. Direct (7 valid) and one in case 2's image (13 valid) pass. Digests are guestfiles': vmlinux c149b762 in both, initramfs 4e03df3a in the direct one, warden-io 8e670a55 in both. The same with junk and a go.mod above. `image verify` exit 0, no work dir. Plain `go build`: doctor `FAIL guest files`, the build refused, 0 Firecracker |
| 12 | dry run 52224984026 (green at 9bcaa6f), sha256 39352d1a. `check` says `describe was run`. Static tier: 21 ok, 1 skip, 0 FAIL. Doctor `ok`. Direct (7 valid) and `--image` on the file `image prepare` printed (13 valid, `hello-copy`, `fetched-https`) pass. version `0.0.0-dryrun`. Kernel sha256 6777d734, not this host's c149b762 |

Note on case 2's `image verify`: its 6 `missing` lines are all files of worktrees other sessions
removed (buildwarden `driver-selection`, `explicit-build-input`, `pin-63ff63c`). Every existing
file is `ok`, and the later verifies (cases 5, 11 and the build link's) exit 0.

## End state

- `sudo systemctl restart warden-firecracker.service` exit 0, 64 wfc links (16 slots, as
  found).
- `sudo dist/warden doctor --driver firecracker` ends `ok`.
- firewalld is inactive and disabled.
- No Firecracker processes or work directories are left, and the relay cache has 3 entries.

Not run: nothing.
