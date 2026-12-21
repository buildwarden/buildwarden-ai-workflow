# M3 part 1: the relay's frame path and host mode

## What and why

The Rust relay runs only on the kernel path. Host mode (Ethernet frames from a
file descriptor, the relay's own TCP/IP stack on smoltcp) is what vz needs to
adopt the Rust relay in M6, and the frame stack is what the Hermit unikernel
(M3 part 2) reuses. Linux and macOS; not Windows.

## Decided by Jeff

- 2026-12-21 (q4): on darwin the harness's upstream servers on 53, 80 and
  443 bind that port plus 10000 on their own `lo0` alias, unprivileged, and
  `pf`, loaded by the same one-time root launchd job as the aliases,
  redirects each alias's low ports to them. It replaces the shared wildcard
  socket (`attach.Shared`), which could not refuse a Failing resolver's UDP
  (GUEST-16) and answered 127.0.0.1 on 80 and 443 (GUEST-57).
- 2026-12-21: on darwin the harness needs only the 12 documentation
  addresses the suites and the harness use as `lo0` aliases
  (`upstream.HostAddresses`), not all 762: that many aliases hung the
  Mac's mDNSResponder. A test fails if a case names an address not listed.
- 2026-12-20: the reworded "--mode is missing" refusal is accepted as the branch has it (Linux: give --mode=container, --mode=host or --mode=vm; macOS: give --mode=host), closing f1.

- 2026-12-19: M3 is split in two; this is part 1, part 2 (the unikernel on
  qemu, firecracker and vz, with throughput) is scoped once this works.
- 2026-12-19: Linux stays in, though no Linux driver needs host mode: it is
  near-free and the cheap test of the frame path.
- 2026-12-19: no host mode on Windows: no frame transport exists there, and the
  Hyper-V driver's relay VM does not need one.
- 2026-12-19: S4 is left out of the program: a non-TCP claim endpoint is scoped
  only when a supported driver needs it or a feature request is filed. The
  program design's S4 removal rides with M3 part 2.
- 2026-12-19: priority 5; buildwarden-specs added to the macbook's
  repositories so macos-vz can validate this item.
- 2026-12-19 (q1): the descriptor is an `AF_UNIX` datagram socket on Linux
  too, one shape on both systems, with no spec or harness change for Linux;
  the brief's TAP was the scoping session's wording, not a requirement. The
  Mac's test addresses are `lo0` aliases that root adds once as the
  macbook's provisioning (a launchd job, since aliases do not survive a
  reboot); the harness runs unprivileged. This is test setup only: no
  BuildWarden user runs sudo or adds aliases for host mode. The relay's
  work entry waits for buildwarden-specs.
- 2026-12-20 (q2): relay-core takes smoltcp 0.14.0, and `deny.toml` admits
  bitflags 1.3.2, its dependency, by one named skip whose comment says why
  the 2021 release is safe to keep. nix and netlink-packet-route are not
  moved back to match; every other crate stays at one version.
- 2026-12-20 (q3): one named `unsafe` line. relay-native adopts the `--fd`
  descriptor with `OwnedFd::from_raw_fd` once at start, before any thread
  or descriptor, then uses tokio's safe `UnixDatagram`, and refuses a
  descriptor that is not an `AF_UNIX` `SOCK_DGRAM` socket. The invariants
  state the exception and its rule: `unsafe` where our own code guards what
  the compiler cannot check and the guarded line is a notable
  simplification, each site named, justified and allowed individually.

## Decided without Jeff

- Native build on the macbook after validate/macos-vz failed at relay aaeb801: the relay's
  connected resolver socket now sends with send, not send_to, which macOS refuses
  (EISCONN), with a test (relay 5a27dac); the darwin harness's frame pair gets 4 MiB
  buffers, as the Linux sandbox's pair has, since darwin's 4 KiB default dropped bursts
  of frames (specs c7eeae3); the relay's interim pins move to c7eeae3. No check changed.
