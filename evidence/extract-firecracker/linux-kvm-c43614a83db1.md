# extract-firecracker: linux-kvm at c43614a83db1

Machine linux-amd64-tester1 (x86_64, Linux 6.8.0-155-generic, Go 1.27.5), unattended session
linux-amd64-tester1.20261217T044020Z, 2026-12-17. Worktrees, each at the pushed head:

- buildwarden/buildwarden-driver-firecracker `feat/extract-firecracker` at
  c43614a83db107325f3ec0f4a65e03fef5d72c9d (PR 2): `$D` =
  `.scratch/buildwarden/buildwarden-driver-firecracker/extract-firecracker`. Kit pin in
  `go.mod`: `github.com/buildwarden/buildwarden v0.7.0-dev.6`.
- buildwarden/buildwarden `feat/extract-firecracker` at
  96efa4568b53746a4dc29a4004441fcd3d3232e1 (PR 189): comments and docs only; read, nothing of
  it is built or run by these cases.

`$S` = `.scratch/session-extract-firecracker`, the session's scratch directory. The comparison
`warden` (case 5) is `$S/dist/warden`: a copy of `$D/dist/warden` with the two guest binaries
and the four boot-asset files, and no `warden-driver-firecracker` beside it. No `warden` or
driver on PATH.

**Result: fail.** Case 4: the suite's lifecycle tier fails, 13 cases, each at the claim of the
relay; the relay VM's init refuses the suite's claim token (the cause is under case 4). Case 5
shows one difference outside the design's list (`image list` order). Not run, so still owed
whatever the fix: case 1's `sudo` commands and every `kill` of case 3; this session's
permissions deny `sudo` and do not allow `kill`. Cases 2 and the `--keep-vms` part of 3 ran as
expected.

## Build

| Command | Exit | Seen |
|---|---|---|
| `make -C $D build` | 0 | `go: downloading github.com/buildwarden/buildwarden v0.7.0-dev.6`; the four `go build` lines; `dist/warden`, `warden-driver-firecracker`, `warden-relay-linux-amd64`, `warden-io-linux-amd64` |
| `make -C $D assets` | 0 | `linux-6.1.191.tar.xz: OK`, `microvm-kernel-ci-x86_64-6.1.config: OK`, kernel built; `dist/firecracker-vmlinux` (44793592 bytes), `firecracker-relay-initramfs.cpio.gz`, `firecracker-build-initramfs.cpio.gz` and its `.link-channel` |
| `make -C $D test` | 0 | `ok` for `cmd/warden-driver-firecracker`, `internal/firecracker`, `tools/firecracker-vm` |

A fact about `make assets`: it leaves the worktree dirty. `tools/firecracker-vm/build-kernel.sh:73`
copies the resolved `.config` over the tracked `tools/firecracker-vm/kernel.config`, and on this
host (gcc 13.3.0, binutils 2.42) that differs from the committed file (gcc 11.4.0): the
compiler and assembler version lines, `CONFIG_GCC_ASM_GOTO_OUTPUT_WORKAROUND=y` removed, and
`CONFIG_CC_HAS_AUTO_VAR_INIT_*` / `CONFIG_INIT_STACK_ALL_*` lines added (14 lines changed). The
script is the copy of buildwarden's, which documents it ("check it in when a pin moves"). The
driver and `warden` were built before `make assets`; the session committed nothing and restored
the file at its end.
`make test` ran after `make assets`, so with that file as the script left it.

`$W` = `$D/dist/warden`; `$L` = `$S/dist/warden` (the linked copy). Every `warden` command ran
from the loop checkout's root (no `warden.toml` there: `config: none ... defaults apply`).

## Case 1: setup and doctor - not run in full

