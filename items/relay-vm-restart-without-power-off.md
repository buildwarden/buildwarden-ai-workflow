# relay-vm-restart-without-power-off

## What and why

When the relay exits or a boot stops, the appliance's init powered the VM
off. A Firecracker VM has no power-off, so the kernel halted instead and the
VM stayed up: a driver never saw its relay end. The init now resets the
machine where the kernel has no power-off, and powers off everywhere else as
before, since a reset where power-off works (Hyper-V) boots the VM again and
offers the claim a second time. docs/running.md says what ends the VM on
each, and that a launcher of a machine with no power-off passes `reboot=k`
and ends the VM on a reset.

## Decided by Jeff

- Design review, 2026-12-24: approved on the condition that f1 (a /dev/kmsg reader starting past the first records can reset a machine that powers off) is fixed before merge.

## Decided without Jeff

- How the init tells the two apart: the kernel exposes whether it can power
  off nowhere in sysfs (checked under qemu: `/sys/kernel/reboot`, `/sys/power`
  and `/sys/firmware` are the same with and without ACPI). So it reads the
  kernel's own log, `/dev/kmsg`, once, right after the mounts: a power-off
  when it holds `ACPI: PM: (supports ... S5)` (x86_64) or `psci: PSCIv<n>.<m>
  detected in firmware.` (aarch64), a reset otherwise.
- A log that does not read, or has lost its first records (its first record
  read is not sequence 0, or a read reports records lost), stops the boot
  with `init: stopped: reading the kernel's log, /dev/kmsg: ...` (a new reason
  under the documented `<what>: <error>` form) and powers off, rather than
  guessing. A boot that stops at a mount, before the log is read, powers off
  as before.
- The init does not set the reset type itself (`/sys/kernel/reboot/type` is
  writable): as the brief says, `reboot=k` is the launcher's.
- `appliance check` now holds every end by the kernel's last line (`reboot:
  Power down` or `reboot: Restarting system`), since qemu with `-no-reboot`
  exits on both. The new reset case runs on x86_64 only: aarch64's virt
  machine powers off by PSCI, which cannot be taken away.
- nix's `fs` feature is enabled in the init, for `O_NONBLOCK`; it adds no
  crate to the lock file.
