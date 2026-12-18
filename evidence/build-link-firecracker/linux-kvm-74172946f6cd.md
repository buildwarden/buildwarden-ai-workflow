# build-link-firecracker: linux-kvm at 74172946f6cd

Machine linux-amd64-tester1 (x86_64, Linux 6.8.0-155-generic, Go 1.27.5, Firecracker v1.18.0),
attended session linux-amd64-tester1.attended-20261218T213922Z, 2026-12-18, with Jeff; the loop at b1d36da (its settings allow
`sudo` and `kill`). Worktrees, each clean at the pushed head that build and review passed at:

- buildwarden/buildwarden-driver-firecracker `feat/build-link-firecracker` at
  74172946f6cdf9a33ad1a650a5f7d6cb5ddefba7 (PR 3): `$D` =
  `.scratch/buildwarden/buildwarden-driver-firecracker/build-link-firecracker`.
- buildwarden/buildwarden `feat/build-link-firecracker` at
  e14b64b233804851ab4e9435a139de3ef99ed9eb (PR 196): docs and the trunk merge; nothing of it
  is built here.

`$S` = `.scratch/session-build-link-firecracker-2`: the session's inputs, the runner
`run-cases.sh` (each case in turn, its log under `$S/logs/case<N>.log`), `case3.sh` and
`subreaper.py`. `$L` = `$S/linked/dist/warden`, a copy of `$D/dist/warden` with the guest
binaries and boot assets and no driver binary (case 5). Every command ran from `$D`.

As found: 16 slots (64 `wfc` interfaces, from `warden-firecracker.service`); firewalld
installed, `inactive` and `disabled`; ufw `active` (`Default: deny (incoming)`); docker
`active`.

**Result: pass.** Every case ran at the pushed heads and showed what the design and
AGENTS.md expect. The three causes of the fail at 3e7c710 are gone: `setup --slots 2` leaves
exactly two slots (q3, 1a), the suite's lifecycle cases all pass after `kill` and `reap`,
and `build-link` passes every line, its end included.

## Build

| Command | Exit | Seen |
|---|---|---|
| `make build` | 0 | the four `go build` lines |
| `make test` | 0 | `ok` for `cmd/warden-driver-firecracker`, `internal/firecracker`, `tools/build-link`, `tools/firecracker-vm` |
| `make assets` | 0 | kernel and both initramfs; `kernel.config` modified by this host's gcc, restored with `git checkout --` at the end |
| `make build-link` | 0 | `dist/build-link`, `dist/build-link-probe` |

## Case 1: setup and doctor

| Command | Exit | Seen |
|---|---|---|
| `sudo dist/warden setup --driver firecracker --slots 2 --color never` | 0 | `2 slot(s) for jeff (uid 1000)`, `interfaces created: 0, verified: 8`, `slots numbered 2 and up removed: 14`, `bridge table warden_fc and the WARDEN-FC chains (re)loaded`; `wfc` interfaces 64 before, 8 after |
| `sudo dist/warden doctor --driver firecracker --color never` | 0 | `ok network slots owned by this user: 2 (wfc0 to wfc1)`, `ok build link: slot interfaces`, `slot sysctls`, `slot addresses`, `firewalld`, `slot rules`, `ok host firewall posture`, `ok orphaned VMMs`, final `ok` |
| `dist/warden doctor --driver firecracker --color never` | 0 | the same, `skip build link: slot rules` and `skip host firewall posture` (need root), `warn reflink copies` (ext4), final `ok` |
| `dist/warden driver list --color never` | 0 | `firecracker  .../$D/dist/warden-driver-firecracker  beside warden`, `shadows the driver linked into warden` |

## Case 2: builds

| Command | Exit | Seen |
|---|---|---|
| `dist/warden build --driver firecracker --color never --script $S/direct/build.sh -o $S/b-direct $S/direct` | 0 | `build SUCCEEDED` |
| `dist/warden inspect --color never $S/b-direct` | 0 | `All 10 signatures valid`, `All channels closed` |
| `dist/warden build --driver firecracker --color never -o $S/b-ubuntu $S/ubuntu` (`FROM ubuntu:24.04`, `COPY`, `apt-get install curl`, `curl https://example.com/`, `warden-io post`) | 0 | `build SUCCEEDED` |
| `dist/warden inspect --color never --verify-disks $S/b-ubuntu` | 0 | kernel `[ok]`, disk `ubuntu_24_04-ce8aacfc51dc.raw 3.5 GB sha256:a48899c6ffc1 ... [ok]`, `All 244 signatures valid`, `All channels closed` |
| `dist/warden image prepare --driver firecracker --color never` | 0 | `Base image ready` |
| `dist/warden image list --driver firecracker --color never` | 0 | firecracker's line, then qemu's |
| `dist/warden image verify --driver firecracker --color never` | 0 | nine `firecracker ok` lines: the image, this worktree's assets and earlier sessions' copies |

## Case 3: ends

`$S/case3.sh`, log `$S/logs/case3.log`; each build runs `$S/long/build.sh` (`sleep 900` after
a marker). After each: no `firecracker` or driver process, no work directory.

