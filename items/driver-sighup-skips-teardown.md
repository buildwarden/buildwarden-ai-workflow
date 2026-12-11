# driver-sighup-skips-teardown

Saved by Jeff, 2026-12-11, from the attended native round of k2-vz-binary.

- Seen: `evidence/k2-vz-binary/macos-vz-829dcf93cd26.md`, case 2, steps (c) and (d). `warden`
  starts the driver in a process group of its own (`cmd/warden/drivercall_unix.go`). Killing
  `warden` while the driver is stopped orphans that group, so the kernel sends it SIGHUP and
  SIGCONT; the driver handles no SIGHUP and ends at once, without teardown. On vz the VM and
  the relay were gone five seconds later and the next `warden clean` removed the directory.
- Why it is kept: the design of k2-vz-binary has the driver tear down when its input ends; a
  hang-up is another way to lose the parent and skips teardown. qemu's two VMs are child
  processes in groups of their own (the qemu groundwork, read from code), so a qemu driver
  that ends this way could leave them running until a clean.
- Not known: whether a closed terminal's SIGHUP reaches a driver in its own group; whether
  the kit should treat SIGHUP as the end of input for every driver, or this is only the
  stopped-process test's artifact.
- To be looked at when the qemu conversion is scoped.