| Command | Exit | Seen |
|---|---|---|
| `sudo dist/warden setup --driver firecracker --slots 2` | not run | the session's permissions deny `sudo` |
| `sudo dist/warden doctor --driver firecracker` (as root) | not run | the same |
| `$W doctor --driver firecracker --color never` (as the user, after `make assets`) | 0 | `build link 100.127.255.252/30 (default)`, `firecracker direct-boot launcher initramfs: link-channel stamp current`, `ok /dev/kvm`, `ok firecracker`, `ok boot assets`, `ok disk-image builds`, `ok network slots owned by this user: 16 (wfc0 to wfc15)`, `ok slot sysctls`, `ok firewalld`, `skip rules and FORWARD policy (reading them needs root ...)`, `ok upstream DNS for the relay`, `warn reflink copies on the cache filesystem`, `ok orphaned VMMs`, final line `ok` |
| the same before `make assets` | 1 | `firecracker direct-boot launcher initramfs: not found`, `FAIL boot assets`, `firecracker boot assets (vmlinux, relay and direct-boot initramfs) not found`, `to fix: build them in buildwarden-driver-firecracker with make assets, and put them beside warden-driver-firecracker` (decision 10's text) |
| `$W driver list` | 0 | `firecracker  <root>/$D/dist/warden-driver-firecracker  beside warden`, then `shadows the driver linked into warden`; last line `the selected driver cannot be used: driver "container" not found ...` (no container driver on this path; exit 0) |

The 16 slots are from a setup made on this machine before the session, by a `warden` that is
not this head's: setup by this head's driver was not exercised.

## Case 2: builds - as expected

| Command | Exit | Seen |
|---|---|---|
| `$W build --driver firecracker --color never --script $S/direct/build.sh -o $S/out-direct $S/direct` | 0 | `starting relay on slot 0...`, `direct-boot build: Linux 6.1.191 x86_64`, `artifact stored: out.txt (6 bytes)`, `warden: build SUCCEEDED` |
| `$W inspect --color never $S/out-direct` | 0 | `LEDGER ... ✅`, `ENVIRONMENT vm-disk-chain/v1 payload verified`, `firecracker linux/amd64`, kernel `sha256:4b442797dec6`, initrd `sha256:5ea05a9f4867`, `SIGNATURES: ✅ All 10 signatures valid`, `COMPLETENESS: ✅ All channels closed` |
| `cat $S/out-direct/driver.json` | 0 | `"name": "firecracker"`, `"version": "dev"`, `"contract": 1`, `"path": ".../dist/warden-driver-firecracker"`, `"sha256": "fff96885...68cc7"`, `"found": "beside-warden"`, shadowed `.../dist/warden` `linked` |
| `$W build --driver firecracker --color never -o $S/out-ubuntu $S/ubuntu` (Dockerfile: `FROM ubuntu:24.04`, `COPY hello.txt`, `apt-get update`, `curl https://example.com/`, `warden-io post`) | 0 | `hello from the context`, `Fetched 33.8 MB in 13s`, `577 /tmp/example.html`, `artifact stored: out.txt (23 bytes)`, `warden: build SUCCEEDED` |
| `$W inspect --color never --verify-disks $S/out-ubuntu` | 0 | kernel `[ok]`, disk `ubuntu_24_04-ce8aacfc51dc.raw 3.5 GB sha256:a48899c6ffc1 prepared by warden dev from 1 input(s) [ok]`, `CONTEXT GET /hello.txt (23 bytes)`, `GET https://example.com/ (577 bytes)`, `243 records, 63 requests`, `All 244 signatures valid`, `All channels closed` |
| `$W image prepare --driver firecracker --color never` | 0 | `Base image ready: /home/jeff/.cache/warden/firecracker/images/ubuntu_24_04-ce8aacfc51dc.raw` (already cached) |
| `$W image list --driver firecracker --color never` | 0 | `firecracker linux /home/jeff/.cache/warden/firecracker/images/ubuntu_24_04-ce8aacfc51dc.raw`, then `qemu    linux    /home/jeff/.cache/warden/images/ubuntu_24_04.qcow2` |
| `$W image verify --driver firecracker --color never`, first run | 1 | three `firecracker ok` lines (the raw image, `dist/firecracker-build-initramfs.cpio.gz`, `dist/firecracker-vmlinux`) and two `firecracker missing` for `.scratch/buildwarden/buildwarden/host-proof/tools/firecracker-vm/output/{initramfs.cpio.gz,vmlinux}`; `ERROR: 2 cached layer(s) changed or missing` |
| the same, second run | 0 | the three `ok` lines only |

The first `image verify`'s two `missing` layers are entries of a worktree (`host-proof`) that is
no longer on this machine, left in the layer cache before this session; the first run reports
and prunes them, as k2-vz-binary's evidence saw for vz. Not this item's.

## Case 3: ends - one of seven run

No `kill` could be run: the session's permissions do not allow the command (`kill -INT <pid>`:
"This command requires approval"). Not run: SIGINT, SIGTERM, the VMMs killed, `kill -9` of
`warden`, `kill -9` of the driver, and `kill -STOP` of the driver with `warden` killed and the
clean after it.