| End | warden exit | Seen |
|---|---|---|
| `kill -INT <warden>` | 130 | `build interrupted` |
| `kill -TERM <warden>` | 1 | `build terminated (SIGTERM)` |
| `kill -9 <both VMMs>` | 1 | the relay exited |
| `kill -9 <warden>` | 137 (the shell's) | after 20 s nothing left: the driver tore down |
| `kill -9 <driver>` | 1 | warden reaped |
| `kill -STOP <driver>`, `kill -9 <warden>`, warden under a subreaper in the session (so the kernel does not SIGHUP an orphaned group; driver-sighup-skips-teardown) | - | driver 506846 `Tl`, its VMMs live; `clean` exit 0: `Killed the firecracker driver of build 2nbg4dao (pid 506846)`, `Removed firecracker work dir`, `Removed 4 resource(s).`; again exit 0, `Nothing to clean.` |
| `--keep-vms` (`$S/direct`), then clean twice | 0, 0, 0 | relay and build VM left on slot 0; `Killed 2 VMM(s) on firecracker slot 0`, `Removed 3 resource(s).`; then `Nothing to clean.` |

## Case 4: the suite - passes

| Command | Exit | Seen |
|---|---|---|
| `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--base-image ubuntu:24.04 --exit-script $S/exit/exit.sh"` (`exit.sh`: `reboot -f`, the flags established at extract-firecracker) | 0 | static: 15 `ok`, 5 `skip` (relay shapes, config file and key, relay keys, letter case, ext: not declared or listed); lifecycle: 16 `ok` (probe, sequence, success, inputs, failure, stop, end of input, orphaned, kill, reap, diagnostics, two at once, clean, keep, exited, doctor), `skip` shell (`capabilities.shell is false`); `guest linux: pass` |

## Case 5: comparison against the linked copy

Log `$S/logs/case5.log`: each command by `dist/warden` and by `$L`, outputs diffed.

| Command | Exit `dist` / `$L` | Differences |
|---|---|---|
| `sudo <warden> setup --driver firecracker --slots 2 --color never` | 0 / 0 | `dist`'s `slots numbered 2 and up removed: 0` (q3's line) |
| `sudo <warden> doctor --driver firecracker --color never` | 0 / 0 | the `build link:` lines against `$L`'s `slot sysctls` and `bridge table and WARDEN-FC rules`; `dist`'s final `ok` (listed) |
| `<warden> doctor --driver firecracker --color never` | 0 / 0 | the `build link:` lines and `skip host firewall posture` against `$L`'s `slot sysctls`, `firewalld`, `skip rules and FORWARD policy`; `dist`'s final `ok` (listed) |
| `<warden> image list --driver firecracker --color never` | 0 / 0 | firecracker's line first in `dist` (listed) |
| `<warden> image verify --driver firecracker --color never` | 0 / 0 | none |
| `<warden> build --driver firecracker --color never --script $S/direct/build.sh -o <out> $S/direct` | 0 / 0 | `$L` hashes its copy of the boot assets (first use) |
| `<warden> inspect --color never <out>` | 0 / 0 | `ENVIRONMENT (1089 bytes)` / `(1037 bytes)`: the two `dist` paths |

The setup line is q3's change (f8 notes that the design's "What a user sees" does not yet
name it); every other difference is in AGENTS.md's list.

## Case 6: the build link - passes

| Command | Exit | Seen |
|---|---|---|
| `sudo dist/build-link` | 0 | `2 slot(s) of jeff; evidence in $D/dist/build-link-evidence/20261218T215201Z`; every line below |

```
1 disk: the relay answers (HTTPS, HTTP, a name, an artifact; the ledger verifies and records the fetches and the artifact, and records no name lookups) : pass
2 disk: nothing else answers, with a build on another slot : pass
1 direct: the relay answers (...) : pass
2 direct: nothing else answers, with a build on another slot : pass
3 disk: nothing of another build is visible (the next build on the slot, the cached image, a kept build) : pass
3 direct: nothing of another build is visible (...) : pass
4.1 a dummy port on wfc0b : pass
4.2 wfc0r off the bridge : pass
4.3 an address on wfc0b : pass
4.4 a second address on wfc0u : pass
4.5 disable_ipv6 on wfc0b changed : pass
4.6 rp_filter on wfc0u changed : pass
4.7 arp_ignore on wfc0b changed : pass
4.8 ip_forward off (the probe of run refuses it) : pass
4.9 an extra rule in WARDEN-FC-FWD : pass
4.10 a rule inserted before INPUT's jump : pass
4.11 an extra rule in warden_fc : pass
4.12 a process holding wfc0g : pass
4.13 wfc0u out of firewalld's trusted zone : pass
end the host is left sound (warden setup, then sudo warden doctor) : pass
```

Before and after: firewalld `inactive`/`disabled` (4.13 started it and put it back), ufw and
docker `active`, 8 `wfc` interfaces; no `firecracker` or `warden` process left. The
via-relay targets on 8300 answered `502` under this host's dropping ufw (case 2 passed).

## Left on the machine

`sudo systemctl restart warden-firecracker.service` put back the host's 16 slots (64 `wfc`
interfaces); `sudo dist/warden doctor --driver firecracker` then exit 0, every line `ok`
(`$S/logs/restore.log`). No `firecracker` or driver process, no work directory, firewalld as
found, both worktrees clean.
