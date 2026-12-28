# The Firecracker driver keeps and reports a slot's record it cannot look at

## What and why

The driver could lose the record of a VM that still runs, without a word: the next build was then refused
on its slot, and `warden clean` exited 0 and left the VM running. Now a record whose process, or whose
file, cannot be looked at is kept and reported with the way to free the slot, and each entry dropped is
told with its pid, what was recorded and what was found.

**The likely cause of the one failure seen** (once in 5 build-link runs,
`evidence/explicit-build-input-firecracker/linux-kvm-9bcaa6f5a16c.md` and `-rerun.md`): the record named the
driver instead of firecracker. The driver read `/proc/<pid>/exe` right after starting a VMM, and on the
linux-kvm tester (Linux 6.8, Go 1.27.5) that still showed the driver's own binary in 341 of 3000 starts of
a probe, and in the records of two VMMs of the traced round. Such a record matches nothing later, so the next
build drops it and takes the slot, as seen. The driver now waits until the VMM shows its own executable
before it records it.

How the tester's `/proc` can show that is not explained. By their sources, Go's start returns only once the
exec has closed a pipe, which mainline Linux 6.8 and 6.18 do after switching the executable; and in 32,000
starts here (Linux 6.18, Go 1.26 and 1.27.5, with and without load) it never did. The fix does not rest on
that order. Only linux-kvm's rounds can bear the cause out.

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
- `warden clean` holds a VMM it cannot kill to Jeff's rule too, and a slot's lock it cannot open or a record
  it cannot remove: its sweep now cleans each slot with the reap of a dead build, which already failed on
  these. Before, the sweep printed the failed kill, or nothing, and exited 0. The driver contract says
  nothing of when clean fails (DRV-27). All else is cleaned first, and one error names every slot kept.
- That reap, which dropped entries silently too, now says what it drops. It also kills the VMMs it can
  before it fails on one it cannot look at or kill.
- When clean fails, `warden` itself skips `--cache` and its count of what was removed, and does not print why
  the reap of a dead build failed. That is `warden`'s code, not changed here; the guide says so of `--cache`.
- A recorded pid that is now another user's process does not fail the clean: its start time, which every user
  can read, tells it apart (a test holds this). On a host whose `/proc` is mounted `hidepid=1`, where the
  start time cannot be read either, the record is kept and clean fails.
- `doctor`, and a build that finds no slot free, give a record they cannot look at its own fix, since
  `warden clean` frees no such slot.
- The driver waits for the exec, up to 10 seconds, rather than record the path it started: `/proc` is what a
  record is compared with, and names the target of a link and the interpreter of a script. A VMM that ends
  meanwhile fails the build at once, as before; one that never runs its own binary is stopped, with an error.
- An executable deleted before the record is written (an upgrade) is recorded without the kernel's
  ` (deleted)`, which the later look already ignored; the VMM was lost before.
- Not covered: a `firecracker` on `PATH` that is a script which then execs the real one is recorded as its
  shell, as on the trunk. Captured as its own idea.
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
runs means the cause is not, or not only, the one above: keep it and `/proc/<pid>/stat` and
`/proc/<pid>/exe` of that pid. No line of a `firecracker-slot-*.pids` may name `warden-driver-firecracker`,
and no build may fail with `still runs the driver's own executable`. Also `go test ./internal/firecracker
-run 'TestReap|Record|TestStartVMM' -count=100`, which failed now and then there before.

Clean's new failure, once: after a `--keep-vms` direct-boot build on slot 0, `mkdir
~/.cache/buildwarden/locks/firecracker-slot-1.pids` (a record that cannot be read), then `warden clean
--driver firecracker`. It exits 1, naming slot 1 and that path, and has killed slot 0's relay VM and removed
the work directory; `doctor`'s `orphaned VMMs` line gives the same fix. After `rmdir` of it, clean exits 0.
