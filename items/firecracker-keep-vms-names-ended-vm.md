# --keep-vms says that the build VM is still running when it has already ended

Seen in firecracker-relay-vm's linux-kvm round, 2026-12-26, and on the trunk at 2f33fcd: after a
finished build, warden prints `--keep-vms: left the build VM running on slot 0 (pid N)`, and so does
the driver's own line, but that VM has ended. The guest resets when its script ends (direct boot: init
exits and the kernel panics; a disk image: the seed's `reboot -f`), and Firecracker exits 0. Only the relay VM still runs. The driver's teardown lists each VM
without looking whether its process lives.

To scope: name only what still runs, or keep the build VM up for inspection, as `--keep-vms`'s help
text says ("leave VMs, disks and the work dir in place"). Whether the other drivers do the same has
not been checked.
