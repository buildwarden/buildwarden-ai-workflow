# firecracker-slot-record-dropped-silently: validate/linux-kvm at 020affd88f30 (PR 9)

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-28 20:10 to 21:12Z, on
`buildwarden-linux-kvm-tester1`: `Linux 6.8.0-155-generic #155-Ubuntu SMP PREEMPT_DYNAMIC Wed Dec 2
12:32:28 UTC 2026 x86_64`, 2 vCPU, 8 GB, KVM, Firecracker v1.18.0, go1.27.5. The head is
`020affd88f3065723d20a34bb78fbedcacb6b075` (`Record a VMM only once it runs its own executable`). The
worktree is detached and clean. The kit pin is `b75450546d52`; the merge base with
program/componentization is `eb560a9d`. The round at ac281f9 stopped before this one
(`linux-kvm-ac281f97594e.md`, which holds the race's evidence and the probe).

What ran as root: `sudo dist/warden setup` (cases 1 and 5), `sudo dist/warden doctor` (cases 1 and the
end), `sudo dist/build-link` (case 6), and `systemctl restart warden-firecracker.service` at the
end. Nothing installed. Logs: `.scratch/session-fsr/logs`, the sequences `.scratch/session-fsr/seq`,
the build link `.scratch/session-fsr/bl`, and the 0.1 s pid-file saves `.scratch/session-fsr/pids.log`
and `procs.log` (on the machine).

## Result: pass

### What the item's note watches for

| Watch | Seen |
|---|---|
| `make build`; `GOFLAGS=-count=1 make test` three times | exit 0; exit 0 all three |
| `go test ./internal/firecracker -run 'TestReap\|Record\|TestStartVMM' -count=100` | `ok` in 61.8 s |
| no line of a `firecracker-slot-*.pids` names `warden-driver-firecracker` | Saved every 0.1 s across the whole round, from case 1 to the clean check. 21942 record lines name `/usr/local/bin/firecracker`. 25 lines, for one VMM (pid 3742948), name `.../fsr-mergebase/dist/warden-driver-firecracker`: the driver at the merge base eb560a9d, which case 10 times, without the fix. None names this head's driver |
| no build fails with `still runs the driver's own executable` | none, in any log or sequence's stderr |
| `dropping the record of pid` for a VMM that still runs | none. There are 17 such lines, all from `warden clean`, all `found: no process with that pid`: the build VM of a `--keep-vms` build, which exits by itself (case 3's two clean runs, the 12 sequences, the clean check) |

### Case 6's sequence, 12 times, with no pause

Each time: 0 firecracker at the start. A `--keep-vms --image` build on the Ubuntu 24.04 file
(`--tmpdir`, `--no-compress`, a script of `echo`) ran, then at once the same build without
`--keep-vms`, then `warden clean --driver firecracker`. Every build's stdout and stderr is kept in
`seq/<n>/`. 12 of 12 ok: the kept build on slot 0, the next on slot 1, both exit 0. Clean exited 0
with `Killed 1 VMM(s) on firecracker slot 0` (the kept relay), and 0 firecracker after.

### Clean's new failure

At 16 slots, after the end's restore, with the default work root:
- A `--keep-vms` direct-boot build kept relay 3922998 on slot 0 and its work dir
  `/tmp/warden-firecracker-1to8km4z-3219419465`.
- `mkdir ~/.cache/buildwarden/locks/firecracker-slot-1.pids`, then `warden clean --driver
  firecracker`. It exited 1 with `slot 1's record is kept: its pid file cannot be read: read
  /home/jeff/.cache/buildwarden/locks/firecracker-slot-1.pids: is a directory`, and the fix `stop the
  firecracker it left, if one runs (pgrep -a firecracker), then remove <that path>, then run warden
  clean again`. Before that it had printed `Killed 1 VMM(s) on firecracker slot 0` and `Removed
  firecracker work dir: /tmp/warden-firecracker-1to8km4z-...`. After it: 0 firecracker and 0 work dirs.
- `doctor`: `warn orphaned VMMs`, `slot 1 is not used: its pid file cannot be read: ...`, with the
  same fix (without `then run warden clean again`), ending `ok`.
- `rmdir`, then clean exit 0 (`Nothing to clean.`); doctor `ok orphaned VMMs`.

A first run of this check used `--tmpdir` for the kept build. Clean behaved the same, but it left that
work dir under the custom root, as clean only looks in the default one. That was also so at 9bcaa6f
(`bl-try1/016`), so it is not this item's. Those dirs and the sequences' kept dirs were removed by hand
once their VMMs were gone.

### AGENTS.md cases 1 to 11

| Case | Seen |
|---|---|
| 1 | `sudo setup --slots 2`: `interfaces created: 0, verified: 8`, `slots numbered 2 and up removed: 14`, 8 wfc links; doctor as root and as the user end `ok`; driver list `firecracker dev .../dist/warden-driver-firecracker beside warden` |
| 2 | Direct boot `--script`: SUCCEEDED, inspect 7 valid. `image prepare --driver firecracker` gave `Base image ready: ~/.cache/warden/firecracker/images/ubuntu_24_04-8b30889c4dd7.raw`. `--image` on it (`warden-io fetch` and HTTPS) SUCCEEDED with `hello-copy` and `fetched-https`, and `--verify-disks` 13 valid. `image list` was the same before and after. `image verify` exit 0. `--dockerfile` and nothing named each exit 1, 0 firecracker, no output dir |
| 3 | SIGINT 130, SIGTERM 1, VMMs killed 1, kill -9 warden 137, kill -9 driver 1. Driver STOPped and warden killed: clean removed 3 resources, a second clean `Nothing to clean.` `--keep-vms`: after the driver ended, 1 firecracker (the relay) and the work dir, which clean removed (2 resources). After each: 0 firecracker, empty work root |
| 4 | `make driver-conformance` with `--image <case 2's file> --exit-script exit.sh`: exit 0, guest linux pass, 37 ok |
| 5 | Pin b754505 (relay-vm initramfs and this head's guest files in its `dist/`) against the head. setup, doctor and the direct build agree; image list differs only by firecracker's lines coming first at the head, one of the differences the case allows. The pin's `image verify` exited 1 on `changed` for its own `dist/firecracker-vmlinux` and `firecracker-build-initramfs.cpio.gz`: the cache's record of them dates from the last round, before this round's prep copied this head's guest files over them. The head's verify just after was exit 0 |
| 6 | `make build-link`, then `sudo dist/build-link`, on 2 slots with none in use, 20:43 to 20:51Z: exit 0, 21 pass |
| 7 | Relay cache moved aside: the first build says `Downloading relay 1.0.0-dev.1`, the second does not; inspect 7 valid on both. relay.log has `started: mode vm` and 2 `<claim token>` lines, and the 64-character token is in neither relay.log nor the build log. `-v`: the relay's `started` line at 20:27:15.657Z arrived at 20:27:16.806Z (1.15 s). A local copy with `manifest` builds; a wrong `sha256:` is refused in 1 s with 0 firecracker. Cache put back: 3 entries |
| 8 | Empty initramfs: exit 1 in 2 s, `the relay VM stopped (firecracker exit status 1)` with its console lines; 0 firecracker; a default build then `starting relay on slot 0` |
| 9 | Default `machine-config` `vcpu_count 1, mem_size_mib 512`; 1024/2 gives `2, 1024`, and the build passes. 256 MiB and 33 CPUs refused with 0 firecracker; `relay_cpus = 0` refused by doctor |
| 10 | Direct boot of `true`, time -p, after an uncounted first build: merge base 9.61, 9.71, 10.32 s; head 9.85, 10.06, 9.23 s |
| 11 | No go on PATH: doctor `ok guest files`, `ok`. Direct boot and Ubuntu builds pass (7 and 13 valid), with driver.json naming the copy and its dir holding one file. Digests: vmlinux 5dc2a84a in both records, initramfs b94e0bdf in the direct one, warden-io 8e670a55 in both. The same with the four junk files and a go.mod above. `image verify` exit 0 and names no work dir. A plain `go build` is refused by doctor (`FAIL guest files`) and by a build, `built without its guest files`, 0 firecracker |

Not run: case 12. PR 9 has no `release` label.

## End state

- `sudo systemctl restart warden-firecracker.service` exit 0: 64 wfc links (16 slots). `sudo
  dist/warden doctor --driver firecracker` ends `ok orphaned VMMs`, `ok`.
- 0 firecracker; no `/tmp/warden-firecracker-*`; no `firecracker-slot-*.pids` left; the relay cache
  is at 3 entries.
- The worktrees are clean. The merge-base worktree `fsr-mergebase` and the pin's `pin-b754505` stay
  for later rounds.
