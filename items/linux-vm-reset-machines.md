# The shape linux-vm/v1 allows a machine that ends by a reset

## What and why

The firecracker driver is to boot the relay's released image, which `linux-vm/v1` does not allow on
Firecracker: it has no power-off, no PCI bus by default and no CMOS clock. The released image
(v1.0.0-dev.1) already resets such a machine and boots there. relay-shape-linux-vm's q2 left
Firecracker's rule to its own item, this one.

## Decided by Jeff

- 2026-12-26: the brief, approved in words in the thread "Move Firecracker driver to new relay".
  Priority 4.
- 2026-12-26, on a card: "Approve both designs", this one and firecracker-relay-vm's.

## Decided without Jeff

- No case is added to the suite, so no tag, relay pin or release is needed.

## Tried

- 2026-12-24, linux-amd64-tester1, Firecracker 1.18.0 (evidence: the console logs): the kernel's
  devices come from `virtio_mmio.device=` words, its clock from `kvm-clock`, and ACPI reports `S0`
  alone. With a reset in place of the power-off, Firecracker exits in about 3 s, only with
  `reboot=k`.
