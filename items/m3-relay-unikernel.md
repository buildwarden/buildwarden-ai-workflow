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
- 2026-12-21 (q1): reproducible images are skipped for now: the kernel
  embeds its build time, so two builds differ.
- 2026-12-21 (q1): one named `unsafe` function in relay-hermit opens the build
  link's packet socket.
- 2026-12-21 (q1): RDSEED or the entropy device is enough to start; with
  neither the relay refuses. Our qemu, firecracker and vz drivers all give
  the device.

## Decided without Jeff

- The unikernel is a vm-mode relay, as the appliance is: it refuses the build
  link's prefix upstream, and not private addresses, which only a relay on the
  host's own network refuses (GUEST-46).
- The runtime is tokio's timers with a small mio reactor in relay-hermit,
  since tokio's `net` does not compile for Hermit from crates.io. No deadline
  uses Hermit's `poll` timeout, which never fires when idle.
- xtask builds the Hermit kernel and links it, instead of the `hermit` crate,
  so the dependency and build-script rules stand unchanged.
- Upstream addressing is static: Hermit chooses DHCP or static at build time,
  and the harness gives static addresses.
- The kernel and loader are built at log level `warn`: at `info` they print
  the command line, and with it the claim token, to the console.
- The harness's qemu launcher takes a `frames` build link too, and runs on
  darwin on that link alone, with its own network stack as the upstream: no
  root, alias or `pf` rule. Its virtio devices become modern only, which
  Hermit needs, for the appliance as well.
- The throughput table groups its rows by the client's network stack, with
  the unikernel in both groups; it is taken on linux-kvm only.
- The unikernel is not released: that needs a shape specification (FORM-15).

## Merge order

1. buildwarden-specs (the harness's qemu launcher).
2. buildwarden-relay, after its pins move to that change.
