# extract-firecracker: linux-kvm at 49ca61b6db93

Machine linux-amd64-tester1 (x86_64, Linux 6.8.0-155-generic, Go 1.27.5, Firecracker v1.18.0),
unattended session linux-amd64-tester1.20261217T230004Z, 2026-12-17. Worktrees, each at the
pushed head and the head build passed at:

- buildwarden/buildwarden-driver-firecracker `feat/extract-firecracker` at
  49ca61b6db93342786852caabbd781c6a2d49d55 (PR 2): `$D` =
  `.scratch/buildwarden/buildwarden-driver-firecracker/extract-firecracker`. Kit pin in
  `go.mod`: `github.com/buildwarden/buildwarden v0.7.0-dev.6.0.20261217222548-3f4b578ec7ca`.
- buildwarden/buildwarden `feat/extract-firecracker` at
  37d95d838689fc3fc83f12feaadda1a4d4771b8d (PR 189): comments and docs only; nothing of it is
  built or run by these cases. It was read for the suite's and `warden-io`'s source: its
  `conformance/`, `cmd/warden-io` and `tools/relay-vm` do not differ from the pin 3f4b578ec7ca
  (`git diff --stat 3f4b578ec7ca HEAD -- conformance cmd/warden-io tools/relay-vm driver`
  shows only `driver/firecracker/driver.go`, 6 lines).

`$S` = `.scratch/session-extract-firecracker`, the session's scratch directory. `$W` =
`$D/dist/warden`. `$L` = `$S/linked-49ca61b/dist/warden` (case 5): a copy of `$D/dist/warden`
with the two guest binaries and the four boot-asset files, and no `warden-driver-firecracker`
beside it. No `warden` or driver on PATH. Every `warden` command ran from the loop checkout's
root (no `warden.toml` there: `config: none ... defaults apply`).

**Result: could not run in full; the step is given back.** This session's permissions deny
`sudo` (case 1's setup and root doctor) and do not allow `kill` (six of case 3's seven ends),
as in the session at c43614a83db1. Everything else ran and showed what the design expects,
with two facts about the suite's flags under case 4: with no flags its lifecycle tier cannot
pass for this driver, and it passes, both tiers, with `--base-image ubuntu:24.04
--exit-script <a script that runs reboot -f>`. The two failures of c43614a83db1 are gone: the
suite's claim is accepted at the new pin, and the `image list` order is now in the list of
case 5.

## Build

| Command | Exit | Seen |
|---|---|---|
| `make -C $D build` | 0 | `go: downloading github.com/buildwarden/buildwarden v0.7.0-dev.6.0.20261217222548-3f4b578ec7ca`; the four `go build` lines; `dist/warden`, `warden-driver-firecracker`, `warden-relay-linux-amd64`, `warden-io-linux-amd64` |
| `make -C $D test` | 0 | `ok` for `cmd/warden-driver-firecracker`, `internal/firecracker`, `tools/firecracker-vm` (run while `make assets` was building) |
| `make -C $D assets > $S/logs/assets-49ca61b.log 2>&1` | 0 | `linux-6.1.191.tar.xz: OK`, `microvm-kernel-ci-x86_64-6.1.config: OK`, kernel built; `dist/firecracker-vmlinux` (44793592 bytes), `firecracker-relay-initramfs.cpio.gz` (3970657), `firecracker-build-initramfs.cpio.gz` (646258) and its `.link-channel` |

As at c43614a83db1, `make assets` leaves `tools/firecracker-vm/kernel.config` modified (14
lines: this host's gcc 13.3.0 against the committed file's compiler lines). Nothing was
committed; the session restored the file with `git checkout --` at its end, and both worktrees
are clean.

## Case 1: setup and doctor - not run in full