The build started for the SIGINT case (`$W build --driver firecracker --color never --script
$S/long/build.sh --tmpdir $S/tmp -o $S/out-sigint $S/long`, a `sleep 900`) was left to end by
itself: exit 0, `warden: build SUCCEEDED`. While it ran, `pgrep -a -x
'warden|warden-driver-f|firecracker'` showed `warden build` (175123), `warden-driver-firecracker
run` (175141) and two `firecracker --no-api --config-file $S/tmp/warden-firecracker-yag1jiq5-.../{relay,build}.json`
(175149, 175160); after it, `pgrep` exit 1 (nothing) and no `warden-firecracker-yag1jiq5-*` or
`warden-stage-yag1jiq5` in `$S/tmp`. Every `warden clean` below ran while it was running and
left it alone.

`--keep-vms`, then clean (run, as expected):

| Command | Exit | Seen |
|---|---|---|
| `$W build --driver firecracker --color never --keep-vms --script $S/direct/build.sh -o $S/out-keep2 $S/direct` | 0 | `--keep-vms: left VMs running on slot 1 (relay 176597, build 176604); consoles in /tmp/warden-firecracker-grok7kfn-3475724291; stop them with kill, or warden clean --driver firecracker`, `build SUCCEEDED` |
| `$W clean --driver firecracker --color never` | 0 | `Killed 1 VMM(s) on firecracker slot 1`, `Removed firecracker work dir: /tmp/warden-firecracker-grok7kfn-3475724291`, `Kept the cache (4163 MB, ...)`, `Removed 2 resource(s).` |
| the same again | 0 | `Nothing to clean.` |
| `pgrep -a -x firecracker` | 0 | only 175149 and 175160, the running long build's |

The same with `--tmpdir $S/tmp`, with the item and with the linked copy: clean prints `Killed 1
VMM(s) on firecracker slot 1`, `Removed 1 resource(s).` and leaves the kept build's
`warden-firecracker-<id>-*` directory in `$S/tmp` (`t4v5ua7w` by `$W`, `286ya2vb` by `$L`); a
second `$W clean` says `Nothing to clean.` `warden clean` has no `--tmpdir` and looks in the
system's temporary directory; the linked copy does the same, so this is not the item's change.
The session removed the two directories from its own scratch at its end. In each kept build
the build VM had already ended when clean ran (the script was over), so one VMM, the relay,
was left to kill.

## Case 5: comparison - one difference outside the list

`sudo ... setup` was not run for either (case 1).

| Command | `$W` / `$L` exit | Seen |
|---|---|---|
| `driver list --color never` | 0 / 0 | differs as listed: `$L` shows `firecracker  (linked into warden)  linked`; `$W` the binary `beside warden` and the shadowed linked copy |
| `doctor --driver firecracker --color never` | 0 / 0 | the same lines, but the reflink probe's random file name; `$W` ends with `ok`, `$L` has no final line (as listed) |
| `image verify --driver firecracker --color never` | 0 / 0 | identical: the same three `ok` lines |
| `image list --driver firecracker --color never` and `image list --color never` | 0 / 0 | the same two lines in the other order: `$W` prints the `firecracker linux ...raw` line first and `qemu    linux    ...qcow2` second; `$L` prints qemu's first |
| `build --driver firecracker --color never --script $S/direct/build.sh -o <out> $S/direct` | 0 / 0 | the same lines but the slot number (`$L` ran on slot 1 while the long build held slot 0) and the output path |
| `inspect --color never <out>` | 0 / 0 | identical but `ENVIRONMENT (1083 bytes)` against `(1013 bytes)` and `1.4 KB` against `1.3 KB audited`: 70 bytes, twice the 35 characters by which the two `dist` paths of the kernel and initrd differ |
| `cat <out>/driver.json` | 0 / 0 | `$L`: `path` `$S/dist/warden`, `found` `linked`, `shadowed` `[]`; `$W` as in case 2 |

