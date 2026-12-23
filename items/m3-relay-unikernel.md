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
- 2026-12-22: four more fixes on the hermit-kernel fork, for tag
  v0.13.2-bw.3: a
  thread lost while it is spawned, two UDP sockets on one port, a timer armed
  past an earlier deadline, and x86_64 vector registers switched with the
  thread, since qemu's emulated SHA instructions defeat the lazy switch. The
  harness emulates SHA again, so that the suites prove the last one.
- 2026-12-22 (q3): the fork also makes a non-blocking connect not wait, so an
  unanswered dial gives its place back at CONNECT_TIME; takes legacy PCI
  lines as level-triggered; and applies aarch64's interrupt-map-mask. The
  harness's launcher then keeps qemu's own CPU and device slots for every
  target. bw/v0.13.2 is at 4cc6e0b331111124aacd77ec896955fa882658e8;
  he tags it once the hosts have validated it. The head moved from 96285735,
  which q3's answer names: under KVM that one panicked in its first FPU
  switch.

## Decided without Jeff

- The unikernel is a vm-mode relay, as the appliance is: it refuses the build
  link's prefix upstream, and not private addresses, which only a relay on the
  host's own network refuses (GUEST-46).
- The reactor still closes a TCP connection its peer has not closed on a small
  thread, since Hermit blocks in that whatever the socket's mode. Connecting
  needs none: an unanswered attempt ends when relay-core gives it up, at 10 s,
  and its place comes back (q3). tokio looks at its timers after every task
  (`event_interval(1)`), so that load does not hold a deadline up.
- The fork's kernel also stops a task that waits for I/O from holding the CPU
  while the network has a timer due within 10 ms, and no longer sets the
  timer at every system call. On linux-kvm that took HTTP from 6 to 26 MiB/s
  and small requests from 67 to 686 a second (a local build, x86_64). The
  coordinator chose to put it in before the last native runs; Jeff may still
  leave it out, and it is in commits of its own.
- The kernel boots with interrupts off until its network stack has a device. A
  frame that came before panicked it, one boot in about 1300 on linux-kvm.
- Harness fixes from the first native runs: on darwin a case's origins can bind
  where the last case's connections linger, and a stopped VM's connections
  end with it (`netstack.Stack.Drop`); a closed resolver has freed its port.
- The harness gains `buildenv.Env.ExchangeWithin`, a lookup with a time limit
  of the case's own, for GUEST-16's 15 s; every other lookup keeps 10 s.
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
  each holds kernel buffers. A netmask of 0.0.0.0 is refused.
- relay-core: a TLS write now ends once the record is through to the stream
  below. Without it a response could wait for ever in rustls on a slow
  stream. It changes every form of the relay.
- `-smoke` runs the unikernel on its kernel interface only. CI's `appliance`
  job is now `images` and builds and runs both.
- executor-initialize gets a v0.2.0 heading: the harness's new import changes
  its go.mod. No requirement changes.
- A malformed `env=` address may be reported by the kernel's panic alone.

## Merge order

1. buildwarden-specs (the harness's qemu launcher).
2. buildwarden-relay, whose pins already name that change's head commit: merge
   buildwarden-specs with a merge commit, so that the commit stays on the trunk.
