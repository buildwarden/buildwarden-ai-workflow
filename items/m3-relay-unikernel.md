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
- 2026-12-21 (q2): CLAIM-37's case checks, on a frame link, the lease the
  harness already took; GUEST-16's lookups wait 15 s; the harness's bridges
  stay quiet, and GUEST-4 is the idea guest-4-first-frame-source.
- 2026-12-21: the relay goes back to event-driven I/O, on the hermit-kernel
  fork patched at v0.13.2-bw.2 (55528fa), which fixes the lost wake-ups and
  timed waits that made the reactor hang.

## Decided without Jeff

- The unikernel is a vm-mode relay, as the appliance is: it refuses the build
  link's prefix upstream, and not private addresses, which only a relay on the
  host's own network refuses (GUEST-46).
- The runtime is tokio's timers, with threads that make each socket's
  blocking calls. The design had a mio reactor: built, it hung, since every
  wait leaves a waker behind in Hermit's eventfd and a write wakes the oldest.
  The runtime waits on a bell with no deadline, because a timed futex wait
  woken as it expires panics the kernel. Cost: 100 wake-ups a second when
  idle, and timers up to 10 ms late. mio is not a dependency.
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
- Two forks are fetched, not three: the kernel is linked without hermit-rs.
- With no entropy source std stops before `main`, so the kernel's line is the
  only one, and the VM stays up, idle, without the start line. The relay's own
  check could never run and is not there.
- At most 256 upstream connections and 64 resolver exchanges at once, since
  each holds threads and kernel buffers. A netmask of 0.0.0.0 is refused.
- relay-core: a TLS write now ends once the record is through to the stream
  below. Without it a response could wait for ever in rustls on a slow
  stream. It changes every form of the relay.
- The harness's Linux bridges send no frames of their own; q2 asks about it.
- The harness puts a qemu guest's NICs in slots 2 and 4. In 2 and 3 they
  share an interrupt line on q35, which Hermit takes as edge-triggered: under
  KVM the build link stopped being read. running.md tells an operator the
  same; the kernel's own fix is the idea hermit-pci-level-interrupts.
- `-smoke` runs the unikernel on its kernel interface only. CI's `appliance`
  job is now `images` and builds and runs both.
- executor-initialize gets a v0.2.0 heading: the harness's new import changes
  its go.mod. No requirement changes.
- A malformed `env=` address may be reported by the kernel's panic alone.

## Merge order

1. buildwarden-specs (the harness's qemu launcher).
2. buildwarden-relay, after its pins move to that change.