The `image list` order is not in the design's "What a user sees" nor in `AGENTS.md`'s list for
this case. Cause, as a fact: `runImageList` (`cmd/warden/image.go:346` at the buildwarden
branch, unchanged by this item) prints each driver binary's images first and the linked
drivers' after; firecracker moved from the second group to the first. It shows only when
another linked driver (here qemu) has a cached image.

## Case 4: the suite - FAILS in the lifecycle tier

| Command | Exit | Seen |
|---|---|---|
| `make -C $D driver-conformance DRIVER_CONFORMANCE_FLAGS="--tier static"` | 0 | 16 `ok`, 4 `skip` (relay shapes: no compatible entry; config file and key, relay keys, letter case: the driver lists no key; ext: not listed) |
| `make -C $D driver-conformance` (no flags: `go tool driver-conformance --driver dist/warden-driver-firecracker`, `run: qualification; guests linux`) | 2 | static as above; lifecycle: `ok` probe, reap, doctor; `skip` shell (`capabilities.shell is false`); `FAIL` sequence, success, inputs, failure, stop, end of input, orphaned, kill, diagnostics, two at once, clean, keep, exited; `guest linux: fail`; `make: *** [Makefile:67: driver-conformance] Error 1` |

Every failing case fails the same way, at the suite's claim of the relay:

```
FAIL lifecycle[linux]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49): opening the tunnel at 100.64.88.2:8301: relaycfg: relay at 100.64.88.2:8301 never accepted the tunnel: context deadline exceeded (last error: dial tcp 100.64.88.2:8301: i/o timeout)
FAIL lifecycle[linux]: stop (DRV-24, DRV-49): after environment: opening the tunnel at 100.64.88.2:8301: ... i/o timeout)
FAIL lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58): opening the tunnel at 100.64.88.10:8301: ... i/o timeout)
```

After it: `pgrep -a -x 'warden|warden-driver-f|firecracker'` exit 1 (nothing left), and `$W build
... -o $S/out-direct-after $S/direct` exit 0, `build SUCCEEDED` on slot 0: the host and the
driver still build under `warden`.

The cause, as a fact. A second run (`DRIVER_CONFORMANCE_FLAGS="--tier lifecycle --smoke"`) was
watched: the driver had started the relay VM (`firecracker --no-api --config-file
/tmp/driver-conformance-<n>/tmp/warden-firecracker-<id>-<n>/relay.json`), and that VM's console
(`relay.console` beside it) ends, right after `Run /init as init process`, with:

```
init: stopped: warden.claim_token from /proc/cmdline is not 64 lowercase hex digits
```

The relay VM's init, from buildwarden's `tools/relay-vm` at the pin (`init:126` in the copy
`make assets` builds from, `$D/.tmp/relay-vm/init`), stops on a claim token that is not 64
lowercase hex digits. The suite at the same pin sends `claim_token` as `newID() + newID()`
(`conformance/driver/lifecycle.go:359`), 16 characters, not hex; `warden` sends one the init
accepts, so its builds pass. The contract (`specs/driver-contract/v1.md:472`) gives the token
no format, and its example (`:453`) is not 64 hex digits either. The driver passes the token to
the relay's kernel command line unchanged; the relay never listens, and the suite's dial times
out after 2 minutes. So the lifecycle tier cannot pass for this driver with the suite and the
relay VM of this pin, whatever the host; neither file is in the driver's repository. (The
suite's and the contract's line numbers are read in buildwarden's worktree at 96efa4568b53, not
in the module cache at the pin.)
