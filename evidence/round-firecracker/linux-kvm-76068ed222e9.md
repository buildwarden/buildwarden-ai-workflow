# round-firecracker: validate/linux-kvm at buildwarden-driver-firecracker 76068ed222e9 (PR 13)

Session `linux-amd64-tester1.attended-20261226T223641Z`, run unattended on the coordinator's request, 2027-01-01
14:55 to 16:12Z, on `buildwarden-linux-kvm-tester1`: Ubuntu 24.04, Linux 6.8.0-155, 2 vCPU, 8 GB, KVM, Firecracker
v1.18.0 in /usr/local/bin, firewalld installed (inactive), go1.27.5. The head is
`76068ed222e90777660edd74e774fa1f335d7a95`, in a detached, clean worktree, still the branch's head at the end
(`git ls-remote`). No other `warden-driver-firecracker` on `PATH`.

- `make build` exit 0 (`dist/warden`, `dist/warden-driver-firecracker`); `GOFLAGS=-count=1 make test` exit 0.
- `dist/warden` is warden at the kit pin: `go version -m` gives `mod github.com/buildwarden/buildwarden
  v0.7.0-dev.11`. Its `--version` says `dev`, as `make build` stamps none. The released `warden` 0.7.0-dev.11
  (`buildwarden_0.7.0-dev.11_linux_amd64.tar.gz`, sha256 `b8bc53a0…2ae3f8`, as in the release's `checksums.txt`;
  `warden --version`: `warden version 0.7.0-dev.11`) also ran the release's file (case 11, last part).
