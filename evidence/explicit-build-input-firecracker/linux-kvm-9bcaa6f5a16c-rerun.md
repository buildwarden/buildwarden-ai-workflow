# explicit-build-input-firecracker: validate/linux-kvm again at 9bcaa6f5a16c (PR 8), traced

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-28 07:21 to 08:12Z, on
`buildwarden-linux-kvm-tester1` (Ubuntu 24.04, Linux 6.8.0-155, 2 vCPU, 8 GB, KVM, Firecracker
v1.18.0, Go 1.27.5). The head is the one of the failed round (`linux-kvm-9bcaa6f5a16c.md`); the
branch did not change, so cases 1 to 5 and 7 to 12 are carried from that round, where they passed,
and case 6, the one that failed, ran again here.

What ran as root: `sudo dist/build-link` (three times), the tracing on and off (writes to
`/sys/kernel/tracing`), and at the end `systemctl restart warden-firecracker.service` and `sudo
dist/warden doctor`. Nothing installed. Files: `.scratch/session-ebf2` (on the machine):
`logs/trace.txt`, `pids.log`, `procs.log`, `logs/bl1..3.log` with `bl1..3/`, `logs/seq.log` with
`seq/`.

## Result: pass, the earlier failure not explained

### The failed round's logs, and this session's commands then

- `bl-try1` 012 to 016 have no `slot 0: killing` line. 014 (`--keep-vms --image`) kept relay
  2848694 and build 2848723 on slot 0 and ended at 06:30:19.70Z; 015 started at once and took slot 0,
  then stopped on `wfc0r is held by a process no build of this user records` (06:30:20.55Z); 016's
  clean removed the work dir and killed nothing, so slot 0's pid file was already gone by then.
- This session issued no command between 06:20:02Z and 06:30:51Z: nothing of it touched
  `~/.cache/buildwarden` while that ran.
- From the code at this head: the only paths that remove a slot's pid file are `acquireSlot`
  (`slots_linux.go:49`, once no recorded VMM counts as present, without a `killing` line when none
  is live), the teardown of a build not kept (`driver_linux.go:351`), and reap/clean
  (`reap.go:152`, `clean.go:91`). 015 taking slot 0 with no `killing` line fits the first: the
  next build's own driver judged no recorded VMM present and removed the file. That is a reading of
  the code, not a cause seen.

### The trace

`auditctl` is not on this host, so two kprobes through tracefs, which install nothing:
`do_unlinkat` and `do_renameat2` with the path, filtered to `*buildwarden/locks*`, process and tgid
recorded. They were checked on a throwaway file first, and removed after (`kprobe_events` empty
again; `tracing_on` was 1 before and was left so). Alongside, a loop every 0.1 s saved each
`firecracker-slot-*.pids` with `/proc/<pid>/stat` and `readlink /proc/<pid>/exe` of each pid in it,
and the warden and firecracker processes, on change.

1426 events in 07:21:44 to 08:10:12Z. Deletes of slot pid files: 242 of `slot-0.pids`, 74 of
`slot-1.pids`, every one by `warden-driver-firecracker` (4 shown as `<...>`, whose pids
`procs.log` names as `warden-driver-firecracker`). No other process removed or renamed a file
there. The rest are `build-firecracker-*` lock and state files, by `warden` and the driver.

### The runs

| What | Seen |
|---|---|
| `make build-link` | exit 0 |
| `sudo dist/build-link`, 1 | exit 0, 07:21:46 to 07:30:01, 21 pass |
| `sudo dist/build-link`, 2 | exit 0, 07:30:01 to 07:38:15, 21 pass |
| `sudo dist/build-link`, 3 | exit 0, 07:38:15 to 07:46:21, 21 pass |
| kept build, next build at once, clean: 25 times | 25 ok, 0 bad, 07:46 to 08:10. Each: the kept build (`--keep-vms --image` the Ubuntu 24.04 file, `--tmpdir`, `--no-compress`, as build-link's 014) on slot 0, exit 0; the next build started with no pause, on slot 1, exit 0; clean exit 0, `Killed 1 VMM(s) on firecracker slot 0` (the kept relay); then 0 firecracker |

Before each run, 0 firecracker. Counted with the failed round's own full rerun and its 3 hand
repeats (those waited 15 s after the kept build): 1 failure in 5 runs of build-link, and 0 in 28
sequences, 25 of them with no pause. The failure did not come
back, so its cause stays open; the trace and the 0.1 s saver are ready for the next time
(`.scratch/session-ebf2/trace-on.sh`, `trace-off.sh`, `saver.sh`).

## End state

- `systemctl restart warden-firecracker.service` exit 0: 64 `wfc` links (16 slots); `sudo
  dist/warden doctor --driver firecracker` ends `ok`, `ok orphaned VMMs`.
- No firecracker left; kprobes removed. The worktree is clean.
