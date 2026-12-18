# build-link-firecracker: linux-kvm at 3e7c710a5adc

Machine linux-amd64-tester1 (x86_64, Linux 6.8.0-155-generic, Go 1.27.5, Firecracker v1.18.0),
attended session linux-amd64-tester1.attended-20261218T175739Z, 2026-12-18, with Jeff. The loop at b1d36da (the machine's
settings allow `sudo` and `kill`). Worktrees, each clean at the pushed head that build and
review passed at:

- buildwarden/buildwarden-driver-firecracker `feat/build-link-firecracker` at
  3e7c710a5adcb816e61e12b75021ceb8a487acd4 (PR 3): `$D` =
  `.scratch/buildwarden/buildwarden-driver-firecracker/build-link-firecracker`.
- buildwarden/buildwarden `feat/build-link-firecracker` at
  1e687c33be4ed07d45826759222314f80dc94d94 (PR 196): docs only; nothing of it is built here.

`$S` = `.scratch/session-build-link-firecracker`, the session's directory (logs under
`$S/logs/`). `$L` = `$S/linked/dist/warden`: a copy of `$D/dist/warden` with the guest
binaries and boot assets beside it and no `warden-driver-firecracker` (case 5). Every
command ran from `$D` unless it says otherwise.

firewalld as found: installed (2.1.1, for testing, Jeff, q1.1), `inactive` and `disabled`;
ufw `active`; docker `active`.

**Result: fail.** Case 4: the suite's lifecycle cases after `kill` and `reap` fail at the per-build check (reap's VMMs stay on slot 0). Case 6: `build-link` fails cases 2 to 4 and its end; its holder build outlives the case, which cascades. Case 1's root doctor reports the 14 slots `setup --slots 2` leaves without rules, a fact about setup (Jeff to decide how it counts). Cases 2, 3 and 5 as expected, with the facts below.

## Build

| Command | Exit | Seen |
|---|---|---|
| `make build` | 0 | the four `go build` lines |
| `make test` | 0 | `ok` for `cmd/warden-driver-firecracker`, `internal/firecracker`, `tools/build-link`, `tools/firecracker-vm` |
| `make assets > $S/logs/assets.log` | 0 | kernel built; `dist/firecracker-vmlinux`, both initramfs and the `.link-channel` |
| `make build-link` | 0 | `dist/build-link`, `dist/build-link-probe` |

`make assets` leaves `tools/firecracker-vm/kernel.config` modified (this host's gcc against
the committed compiler lines), as at extract-firecracker; restored with `git checkout --` at
the end.

## Case 1: setup and doctor

| Command | Exit | Seen |
|---|---|---|
| `sudo dist/warden setup --driver firecracker --slots 2 --color never` | 0 | `firecracker: 2 slot(s) for jeff (uid 1000), uplink eth0`, `interfaces created: 0, verified: 8`, `bridge table warden_fc and the WARDEN-FC chains (re)loaded` |
| `sudo dist/warden doctor --driver firecracker --color never` | **1** | `ok build link: slot interfaces`, `slot sysctls`, `slot addresses`, `firewalld`; **`FAIL build link: slot rules`: `nft bridge warden_fc forward: missing rule iifname wfc2r oifname wfc2g accept (and 167 more)`, `to fix: sudo warden setup --driver firecracker`**; `ok host firewall posture`; `skip reflink ...` |
| `dist/warden doctor --driver firecracker --color never` | 0 | the same `ok` lines; `skip build link: slot rules (reading them needs root ...)`, `skip host firewall posture`; `warn reflink copies` (ext4); final `ok` |
| `dist/warden driver list --color never` | 0 | `firecracker  .../$D/dist/warden-driver-firecracker  beside warden`, `shadows the driver linked into warden` |
| `sudo dist/warden setup --driver firecracker --color never` (the fix as printed) | 0 | `16 slot(s)` |
| `sudo dist/warden doctor --driver firecracker --color never` | 0 | `ok build link: slot rules`; every line `ok`, final `ok` |