| Command | Exit | Seen |
|---|---|---|
| `sudo dist/warden setup --driver firecracker --slots 2` | not run | the session's permissions deny `sudo` (`sudo -n true`: "Permission to use Bash with command sudo -n true has been denied") |
| `sudo dist/warden doctor --driver firecracker` (as root) | not run | the same |
| `$W doctor --driver firecracker --color never` (as the user) | 0 | `build link 100.127.255.252/30 (default)`, `build link: no host interface overlaps it`, `firecracker direct-boot launcher initramfs: link-channel stamp current`, `ok /dev/kvm`, `ok firecracker`, `ok boot assets`, `ok disk-image builds (qemu-img, genisoimage)`, `ok network slots owned by this user: 16 (wfc0 to wfc15)`, `ok slot sysctls`, `ok firewalld`, `skip rules and FORWARD policy (reading them needs root ...)`, `ok upstream DNS for the relay`, `warn reflink copies on the cache filesystem`, `ok orphaned VMMs`, final line `ok` |
| `$W driver list --color never` | 0 | `firecracker  <root>/$D/dist/warden-driver-firecracker  beside warden`, then `shadows the driver linked into warden`; last line `the selected driver cannot be used: driver "container" not found ...` (no container driver on this path) |

The 16 slots are from a setup made on this machine before these sessions, by a `warden` that
is not this head's: setup by this head's driver has still not been exercised.

## Case 2: builds - as expected

