# M3 part 2: the relay as a Hermit unikernel, on qemu

## What and why

The relay has no unikernel form: `relay-hermit` is an empty main. This item
makes it run relay-core on Hermit, boots it under qemu through the conformance
suites, and compares the throughput of the relay's forms.

## Decided by Jeff

- 2026-12-21: part 2 is two items: this one (the image, qemu and the
  comparison), then m3-unikernel-firecracker-vz.
- 2026-12-21: throughput has no hard bar; he wants comparable numbers across
  the forms, to get an idea of them.
- 2026-12-21: no driver changes; TLS stays on graviola and a run-time failure
  under Hermit comes back to him; the claim stays on TCP.