The host had 16 slots (`warden-firecracker.service`, `--slots 16`) before the case.
`setup --slots 2` reloads the bridge table and chains for slots 0 and 1 and leaves the
interfaces of slots 2 to 15: from then until the next 16-slot setup, those 14 slots have
interfaces and no rules, and the root doctor, whose rule comparison is this item's, reports
it. The doctor is right about the host; setup with fewer slots than exist is where it comes
from (the copy at the trunk did the same at extract-firecracker, when doctor read only that
the table and chains were present). The fix doctor prints restores it. Logs:
`$S/logs/case1.log`, `$S/logs/case1-fix.log`.

## Case 2: builds

| Command | Exit | Seen |
|---|---|---|
| `dist/warden build --driver firecracker --color never --script $S/direct/build.sh -o $S/b-direct $S/direct` | 0 | `direct-boot build: Linux 6.1.191 x86_64`, `artifact stored: out.txt (6 bytes)`, `build SUCCEEDED` |
| `dist/warden inspect --color never $S/b-direct` | 0 | kernel `sha256:7f00ebf30207`, initrd `sha256:f0f94faf0406`, `9 records, 4 requests`, `All 10 signatures valid`, `All channels closed` |
| `dist/warden build --driver firecracker --color never -o $S/b-ubuntu $S/ubuntu` (`FROM ubuntu:24.04`, `COPY hello.txt`, `apt-get install curl`, `curl https://example.com/`, `warden-io post`) | 0 | `577 /tmp/example.html`, `artifact stored: out.txt (23 bytes)`, `build SUCCEEDED` (and the guest's needrestart dialog failing to open a terminal, harmless) |
| `dist/warden inspect --color never --verify-disks $S/b-ubuntu` | 0 | kernel `[ok]`, disk `ubuntu_24_04-ce8aacfc51dc.raw 3.5 GB sha256:a48899c6ffc1 ... [ok]`, `GET https://example.com/ (577 bytes)`, `ARTIFACT POST /out.txt (23 bytes)`, `243 records, 63 requests`, `All 244 signatures valid`, `All channels closed` |
| `dist/warden image prepare --driver firecracker --color never` | 0 | `Base image ready: .../ubuntu_24_04-ce8aacfc51dc.raw` |
| `dist/warden image list --driver firecracker --color never` | 0 | firecracker's line, then qemu's |
| `dist/warden image verify --driver firecracker --color never` | 1 | `firecracker ok` for the image and this worktree's two assets, and for four files of earlier sessions; `firecracker missing` for the two assets of `.../extract-firecracker/dist/`, a worktree the loop's cleanup removed after that item; `ERROR: 2 cached layer(s) changed or missing` |

`image verify`'s exit 1 is the machine's cache, not this head: the layer cache still names
boot assets of a removed worktree, and verify reports them missing, as it should. The session
clears no cache.

## Case 3: ends

Script `$S/case3.sh` (the session's; each build runs `$S/long/build.sh`, `sleep 900` after a
marker; each signal once the marker is logged). Log: `$S/logs/case3.log`.

| End | warden exit | After |
|---|---|---|
| `kill -INT <warden>` | 130, `build interrupted` | nothing left |
| `kill -TERM <warden>` | 1, `build terminated (SIGTERM)` | nothing left |
| `kill -9 <both VMMs>` | 1, `the relay exited: the relay VM stopped` | nothing left |
| `kill -9 <warden>` | 137 (the shell's) | after 20 s nothing left: the driver tore down |
| `kill -9 <driver>` | 1, `This is a bug in the driver "firecracker" ...` | nothing left: warden reaped |
| `kill -STOP <driver>`, `kill -9 <warden>`, warden under a subreaper in the session (`$S/subreaper.py`, as at extract-firecracker: otherwise the kernel SIGHUPs the orphaned group, driver-sighup-skips-teardown) | - | driver `Tl` with its VMMs live; `clean` exit 0: `Killed the firecracker driver of build n83ef5jj (pid 378756)`, `Removed firecracker work dir`, `Removed 4 resource(s).`; nothing left; clean again exit 0 `Nothing to clean.` |
| `--keep-vms` (`$S/direct`), then clean twice | 0, 0, 0 | `left the relay VM running ... (pid 378904)`, `left the build VM running ... (pid 378910)`; clean: `Killed 2 VMM(s) on firecracker slot 0`, `Removed 3 resource(s).`; again `Nothing to clean.`; nothing left |

## Case 4: the suite - fails

Flags as established at extract-firecracker: `--base-image ubuntu:24.04 --exit-script
$S/exit/exit.sh` (`reboot -f`).

| Command | Exit | Seen |
|---|---|---|
| `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--base-image ubuntu:24.04 --exit-script $S/exit/exit.sh"` | 2 | static: 16 `ok`, 4 `skip` (as at extract-firecracker). lifecycle: `ok` probe, sequence, success, inputs, failure, stop, end of input, orphaned, kill, reap, keep, doctor; `skip` shell; **`FAIL` diagnostics, two at once, clean, exited**, each `waiting for relay-started, the driver failed: ... code:fixable fix:stop the process that has wfc0r open; warden clean --driver firecracker stops VMMs a build left msg:build link: slot interfaces: slot 0: wfc0r is held by a process no build of this user records` (`wfc0g` for clean and exited); `guest linux: fail` |
| `go tool driver-conformance --driver dist/warden-driver-firecracker --tier lifecycle <the flags>` (again, with a TAP monitor) | 1 | the same, and `keep` `FAIL` too, the same message |
| the lifecycle tier with only `reap` and `diagnostics` (every other case `--skip`) | 0 | both `ok` |
| the lifecycle tier with only `kill`, `reap` and `diagnostics` | 1 | `kill` ok, `reap` ok, `diagnostics` FAIL, the same message |

What holds the TAP, as a fact, from a monitor run as root every 0.2 s over the last run
(`$S/mon.sh`, `$S/logs/mon3.log`: the carriers of wfc0r, wfc0g, wfc1r, wfc1g, and each
process with `/dev/net/tun` open and the interface it attached, from `/proc/<pid>/fdinfo`):

```
c0r,c0g,c1r,c1g=0000
c0r,c0g,c1r,c1g=1000 471965:firecracker:ppid=468636:wfc0u,wfc0r     (kill's relay)
c0r,c0g,c1r,c1g=1000 471965:firecracker:Z                            (gone)
c0r,c0g,c1r,c1g=0000
c0r,c0g,c1r,c1g=1000 477781:firecracker:ppid=474587:wfc0u,wfc0r     (reap's relay)
c0r,c0g,c1r,c1g=1100 477781 ... wfc0r, 480564:firecracker:ppid=474587:wfc0g   (reap's build VM)
... unchanged to the last sample, when the suite ended
```

So the `reap` case reports `ok` while its relay and build VMMs (477781, 480564, children of
its driver 474587) stay on slot 0, and they stay until the suite ends and removes its
directory; nothing was left afterwards (`pgrep -a firecracker`: nothing, every carrier 0).
The next case's build takes slot 0, and this item's per-build check (DRV-82, `checkInterfaces`
at the build's start) finds the TAP's carrier 1 and refuses, correctly for what it sees. With
`kill` skipped, `reap`'s VMMs are gone and `diagnostics` passes. Whether those VMMs were left
the same way at extract-firecracker's head (its suite passed every case there, with no check
of a TAP's holder) was not tried. Six direct builds through `dist/warden`, back to back, all
passed (`$S/logs/bb-*.log`): `warden`'s own ends leave nothing.

## Case 5: comparison against the linked copy

`<warden>` is `dist/warden` against `$L`, each output diffed (the reflink probe's file name
masked). Log: `$S/logs/case5.log`.

| Command | Exit `dist` / `$L` | Differences |
|---|---|---|
| `sudo <warden> setup --driver firecracker --color never` | 0 / 1, then 0 | `$L` run straight after `dist/warden`'s refused once: `slot(s) 0, 1, ..., 15 are in use, and re-running setup now would drop their isolation rules` (its check reads each TAP's carrier and the slot locks); run again alone it passed: `16 slot(s)`, `verified: 64`, as `dist`'s |
| `sudo <warden> doctor --driver firecracker --color never` | 0 / 0 | as listed: `dist` has `build link: slot interfaces`, `slot sysctls`, `slot addresses`, `firewalld`, `slot rules` where `$L` has `slot sysctls` and `bridge table and WARDEN-FC rules`; `dist`'s final `ok` |
| `<warden> doctor --driver firecracker --color never` | 0 / 0 | as listed: the `build link:` lines and `skip host firewall posture` against `$L`'s `slot sysctls`, `firewalld`, `skip rules and FORWARD policy`; `dist`'s final `ok` |
| `<warden> image list --driver firecracker --color never` | 0 / 0 | as listed: firecracker's line first in `dist`, after qemu's in `$L` |
| `<warden> image verify --driver firecracker --color never` | 1 / 1 | identical (the two missing assets of case 2) |
| `<warden> build --driver firecracker --color never --script $S/direct/build.sh -o <out> $S/direct` | 0 / 0 | `$L` hashes its own boot assets (first use); otherwise the same |
| `<warden> inspect --color never <out>` | 0 / 0 | `ENVIRONMENT (1089 bytes)` / `(1033 bytes)`, the paths of the two `dist` directories; otherwise identical |

## Case 6: the build link, `sudo dist/build-link` - fails

| Command | Exit | Seen |
|---|---|---|
| `sudo dist/build-link > $S/logs/case6.log 2>&1` | 1 | `16 slot(s) of jeff; evidence in $D/dist/build-link-evidence/20261218T183931Z`; the lines below |

```
1 disk: the relay answers (...) : pass
2 disk: nothing else answers, with a build on another slot : fail: via relay 146.190.57.230:8300: the relay did not answer: ... context deadline exceeded (Client.Timeout exceeded while awaiting headers); via relay 10.48.0.5:8300: ...
1 direct: the relay answers (...) : pass
2 direct: nothing else answers, with a build on another slot : fail: the same
3 disk: nothing of another build is visible (...) : fail: warden clean exited 0 and left 4 VMM(s)
3 direct: ... : fail: warden clean exited 0 and left 4 VMM(s)
4.1 a dummy port on wfc0b : fail: disk: exit 0, not 1; disk: 4 VMM(s) running; direct: exit 0, not 1; ...; setup after it exited 1
4.2 wfc0r off the bridge : fail: disk: exit 0, not 1; ...; setup after it exited 1
4.3 to 4.8, 4.12, 4.13 : fail: the refusal lacks its part's message; 2 VMM(s) running; setup after it exited 1
4.9, 4.10, 4.11 : fail: setup after it exited 1
end the host is left sound (warden setup, then sudo warden doctor) : fail: warden setup exited 1; sudo warden doctor exited 1
```

After it, as a fact: `dist/warden build ... -o .../005-holder-direct/out` (warden 494312, its
driver 494352, VMMs 494382 and 494397 on slot 1) was still running; firewalld `inactive`
and `disabled`, as found; ufw and docker `active`; no firewalld table.

Why, as far as the session saw:

- **The holder outlives its case.** `caseLink` starts a second build holding the other slot
  (`startHolder`, `tools/build-link/builds.go:148`) as `runuser -u jeff -- env -i ...
  dist/warden build ...`, and `holder.stop` (`builds.go:181`) sends SIGINT to that
  `runuser` process, then after 2 minutes kills it. warden is runuser's child and was not
  ended: 005-holder-direct's warden ran on until the session stopped it. Every later case then
  saw its 2 VMMs (case 3's `left 4 VMM(s)`: the kept build's and the holder's; 4.x's `VMM(s)
  running`), and every repair `warden setup` refused because slot 1 was in use, so the
  breaks were never repaired between cases and the end could not make the host sound. The
  4.x verdicts after 4.1 therefore say nothing of the per-build check itself.
- **Case 2's via-relay targets time out instead of 502.** The relay's requests to the host's
  addresses on 8300 (146.190.57.230, 10.48.0.5) got no answer before the probe's client
  timeout. This host's ufw is active with `Default: deny (incoming)`, which drops, so the
  relay's connection hangs rather than being refused; the design expects `502` recorded in
  the ledger. Whether the relay's dial timeout or the probe's client timeout should give way
  is the build step's to settle.
- **002-holder-disk** (the holder of the disk case, slot 0) ended `build FAILED`, `build
  guest unresponsive (no heartbeat for 30s)`.

Restored by the session, afterwards: `kill -TERM 494312` (the holder's warden; its driver and
VMMs ended with it), `dist/warden clean` (`Nothing to clean.`), `sudo dist/warden setup
--driver firecracker` exit 0 (16 slots), `sudo dist/warden doctor --driver firecracker` exit
0, every line `ok`. `$S/logs/restore.log`.

## Left on the machine

Nothing: no `firecracker`, `warden` or driver process; 16 slots, root doctor sound; firewalld
inactive and disabled, as found; `kernel.config` restored; both worktrees clean.