- Relay `1.0.0-dev.2`: every build at the head ran it. 56 of the 60 `relay.log`s with a start line have
  `relay 1.0.0-dev.2 started: mode vm`; the 4 others are case 9's merge-base builds (`1.0.0-dev.1`, that commit's
  default), and case 7's copy never starts. Its first download printed `Downloading relay 1.0.0-dev.2 from
  https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/` (cases 6 and 11).
- The release's file: the artifact `release` of the dry run 53152536456 (`release`, pull_request, success) at this
  head, by `gh run download 53152536456 -n release -D release`, `chmod +x`.
  `warden-driver-firecracker-linux-amd64` sha256 `8ba9e81d…ee7ea`.

What ran as root: `warden setup --driver firecracker --slots 2` (case 1), `warden doctor` (cases 1 and the end),
`dist/build-link` (case 5, which runs setup, changes and undoes the slots' state and firewalld as its cases say),
`kill` of the build's processes (case 3), and `systemctl restart warden-firecracker.service` (the end). Scripts and
logs: `.scratch/session-rfc` (on the machine). The first run of the scripts was stopped by the session's 30-minute
limit inside case 4's suite (`signal: terminated`); cases 1 to 3 had finished, and the suite and everything after
it ran again from the start of case 4.

## Result: pass

| Case | Result |
|---|---|
| 1 Setup and doctor | `sudo dist/warden setup --driver firecracker --slots 2` exit 0: `firecracker: 2 slot(s) for jeff`, `slots numbered 2 and up removed: 14`; wfc links 64 → 8. `doctor --driver firecracker` as root and as the user: exit 0, ends `ok`. `driver list`: `firecracker dev .../round-firecracker/dist/warden-driver-firecracker beside warden`. |
| 2 Builds | Direct boot: SUCCEEDED, 7 signatures valid. `image prepare --driver firecracker` printed `.../firecracker/images/ubuntu_24_04-8b30889c4dd7.raw`; the build with `--image` on it SUCCEEDED (`hello-copy`, `fetched-https`); `inspect --verify-disks` exit 0, 13 signatures valid, the disk `[ok]`. `image list` the same two files before and after. `--dockerfile` refused (`Dockerfile (--dockerfile) is a Containerfile, which builds only in a container ...`), and so is a directory with a `Dockerfile` and `build.sh` and nothing named (`nothing names what to build in vm:linux/amd64`): no Firecracker started, no output directory. `image verify`: see below. |
| 3 Ends | SIGINT exit 130, SIGTERM 1, VMMs killed 1 (`the relay VM stopped (firecracker signal: killed)`). `kill -9` warden: the driver tore down by itself. `kill -9` of the driver: warden reaped, exit 1. Driver `kill -STOP` and warden killed: `clean --driver firecracker` exit 0, `Removed firecracker work dir ...`, `Removed 3 resource(s).`; the second `Nothing to clean.` `--keep-vms`: exit 0, `left VMs running on slot 0 (relay …, build …)`; after the driver ended, 1 firecracker (the relay) and the work dir; `clean` removed both (`Removed 2 resource(s).`). After each: no firecracker, no work dir. |
| 4 The suite | `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--image <case 2's file> --exit-script $S/exit.sh"` (`exit.sh` = `reboot -f`) exit 0 in 411 s: 37 `ok`, `guest linux: pass`; skips: images by name, probes, an image to come (the driver lists no images), ext (not listed), shell (`capabilities.shell` false). |
| 5 The build link | `make build-link`, then `sudo dist/build-link -out $S/bl` on 2 slots, none in use, firewalld installed: exit 0, 21 pass, none fail or not run (1, 2, `2 upstream-allow`, 3 for disk and direct; 4.1 to 4.13; end). In case 2 the host's private address and `169.254.169.253` through the relay are `502`; with `upstream_allow` the metadata address is carried (`404` from it) and the host's addresses stay `502`. |
| 6 The relay's release | With `~/.cache/warden/relay` moved aside: the first build says `Downloading relay 1.0.0-dev.2 ...`, the second does not; both inspect valid. `relay.log`: `relay 1.0.0-dev.2 started: mode vm`, `<claim token>` twice; the 64-character token read from `relay.json` during a build appears in neither `relay.log` nor the build's output. Clock: the `started` line's relay time 15:38:07.030Z, the host's 15:38:08.174Z (1.1 s). `relay_source` = a local `gh release download v1.0.0-dev.2` copy with `relay_verify = "manifest"` builds; with a wrong `sha256:` it is refused (`the relay's manifest ... has SHA-256 6b330e53…, not the 0000…`) with no Firecracker. The cache was put back. |
| 7 A relay VM that does not boot | A copy with an empty `linux-vm_amd64_initramfs`: exit 1 in 2 s, `the relay exited before it was claimed: the relay VM stopped (firecracker exit status 1)`, with the console's last lines (`Cannot load initrd due to an invalid memory configuration`) and `its console is in .../o7e/relay.log`; no firecracker after; a default build then `starting relay on slot 0` and passes. |
| 8 The relay VM's size | Default: `machine-config` `vcpu_count 1, mem_size_mib 512` (2-CPU host); `relay_memory_mb = 1024`, `relay_cpus = 2`: `2, 1024`, and the build passes. 256 MiB refused (`below the floor of 512 MiB, which the relay release 1.0.0-dev.2 ... states`), 33 CPUs refused (`more than the 32 CPUs that Firecracker gives a VM`), each with no Firecracker; `relay_cpus = 0` fails `doctor` (`below the floor of 1`). |
| 9 Timing (no limit) | A direct-boot `true`, `time -p` real, after one uncounted: merge base `01b441f0a6aa` (worktree, `make build` exit 0): 8.97, 8.98, 9.22 s (uncounted 10.75); head: 8.71, 8.93, 8.69 s (uncounted 9.24). |
| 10 One file | The driver copied alone, warden in another directory, no `go` on `PATH`: `doctor` ends `ok` (`ok guest files`); a direct boot (7 valid) and one in case 2's image (13 valid) pass; `driver.json` names the copy, its directory holds one file. Digests: `vmlinux` `05f6fbe2…` in both records, `initramfs.cpio.gz` `9b86a585…` in the direct one, `warden-io` `ace6d6c2…` in both. With the four junk files and a `go.mod` declaring buildwarden above: both pass, the same digests. `image verify` then exit 0, the two images `ok`, no work directory named. Plain `go build`: `doctor` `FAIL guest files` and the build refused, each with `this warden-driver-firecracker was built without its guest files` and `to fix: build it with 'make build' ...`; no Firecracker. |
| 11 A release's file | `go tool driver-release check release/registry-entry-firecracker-linux-amd64.json release/warden-driver-firecracker-linux-amd64`: `ok, the digest, the platform and the statement; describe was run`. Alone as `warden-driver-firecracker`: `make driver-conformance DRIVER=<it> DRIVER_CONFORMANCE_FLAGS="--tier static"` exit 0. First on `PATH`, no `go`, `dist/warden` in another directory: `doctor` ends `ok`; `image prepare` printed the same file; the direct boot (kernel `Linux version 0.0.0-dryrun.1.191 (runner@ip-10-0-131-126)`, GitHub's) and the Ubuntu build pass, 7 and 13 signatures valid; neither record holds this host's `vmlinux` digest. The same two builds with the released `warden` 0.7.0-dev.11 instead, the relay cache moved aside: `Downloading relay 1.0.0-dev.2`, both SUCCEEDED, inspect valid; the cache put back. |

**Case 2's `image verify`** exit 1 at 15:18Z: both images of this round `ok`, and two `missing` records of
`.scratch/buildwarden/buildwarden/pin-b754505/dist/firecracker-{vmlinux,build-initramfs.cpio.gz}`, a worktree of
an earlier round on this machine since removed. Nothing of this head. The same command in case 10 (`image verify
--driver firecracker`, 15:43Z) exit 0, with only the two images, both `ok`.

## The end

`sudo systemctl restart warden-firecracker.service` exit 0, wfc links 64 (16 slots), `sudo dist/warden doctor
--driver firecracker` exit 0, ends `ok`; firewalld as found (inactive, disabled); no firecracker, no work dir. The
relay cache is as found. Worktree `rfc-mergebase` and the scratch directories stay on the machine.
