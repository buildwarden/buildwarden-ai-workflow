# linux-vm-reset-machines: design

Refs: specs = buildwarden-specs at `origin/program/componentization`, `relay-shape-linux-vm/v1.md`;
relay = buildwarden-relay at `origin/program/componentization` (5ea81f8), release `v1.0.0-dev.1`.

## Decisions

1. **The brief's approach, unchanged.** `linux-vm/v1` gains rules for a machine such as
   Firecracker's, in the same document. The entry, its schema, its files and the boot words do
   not change. Why: the released files already boot there; a shape of its own would publish them
   twice.
2. **The rules are for `amd64`, and name properties, not Firecracker**, which is their example
   beside qemu and Virtualization. Why: `arm64` has PSCI's power-off everywhere, and no image has
   been booted on Firecracker for it.
3. **Devices (LINUXVM-8, LINUXVM-9).** On `amd64` the two network devices and the entropy device
   may instead all be virtio over MMIO, described to the kernel by ACPI tables, by a
   `virtio_mmio.device=` word each on the command line, or by both in the same order. The order
   the kernel finds them in is what counts, as it already is for PCI. All on PCI or all on MMIO,
   never a mix. Why: it is what was tried. Firecracker gives both, and the kernel takes the ACPI
   ones; the words serve only with `acpi=off` (q1).
4. **Clock (LINUXVM-10).** On `amd64`, the CMOS real-time clock or KVM's paravirtual clock.
   Why: Firecracker has no CMOS clock, and the image takes the time from KVM's.
5. **The machine's end (LINUXVM-25).** A machine either powers off, as now, or, on `amd64` with no
   ACPI S5, can be reset by the keyboard controller. For the second the launcher MUST give
   `reboot=k`, MUST end the machine at its first reset, and MUST NOT let it boot again. Why:
   a second boot would offer the claim again with the same token.
6. **The image (LINUXVM-22, LINUXVM-23).** Where they say "power the machine off": the image MUST
   power it off where its kernel can, and otherwise MUST reset it. It MUST NOT reset a machine
   that can power off. An image that stops before it knows whether the machine can power off
   MUST NOT reset it: it uses the power-off, and a machine that has none may then stay up,
   halted, until its launcher stops it. Why: that is what the released image does; the relay
   never started, so nothing can be claimed (q1).
7. **The line limit (LINUXVM-24)** counts the words the hypervisor adds.
8. **No case is added to the suite.** The harness's machine powers off, so `not-machine-checked.txt`
   says that the reset is the image builder's to check: relay's `cargo xtask appliance check`
   resets a machine with no power-off on x86_64, and its CI runs the suites under Firecracker.
   So there is no tag, no relay pin and no release.

## How it works

- **specs**: `v1.md` (Scope, LINUXVM-8 to 10, 22 to 25, The command line, Versioning), with
  "such as Firecracker's" gone from what is outside the document; `CHANGELOG.md` under v0.1.0;
  `not-machine-checked.txt`.
- **relay**, docs only: `docs/running.md` "How the VM ends" no longer says that the shape allows
  only machines that power off and that no launcher may rely on the reset, and says how a boot
  that stops before the init knows its machine ends.

**Merge order**: specs, then relay. Neither waits for a tag.

## What a user sees

None.

## Defaults and fallbacks

None.

## Security

A relay must never be claimable twice with one token. A machine that resets could boot again, so
Decision 5 puts the end on the launcher as a MUST and Decision 6 keeps the reset off machines that
can power off.

## Tests

- specs: `make test` and `make lint`; every requirement is cited by a case or listed.
- relay: its gate.
- No native host. Firecracker itself is `firecracker-relay-vm`'s round.