- f11: the darwin frame pair's buffers are not optional. A refusal of the 4 MiB
  SO_SNDBUF or SO_RCVBUF stops the start, naming the option and the size, rather than
  running on darwin's 4 KiB default, where the suites fail at the relay's bodies with
  no cause named (specs a97e5c2); the relay's interim pins move to a97e5c2.
- The frame link dispatches TCP by port alone, as GUEST-6 requires (443 TLS,
  8300 control, 53 DNS over TCP, anything else the proxy). The brief's "TCP
  80/443" means this, and the pinned suites hold it. 53/tcp as DNS matches
  the kernel path.
- The link layer copies the Go relay's: MAC 02:bd:00:00:00:01, MTU 1500,
  IPv4 only, and gratuitous ARP every 500 ms for 60 s, here counted from the
  claim. A host-mode binary has no link before the claim.
- `--fd` accepts 3 to 2147483647. 0, 1 and 2 are the launcher's streams and
  the relay's log.
- The frame stack has a bounded connection pool, and a RST answers anything
  past it. A transient send failure drops the frame; any other descriptor
  failure exits 1, as a dying listener does on the kernel path.
- On macOS the harness's exec launcher runs a frames-link relay as a host
  process: its claim on loopback, its upstream at the documentation
  addresses. The brief left this to the design.
- Parity gains a host-mode pair (Go vs Rust), which checks "recorded exactly
  as on the kernel path".
- At start the relay checks that `--fd` is an open `AF_UNIX` `SOCK_DGRAM`
  socket and exits 1 naming why if not (an environment fault, FORM-35, not
  a malformed argument).
- The harness README lists the Mac's alias addresses and the launchd job,
  and a test keeps that list equal to the `upstream` package's set.
- No VZ VM is booted in this item's tests. The harness's socket pair has the
  same shape, and VZ itself belongs to M6.
- The refusal for a missing `--mode` lists the system's modes as the other
  mode refusals do (`give --mode=container, --mode=host or --mode=vm` on
  Linux, `give --mode=host` on macOS); the design listed only the others.
- The stack runs smoltcp on `Medium::Ip` with `any_ip`, behind a hand-written
  Ethernet and ARP layer; DHCP (67) and DNS over UDP (53, relay address
  only) are answered outside it. After the first frame from the guest, every
  frame, the lease's replies included, goes to its learned MAC (GUEST-4).
- The pool holds 256 connections with 64 KiB buffers each way. A connection
  the relay has closed lingers up to 60 s, so the guest gets its FIN and
  data rather than a reset.
- The proxy now flushes each reply before reading the next request and
  before it returns. The kernel path hid the missing flush; the frame path
  lost the end of large replies (GUEST-49). A test holds it.
- The kernel path's code (bind, container, vm sockets) moves to a
  Linux-only module, so a macOS build carries only host mode.
- `xtask conformance build` stages `aarch64-apple-darwin` on macOS, builds
  the image only on Linux, and checks each system's launch refusals.
- The parity driver gains the frame-link build side, for the host pair.
- The collector client takes a reply that came after a whole body (empty
  or of known length) was sent, even before `finish`, as the reply; only a
  streamed body's earlier reply is "answered before the body ended". The
  trunk's client read it as early, a race a host-mode relay on loopback
  lost now and then (COLLIN-29 at validate/linux-kvm, 1b1c58c).
- The `pf` rules go into the anchor `com.apple/buildwarden-conformance`,
  which macOS's own `/etc/pf.conf` already evaluates, so `pf.conf` is not
  edited; the high ports are the low ones plus 10000 (10053, 10080, 10443);
  and the harness probes every redirect (TCP on 53, 80 and 443, UDP on 53,
  at each alias) before any case, so a machine without them fails once,
  naming the command. The README's job is `com.buildwarden.conformance`,
  and replaces an aliases-only job.
- The suites' pins move to buildwarden-specs PR #19's head (67ad4fe, after
  its merge of #20's truststore cases) as the interim pin, relaxed, added to the
  trunk's list of interim commits beside #18's and #20's; they move to its
  tag once it merges and is tagged.

## Merge order

1. buildwarden-specs #19 (the darwin start for a frames-link relay).
2. buildwarden-relay #13, after its pins move to the specs tag.
