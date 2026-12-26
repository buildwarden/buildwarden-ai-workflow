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
- 2026-12-26, on a card (q1): "Yes, correct both". Devices over MMIO may be described by ACPI
  tables, by `virtio_mmio.device=` words or by both in the same order, and the order the kernel
  finds them in counts. An image that stops before it knows whether the machine can power off
  never resets it; one with no power-off may then stay up, halted, until its launcher stops it.

## Decided without Jeff

- No case is added to the suite, so no tag, relay pin or release is needed.
- buildwarden-specs has no `make lint`, which the design names: `make check`, what its CI runs,
  is run instead.
- LINUXVM-25 says "at its first reset, whatever resets it", since a kernel panic with `panic=`
  resets the machine too.

## Merge order

1. buildwarden-specs, then 2. buildwarden-relay. Neither waits for a tag.

## Tried

- 2026-12-24, linux-amd64-tester1, Firecracker 1.18.0 (evidence: the console logs): the kernel's
  clock is `kvm-clock`, and ACPI reports `S0` alone. Its devices come from Firecracker's ACPI
  tables, and the `virtio_mmio.device=` words that name them again fail with `-EBUSY`; the words
  serve only with `acpi=off` (q1). With a reset in place of the power-off, Firecracker exits in about 3 s, only with
  `reboot=k`.
