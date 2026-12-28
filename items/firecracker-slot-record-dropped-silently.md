# The Firecracker driver keeps and reports a slot's record it cannot look at

## What and why

The driver could lose the record of a VM that still runs, without a word: the next build was then refused
on its slot, and `warden clean` exited 0 and left the VM running. Now a record whose process, or whose
file, cannot be looked at is kept and reported with the way to free the slot, and each entry dropped is
told with its pid, what was recorded and what was found.

**This is not shown to fix the one failure seen** (once in 5 build-link runs,
`evidence/explicit-build-input-firecracker/linux-kvm-9bcaa6f5a16c.md` and `-rerun.md`). Its cause is not
proven. The code was read again for one and none was found that the evidence supports. If the cause was a
look that failed, the record now survives; if it was a mismatch or a torn file, the record is still
dropped, and the next build's output then says what was found.

## Decided by Jeff

- The brief: keep and report what cannot be looked at, say what is dropped, a test for each. How slots are
  chosen and what clean kills stay as they are. It goes in before the first Firecracker release tag.
- 2026-12-28, the design review: `warden clean` exits with an error when it keeps a record it cannot look
  at ("That makes sense to error"). No setting for it now; he asked whether one is wanted, since other
  Firecracker VMs may run on the machine, and leaves it for when users ask.

## Decided without Jeff

- A build skips a slot whose record it cannot look at, as it skips one held by `--keep-vms`, and takes the
  next. It used to take the slot, which its VMM may still hold.
- The way to free a kept slot is the user's: stop the firecracker it left, if one runs, and remove the
  file, which the message names. The build, `warden clean` and `doctor` all say so, since what cannot be
  looked at may stay so.
- `warden clean`'s sweep of the slots reports a kept record and does not change its exit code, as for a VMM
  it cannot kill. The reap of a dead build before it still fails on one, as it did.
- That reap, which dropped entries silently too, now says what it drops. It also kills the VMMs it can look
  at before it fails on one it cannot; clean's sweep, just after, killed those already.
- A pid file's line that records no VMM, and an empty file, are dropped and told: they name no process, so
  keeping them would hold the slot for nothing.
- A VMM killed that can then not be looked at is waited for, then an error. It counted as gone.
- After `--keep-vms`, the next clean prints one line for the build VM, which ends by itself. That is an
  entry dropped like any other, and the guide says it is usual.

## What linux-kvm must run

The whole suite: the profile lists no `native.checks.linux-kvm`, so AGENTS.md's cases 1 to 12 all apply
(12 only with the label `release`). In addition, case 6's sequence at least 10 times, each with 0
firecracker at the start: a `--keep-vms --image` build, the next build at once with no pause, then `warden
clean`. Each time the kept build is on slot 0, the next on slot 1, and clean kills the kept relay and
leaves 0 firecracker. Keep every build's stderr. A `dropping the record of pid` line for a VMM that still
runs is the evidence of the open fault: keep it and `/proc/<pid>/stat` and `/proc/<pid>/exe` of that pid.