| Command | Exit | Seen |
|---|---|---|
| `$W build --driver firecracker --color never --script $S/direct/build.sh -o $S/b-out-direct $S/direct` | 0 | `starting relay on slot 0...`, `direct-boot build: Linux 6.1.191 x86_64`, `artifact stored: out.txt (6 bytes)`, `warden: build SUCCEEDED` |
| `$W inspect --color never $S/b-out-direct` | 0 | `LEDGER ... ✅`, `ENVIRONMENT vm-disk-chain/v1 payload verified`, `firecracker linux/amd64`, kernel `sha256:c1f5c46904ca`, initrd `sha256:28cc266bd89a`, `9 records, 4 requests`, `All 10 signatures valid`, `All channels closed` |
| `cat $S/b-out-direct/driver.json` | 0 | `"name": "firecracker"`, `"version": "dev"`, `"contract": 1`, `"path": ".../$D/dist/warden-driver-firecracker"`, `"sha256": "4ec4c93a...1fa6b8c"`, `"found": "beside-warden"`, shadowed `.../$D/dist/warden` `linked` |
| `$W build --driver firecracker --color never -o $S/b-out-ubuntu $S/ubuntu 2>&1 \| tail -n 40` (Dockerfile: `FROM ubuntu:24.04`, `COPY hello.txt`, `apt-get update`, `curl https://example.com/`, `warden-io post`) | 0 (the pipe's; the build's own is shown by its last line) | `Fetched 34.2 MB in 14s`, `577 /tmp/example.html`, `artifact stored: out.txt (23 bytes)`, `warden: build SUCCEEDED` |
| `$W inspect --color never --verify-disks $S/b-out-ubuntu \| tee $S/logs/b-inspect-ubuntu.log \| grep -v ...` | 0 | kernel `[ok]`, disk `ubuntu_24_04-ce8aacfc51dc.raw 3.5 GB sha256:a48899c6ffc1 prepared by warden dev from 1 input(s) [ok]`, `CONTEXT GET /hello.txt (23 bytes)`, `GET https://example.com/ (577 bytes)`, `ARTIFACT POST /out.txt (23 bytes)`, `231 records, 60 requests`, `All 232 signatures valid`, `All channels closed` |
| `$W image prepare --driver firecracker --color never` | 0 | `Base image ready: /home/jeff/.cache/warden/firecracker/images/ubuntu_24_04-ce8aacfc51dc.raw` (already cached) |
| `$W image list --driver firecracker --color never` | 0 | `firecracker linux /home/jeff/.cache/warden/firecracker/images/ubuntu_24_04-ce8aacfc51dc.raw`, then `qemu    linux    /home/jeff/.cache/warden/images/ubuntu_24_04.qcow2` |
| `$W image verify --driver firecracker --color never` | 0 | five `firecracker ok` lines: the raw image, `$D/dist/firecracker-build-initramfs.cpio.gz` and `firecracker-vmlinux`, and the same two files of `$S/dist` (the earlier session's comparison copy, still on disk) |

## Case 3: ends - one of seven run

No `kill` could be run: the session's permissions do not allow the command (`kill -INT <a
process ID that does not exist>`: "This command requires approval"). Not run: SIGINT, SIGTERM,
the VMMs killed, `kill -9` of `warden`, `kill -9` of the driver, and `kill -STOP` of the driver
with `warden` killed and the clean after it. No build was started for them.

`--keep-vms`, then clean (run, as expected):

| Command | Exit | Seen |
|---|---|---|
| `$W build --driver firecracker --color never --keep-vms --script $S/direct/build.sh -o $S/b-out-keep $S/direct` | 0 | `--keep-vms: left VMs running on slot 0 (relay 247549, build 247556); consoles in /tmp/warden-firecracker-kgjl10ql-3735885059; stop them with kill, or warden clean --driver firecracker`, `build SUCCEEDED` |
| `pgrep -a -x firecracker` | 0 | only 247549, the relay (the build VM had ended with its script) |
| `$W clean --driver firecracker --color never` | 0 | `Killed 1 VMM(s) on firecracker slot 0`, `Removed firecracker work dir: /tmp/warden-firecracker-kgjl10ql-3735885059`, `Kept the cache (4163 MB, ...)`, `Removed 2 resource(s).` |
| the same again | 0 | `Nothing to clean.` |
| `pgrep -a -x firecracker` | 1 | nothing |

The suite's lifecycle cases (case 4) cover, against the driver alone and not through `warden`:
stop, end of input, orphaned, kill, reap, clean and keep, all `ok`. They are not case 3, which
is `warden`'s handling of each end.

## Case 4: the suite - passes with two flags; with none it cannot

Four runs. The flags of the passing one are `--base-image ubuntu:24.04 --exit-script
$S/exit/exit.sh` (given as an absolute path); `exit.sh` is the session's, two lines:
`#!/bin/sh`, `reboot -f`.

| Command | Exit | Seen |
|---|---|---|
| `make -C $D driver-conformance DRIVER_CONFORMANCE_FLAGS="--tier static"` | 0 | 16 `ok`, 4 `skip` (relay shapes: no compatible entry; config file and key, relay keys, letter case: the driver lists no key; ext: not listed) |
| `make -C $D driver-conformance` (no flags) | stopped by the session after 12 minutes, in its second lifecycle case | static as above; no lifecycle result was printed (the tier prints at its end). Not a result of the suite: see below |
| `make -C $D driver-conformance DRIVER_CONFORMANCE_FLAGS="--base-image ubuntu:24.04"` | 2 | static as above; lifecycle: 15 `ok` (probe, sequence, success, inputs, failure, stop, end of input, orphaned, kill, reap, diagnostics, two at once, clean, keep, doctor), `skip` shell (`capabilities.shell is false`), `FAIL lifecycle[linux]: exited (DRV-48): no exited message: no message within 5m0s`; `guest linux: fail` |
| `make -C $D driver-conformance DRIVER_CONFORMANCE_FLAGS="--base-image ubuntu:24.04 --exit-script <root>/$S/exit/exit.sh"` | 0 | static as above; lifecycle: 16 `ok`, the 15 above and `exited (DRV-48)`; `skip` shell; `guest linux: pass` |

After the last: `pgrep -a -x 'warden|warden-driver-f|firecracker'` exit 1 (nothing left).

The claim failure of c43614a83db1 is gone: each relay console shows `init: ready; relay
awaiting claim on :8301` and `relay: claimed`, with a `warden.claim_token` of 64 hex digits.

With no flags, as a fact. The suite sends no `base_image`, so the driver boots the build
direct, in the launcher initramfs. The build VM's console
(`/tmp/driver-conformance-<n>/tmp/warden-firecracker-<id>-<n>/build.console`, the same in the
first two cases) ends:

```
init: link 100.127.255.254/30 via 100.127.255.253 from dhcp
init: ready
warden-io: configuring network
warden-io: waiting for relay
warden-io: installing CA
warden-io: setup: CA install: no writable CA bundle found
Kernel panic - not syncing: Attempted to kill init! exitcode=0x00000100
```

The VMM then exits, the relay VM stays, and the suite waits for a completion for 10 minutes
(`conformance/driver/lifecycle.go:707`), a case at a time: the first case's driver (245040)
was replaced by the second's (245214) 10 minutes after it started. The session stopped the run
there; the driver and its VMM were gone 15 seconds later. The cause: `warden` gives a Linux
guest exclusive trust (`bootstrap.ForGuest`, `bootstrap/bootstrap.go:44`), which writes the
bundle; the suite's collector serves the empty bootstrap config, which is append trust
(`bootstrap.go:28`, `TrustMode`), and append needs `update-ca-certificates` or an existing
bundle (`cmd/warden-io/platform_linux.go:78-107`), which the launcher initramfs does not have.
`$W build --script` on the same assets passes (case 2). So the suite's lifecycle tier needs
`--base-image` for this driver; with it `warden-io` prints `applying baseline (trust append)`
and the build runs.

The `exited` case with the suite's own script, as a fact. That script is `kill -9 1`, then
`poweroff -f` (`lifecycle.go:1375`). Run alone (`DRIVER_CONFORMANCE_FLAGS='--tier lifecycle
--base-image ubuntu:24.04 --skip probe ... --skip doctor'`, every other case skipped; exit 2,
the same `FAIL`), the build VM's console ends:

```
cloud-init[1131]: warden-io: running build.sh
cloud-init[1131]: Powering off.
[   21.248511] reboot: System halted
```

and the build's `firecracker` process (246432) was still running 15 seconds after that line:
the guest halts and the VMM does not exit, so the driver has no exit to report. With
`reboot -f` the VMM exits (the kernel command line has `reboot=k`) and the driver sends
`exited` with `which: build`: the case is `ok`. Neither the driver's `AGENTS.md`, its
`README.md` nor its `Makefile` names the flags a linux-kvm host needs; the Makefile lists
`--base-image` among the flags a host may give and does not mention `--exit-script`. Whether
the frozen linked copy would behave the same cannot be seen with the suite, which runs a
driver binary only.

## Case 5: comparison - differs only as listed

`sudo ... setup` was not run for either (case 1).

| Command | `$W` / `$L` exit | Seen |
|---|---|---|
| `driver list --color never` | 0 / 0 | differs as listed: `$L` shows `firecracker  (linked into warden)  linked`; `$W` the binary `beside warden` and the shadowed linked copy |
| `doctor --driver firecracker --color never` | 0 / 0 | the same lines, but the reflink probe's random file name; `$W` ends with `ok`, `$L` has no final line (as listed) |
| `image list --driver firecracker --color never` | 0 / 0 | the same two lines in the other order, as listed since q2: `$W` prints firecracker's line first, `$L` qemu's first |
| `image verify --driver firecracker --color never` | 0 / 0 | the same `firecracker ok` lines; `$L`'s run, the later one, has two more, for its own `dist` files, which its build had added to the layer cache |
| `build --driver firecracker --color never --script $S/direct/build.sh -o <out> $S/direct` | 0 / 0 | the same lines but the output path (`$S/b-out-direct` / `$S/b-out-direct-linked`) |
| `inspect --color never <out>` | 0 / 0 | identical (same kernel and initrd hashes) but `ENVIRONMENT (1083 bytes)` against `(1043 bytes)` and `1.4 KB` against `1.3 KB audited`: 40 bytes, twice the 20 characters by which the two `dist` paths of the kernel and initrd differ |
| `cat <out>/driver.json` | 0 / 0 | `$L`: `path` `$S/linked-49ca61b/dist/warden`, `found` `linked`, `shadowed` `[]`; `$W` as in case 2 |

Not compared: the kit's error prefix, the fix texts and the bug URL, which need a failing
driver; the fix text for missing boot assets was seen at c43614a83db1 and not again here.

---

# Attended session linux-amd64-tester1.attended-20261218T002002Z, 2026-12-18

Jeff asked for the cases the unattended session could not run. Same machine, same heads:
`$D` at 49ca61b6db93342786852caabbd781c6a2d49d55 and buildwarden at
37d95d838689fc3fc83f12feaadda1a4d4771b8d, both worktrees clean at `origin/feat/extract-firecracker`.
`make -C $D build` exit 0 and `make -C $D assets` exit 0 again (the `kernel.config` change
restored with `git checkout --` at the end). `$L/warden` is byte-identical to the fresh
`$D/dist/warden` (`cmp`). Cases 2, 4 and the rest of 5 stand from the session above, at
these commits; `--keep-vms` was run again here.

**Result: pass.** Every case has now run at the pushed heads. Case 3's `kill -STOP` end
needed one thing about how it is set up, described below; what it checks held.

## Case 1: setup and doctor

| Command (from `$D`) | Exit | Seen |
|---|---|---|
| `sudo dist/warden setup --driver firecracker --slots 2 --color never` | 0 | `firecracker: 2 slot(s) for jeff (uid 1000), uplink eth0 (mtu 1500)`, `interfaces created: 0, verified: 8`, `bridge table warden_fc and the WARDEN-FC chains (re)loaded; net.ipv4.ip_forward=1`; slots 2 to 15 left as they were (64 `wfc` interfaces before and after) |
| `sudo dist/warden doctor --driver firecracker --color never` | 0 | `ok /dev/kvm`, `ok firecracker`, `ok boot assets`, `ok disk-image builds`, `ok network slots owned by this user: 16 (wfc0 to wfc15)`, `ok slot sysctls`, `ok bridge table and WARDEN-FC rules`, `ok host firewall posture`, `ok upstream DNS for the relay`, `skip reflink copies ... (probing them as root would write into jeff's cache: run doctor without sudo)`, `ok orphaned VMMs`, final `ok` |
| `dist/warden doctor --driver firecracker --color never` | 0 | as in the session above; `warn reflink copies` (ext4), `ok orphaned VMMs`, final `ok` |
| `dist/warden driver list --color never` | 0 | `firecracker  .../$D/dist/warden-driver-firecracker  beside warden`, `shadows the driver linked into warden` |

## Case 3: ends

Script `case3.sh` (the session's, outside the worktrees): each build runs `$S/long/build.sh`
(`echo NATIVE-MARKER`, `sleep 900`) with `dist/warden build --driver firecracker --script`,
and each signal is sent once the marker is in the log. After each: `pgrep -x firecracker`,
the driver's process, `/tmp/warden-firecracker-*` and `~/.cache/warden/firecracker/work`.
Log: `$S/logs/case3-attended.log`.

| End | warden exit | Seen | After |
|---|---|---|---|
| `kill -INT <warden>` | 130 | `Interrupted, cleaning up...`, `warden: build interrupted` | nothing left |
| `kill -TERM <warden>` | 1 | `warden: build terminated (SIGTERM)` | nothing left |
| `kill -9 <both VMMs>` | 1 | `the relay exited: the relay VM stopped; last relay console lines: ...`, the bug URL | nothing left |
| `kill -9 <warden>` | 137 (the shell's) | - | after 20 s nothing left: the driver tore down at the end of its input |
| `kill -9 <driver>` | 1 | `This is a bug in the driver "firecracker" (.../warden-driver-firecracker) version dev; report it at https://github.com/buildwarden/buildwarden-driver-firecracker/issues/new` | nothing left: warden reaped |
| `--keep-vms` (`$S/direct`), then `clean` twice | 0, 0, 0 | `left the relay VM running ... (pid 256922)`, `left the build VM running ... (pid 256929)`, `build SUCCEEDED`; both VMMs live; clean: `Killed 2 VMM(s) on firecracker slot 0`, `Removed firecracker work dir`, `Removed 3 resource(s).`; again: `Nothing to clean.` | nothing left |

### `kill -STOP` of the driver, `kill -9` of warden, then clean

Run as the design states it, from the shell (`kill -STOP <driver>`, `kill -9 <warden>`), the
driver does not stay stopped: 1 s later the driver and both VMMs were gone and only the work
directory `/tmp/warden-firecracker-2xmevi6e-2215731829` was left. `clean` exit 0: `Removed
firecracker work dir`, `Removed 3 resource(s).`; a second `clean` exit 0, `Nothing to clean.`

Why, as a fact, from the kernel's `signal:signal_generate` tracepoint (filter
`sig==1 || sig==18 || sig==9`, enabled for the run and disabled after):

```
bash-257364     signal_generate: sig=9  code=0   comm=warden          pid=257369   (kill -9 of warden)
warden-257371   signal_generate: sig=1  code=128 comm=warden-driver-f pid=257390   (SIGHUP from the kernel)
warden-257371   signal_generate: sig=18 code=128 comm=warden-driver-f pid=257390   (SIGCONT from the kernel)
warden-driver-f-257394 signal_generate: sig=1 code=-6 ...                          (Go re-raising SIGHUP)
warden-driver-f-257390 signal_generate: sig=9 comm=firecracker pid=257412/257399   (the VMMs' Pdeathsig)
```

warden starts the driver in its own process group (`Setpgid`); when warden dies the driver
is re-parented outside the session, its group becomes an orphaned process group with a
stopped member, and the kernel sends it SIGHUP then SIGCONT (POSIX). The driver ends on the
SIGHUP without teardown and its VMMs die by `Pdeathsig`. That is the open item
`driver-sighup-skips-teardown` (seen there on vz); here too nothing but the work directory was
left, and clean removed it.

So that the case checks what it is for (clean reaping a live, stopped run process and its
VMMs), it was run again with warden started under a subreaper in the same session
(`subreaper.py`, the session's: `prctl(PR_SET_CHILD_SUBREAPER)`, then runs the build), so
the driver's group is not orphaned. No product code or expectation changed.

| Command | Exit | Seen |
|---|---|---|
| `python3 -I subreaper.py <pidfile> dist/warden build --driver firecracker --color never --script $S/long/build.sh -o $S/e-stop5 $S/long` | (warden: killed, status 9) | warden 257482, driver 257501, VMMs 257509 257524 |
| `kill -STOP 257501; kill -9 257482`, 5 s | - | driver 257501 parent 257478 (the subreaper), state `Tl`; both VMMs live; work dir `/tmp/warden-firecracker-3lgtd0u5-1946834360` |
| `dist/warden clean --driver firecracker --color never` | 0 | `Cleaning up after build 3lgtd0u5 (firecracker)`, `Killed the firecracker driver of build 3lgtd0u5 (pid 257501)`, `Removed firecracker work dir: /tmp/warden-firecracker-3lgtd0u5-1946834360`, `Removed 3 resource(s).` |
| after it | - | no driver, `pgrep -x firecracker` nothing, no work dirs, cache work empty |
| the same clean again | 0 | `Nothing to clean.` |

## Case 5: setup and root doctor against the linked copy

| Command | `$W` / `$L` exit | Seen |
|---|---|---|
| `sudo <warden> setup --driver firecracker --slots 2 --color never` | 0 / 0 | identical output |
| `sudo <warden> doctor --driver firecracker --color never`, diffed | 0 / 0 | one difference: `$W`'s final `ok` (listed) |

Nothing is left on the machine: 16 slots as before, no `firecracker` or driver process, no
work directory; both worktrees clean.
