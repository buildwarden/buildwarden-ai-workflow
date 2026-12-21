# M3 part 1: design

## Decisions

1. **The frame path is in relay-core, on smoltcp, over a frame trait.** The
   trait gives and takes one Ethernet frame per call. On it, the frame path
   does ARP, the DHCP server, DNS on udp/53, and TCP accepted into the
   existing proxy. The recorder and the ledger stay as they are. relay-native
   owns the descriptor. The launch interface follows seam 8 exactly:
   `--mode=host --fd=N`, nothing detected or defaulted. The claim stays
   HTTP/1.1 on loopback TCP. (The brief.)
2. **On Linux too the descriptor is an `AF_UNIX` `SOCK_DGRAM` socket, one
   Ethernet frame per datagram, not a TAP.** One descriptor shape on both
   systems, as `relay-release-forms` FORM-28 and FORM-35 already say. The
   pinned harness's Linux sandbox already hands a host-mode relay such a
   socket as fd 3, so Linux needs no spec or harness change. A driver that
   would hand over a TAP is its own spec item. (Jeff, q1.) At start the
   relay checks that `--fd` is an open `AF_UNIX` socket of type
   `SOCK_DGRAM`, and exits 1 if not, before it serves anything: nix's
   `getsockname` on the number first, then, once the descriptor is
   adopted (decision 4), `getsockopt` for its type. (Jeff, q3.)
3. **On macOS the descriptor is an `AF_UNIX` `SOCK_DGRAM` socket**, the
   shape `VZFileHandleNetworkDeviceAttachment` takes. (The brief.)
4. **One named `unsafe` line, and one admitted second version.**
   relay-native adopts the `--fd` descriptor with `OwnedFd::from_raw_fd`
   once, at start, after the arguments are read and before any thread
   starts or descriptor opens, then uses tokio's safe `UnixDatagram` (full
   async I/O). The `unsafe` is I/O safety alone (the descriptor open and
   owned by nothing else), which the launcher's contract (FORM-35) and the
   call's position guarantee; nix's raw-fd `recv` would carry the same
   hazard unlabelled, and tokio 1.54's `AsyncFd::new` is deprecated as
   unsound. `docs/invariants.md` states the exception and the rule behind
   it: `unsafe` is acceptable where the relay's own code guards what the
   compiler cannot check and the guarded line is a notable simplification
   over the safe alternative; each such site is named, justified in a
   comment and allowed individually. relay-native's lints hold
   `unsafe_code` at deny, not forbid; the source scan allows exactly that
   one site, and a fixture proves any other `unsafe` still fails. (Jeff,
   q3.) relay-core gains one dependency, smoltcp 0.14.0 (0BSD, pure Rust),
   which brings bitflags 1.3.2 beside nix's bitflags 2: `deny.toml` admits
   that one version by a named skip whose comment says why the 2021 release
   is safe to keep, and every other crate stays at one version; nix and
   netlink-packet-route are not moved back. (Jeff, q2.) smoltcp must build
   on the Hermit channel for both Hermit targets, as all of relay-core
   does.
5. **The services are dispatched by destination port alone, as GUEST-6
   requires.** A TCP connection to any address and any port is accepted:
   443 goes to TLS interception, 8300 to the control plane, 53 to DNS over
   TCP, and every other port to the HTTP proxy. The brief's "TCP 80/443"
   reads as this rule, which the pinned suites hold. DNS on 53/tcp is what
   the kernel path already serves; GUEST-6 allows it, and it differs from
   the Go relay (D15).
6. **Each service gets the frame path through relay-core's existing
   `Listener` and `Datagrams` traits.** There is one listener per service,
   fed by the port dispatch in decision 5. There is one datagram socket each
   for udp/53 and udp/67 at the relay's address. The proxy, TLS, DNS,
   control-plane and DHCP code do not change.
7. **The link exists only from the claim.** A host-mode binary has no
   segment of its own (FORM-28). Its relay address, the build environment's
   address and the prefix come from the claim's `build_link` (CLAIM-39). A
   claim without one is refused `400 claim refused: build_link: host mode
   needs one`, and the relay stays claimable. Its build-facing services
   serve before the `200` (CLAIM-45).
8. **The link layer is the Go relay's.** The relay's MAC is
   `02:bd:00:00:00:01`, the IP MTU is 1500, and IPv4 only. The build
   environment's MAC is the source address of the first frame read
   (GUEST-4). Gratuitous ARP for the relay's address goes out every 500 ms
   for the first 60 s after the claim (GUEST-5; a macOS guest needs it).
   Frames that arrive before the claim are read and dropped, and nothing
   answers them.
9. **The upstream refusals of a frame link are enforced (GUEST-46).** On top
   of the build link's own prefix, a host-mode relay refuses loopback,
   unspecified, private (RFC 1918, RFC 4193) and link-local addresses, and
   169.254.169.254 and 100.100.100.200. The relay runs on the host's own
   network, so this is the boundary that keeps the build away from the
   host's services.
10. **The frame path's resources are bounded.** The stack holds a fixed
    number of TCP connections, with fixed buffers. A SYN beyond that number
    gets a RST. The relay and the build's open connections carry on. The
    numbers are constants inside the mechanism. They are the builder's, and
    `docs/running.md` states them.
11. **A failure of the descriptor is handled like a failure of a listener on
    the kernel path.** A send that fails for the moment (`ENOBUFS`,
    `EAGAIN`) drops the frame, as a lossy link would; TCP recovers it. It is
    not logged frame by frame. Any other read or write failure is logged as
    an error, and the relay exits 1.
12. **On macOS the harness runs a host-mode relay as a process of the
    host.** The Linux sandbox does not exist there. In buildwarden-specs,
    the `exec` launcher on `darwin` takes a relay target whose
    `relay.link = "frames"` and refuses any other link with an error that
    says why. It gives the relay its end of `framePair()` as fd 3, and its
    claim endpoint on a free port of 127.0.0.1. Its upstream network is the
    host's own: the `upstream` package already puts every server on a
    documentation-range address, which the relay does not refuse. The
    harness's build environment runs in-process on its end of the socket
    (`buildenv`, `netstack`, `dhcp`), as it does on Linux. The harness
    runs unprivileged and adds no address: those addresses are aliases on
    `lo0` that root adds once, as the test machine's provisioning, with a
    launchd job that adds them again at each boot, since aliases do not
    survive a reboot. A missing one is an error that names it. This is test
    setup only: no BuildWarden user runs sudo or adds aliases for host
    mode. (Jeff, q1.) The README's darwin section lists the addresses and
    the launchd job, and a test keeps that list equal to the `upstream`
    package's. That list is only the 12 documentation addresses the suites
    and the harness use, and a test fails if a case names one it lacks
    (Jeff, 2026-12-21: aliasing all 762 hung the Mac's mDNSResponder).
    macOS lets an unprivileged process bind a port below 1024 on the
    wildcard address only, so on darwin the harness's upstream servers on
    53, 80 and 443 bind that port plus 10000 on their own alias, and the
    same launchd job loads `pf` rules (anchor
    `com.apple/buildwarden-conformance`) that redirect each alias's 53, 80
    and 443 to them on the same alias. Every case keeps its behaviour: a
    closed port is refused by the kernel and 127.0.0.1 is untouched. The
    harness probes every redirect before any case, and a missing one is an
    error that names it and the command. The README gives the aliases and
    the `pf` rules as one command and one launchd job. (Jeff, q4.)
13. **One target file serves both systems.** It is `conformance/targets/
    relay-host.toml` in the relay, with `os` naming linux and darwin, an
    `exec` launcher, `relay.link = "frames"` and argv `--mode=host
    --claim-addr={claim} --fd=3`. On Linux the sandbox runs it; on darwin
    decision 12's start does. The `relay-release-forms` suite stays
    unpinned here, as it is today.
14. **The parity run gains a host-mode pair.** `parity/targets/go-host.toml`
    and `rust-host.toml` run the existing scenario through the harness on
    Linux, so that "recorded exactly as on the kernel path" is checked
    against the Go relay in the same mode. Both are frames links in the
    Linux sandbox; the Go side takes its flags as buildwarden's own
    `relay-host.toml` gives them.

## How it works

**buildwarden-specs** merges first. Its harness change, decision 12, gets a
`conformance` pre-release tag. It changes no `v1.md` requirement.

- `conformance/launch`: on `darwin`, an `exec` relay target on a frames link
  starts as a host process. The steps are the ones `releaseAttachment.run`
  and `startLoopback` take today: create a frame pair, start the process
  with `ExtraFiles`, and wait for the claim endpoint on loopback. The new
  part is the target file's argv and env, with `{claim}` and `{token}`
  substituted. The Upstream side's `attach.Network` is the host's network at
  the documentation addresses the harness needs. A missing address is an
  error that names it and the command that adds it, and never a skip.
- `conformance/target` and the README's "Target files" and "The sandbox":
  say that an `exec` relay on a frames link also runs on darwin, as a host
  process, and that every other combination on darwin is an error.

**buildwarden-relay** comes after, with its pins moved to that
pre-release:

```
relay-native main
  parse args (FORM-28/29), per OS:
    linux: container | host | vm        macos: host        else: refuse at start
  host mode:
    check --fd is an open AF_UNIX SOCK_DGRAM socket, else exit 1
    serve the claim endpoint at --claim-addr (unchanged)
    on a claim with build_link:
      frames = FrameIo(fd)           # relay-core's frame trait: recv/send one frame
      link   = relay_core::frames::Link::start(frames, build_link, rng)
               # smoltcp interface, any-IP; ARP; gratuitous ARP; port dispatch
      services = link.listeners() + link.datagrams(53) + link.datagrams(67)
      relay_core::start(claim, services, kernel dialer upstream, host-mode refusals)
    serve until SIGTERM/SIGINT (unchanged exit rules)
```

relay-native's code that is not vm- or container-specific moves to code
shared by Linux and macOS: the claim listener, the upstream dialer and
resolver sockets, signals, the log and the core limit. Netlink and the vm
interface stay Linux-only. The builder chooses the layout.

relay-core's frame path is new code. Hermit's frame source (M3 part 2)
reuses it, so it does not depend on relay-native.

## What a user sees

`docs/running.md` changes as follows.

Launch:

```
relay --mode=host --claim-addr=<address>:<port> --fd=<n>
```

- `--fd` is a decimal number from 3 to 2147483647, with no sign and no
  leading zero. It is taken in host mode only. 0, 1 and 2 are the launcher's
  streams and the relay's log.
- On macOS, host mode is the only mode.
- On Windows the binary still refuses to run, now with `relay: runs on Linux
  and macOS only` (exit 1).

New and changed refusals (exit 2, as today):

```
relay: --mode=<v> is not a mode this binary runs: give container, host or vm     (Linux)
relay: --mode=<v> is not a mode this binary runs: give host                      (macOS)
relay: --fd is missing: host mode takes the build link's frame descriptor
relay: --fd=<v> is not a descriptor number from 3 to 2147483647
relay: --build-if is taken in vm and container mode only
```

The line `relay: --mode=host: this binary does not run host mode` goes
away. The usage block lists the modes of the system it runs on:

```
usage: relay --mode=container --claim-addr=<address>:<port> --build-if=<name>
       relay --mode=host --claim-addr=<address>:<port> --fd=<n>
       relay --mode=vm --claim-addr=<address>:<port> --build-if=<name>
       with the claim token in WARDEN_CLAIM_TOKEN
```

On macOS the usage block has the host line only.

Exit status 1, new cases:

- At start, `--fd` does not name an open datagram socket:
  `relay: --fd=<n> is not a datagram socket: host mode takes the build link's frame socket (<reason>)`.
- While serving, the frame descriptor fails (decision 11).

Log:

- At start, the log gives `fd <n>` where vm and container mode give the build
  interface.
- At the claim, it gives the relay's address and the build link, as it does
  today.
- The first time a frame is read, it logs `build environment MAC <mac>`.

Claim reply: `400 claim refused: build_link: host mode needs one`.

Ports, host mode, on the frame link only:

- ARP for the relay's address.
- udp/67, the lease.
- udp/53 at the relay's address.
- TCP to any address and port, served by port as decision 5 says.
- ICMP: what smoltcp answers by default; `docs/running.md` states it as
  built. GUEST leaves it undefined.
- Nothing else is answered, and no frame that is neither ARP nor IPv4 is
  answered.

The claim endpoint is TCP at `--claim-addr`, as in every mode.

Harness (buildwarden-specs): an `exec` relay target on a `frames` link runs
on darwin (decision 12). Any other darwin relay target is an error:
`<file>: on darwin the exec launcher starts a relay on a frames link only`.

## Defaults and fallbacks

None added.

- No mode detection.
- No `--fd` default.
- No segment of its own: a claim without a `build_link` is refused.
- No clock fallback for smoltcp's random seed. The seed and the TCP initial
  sequence numbers come from the OS's random source, and FORM-33's rule
  holds: the relay blocks or refuses rather than seed from anything else.
- The constants in decisions 8 and 10 are fixed values. Nothing configures
  them.

## Security

The build reaches the relay's own TCP/IP stack, which parses untrusted
frames. Host mode runs on the host's network, not in a VM or a namespace.
The posture holds for these reasons:

- The relay code has one `unsafe` call, the frame socket's adoption, named
  and guarded, and no other (decision 4). smoltcp is a pure-Rust dependency
  that cargo-deny admits, with bitflags 1.3.2 as the one crate at a second
  version.
  A change to `crates/`, `Cargo.toml` or `Cargo.lock` raises the security
  trigger.
- On the frame link, only ARP, IPv4, udp/53, udp/67 and TCP are answered.
  No datagram of the build's is forwarded, and IPv6 is not built
  (GUEST-7).
- GUEST-46's refusals keep the build off loopback, private, link-local and
  metadata addresses (decision 9). Without them, a host-mode relay would
  hand the build the host's own services. The suite's refusal cases check
  them.
- The services are on the frame link alone (GUEST-57). The claim endpoint is
  TCP on the address the launcher gives, and it requires the token, as in
  every mode.
- TCP sequence numbers and ports come from the OS's random source (spike
  report: a clock seed made them guessable).
- A build cannot exhaust the relay through the stack (decision 10).
- The relay adopts only the descriptor `--fd` names.

On macOS the relay is an unsandboxed host process, as the Go relay is on vz
today. Harness side: the macOS run is an unprivileged process of the host
and changes no network. The documentation-range aliases on `lo0` and the
`pf` redirect of their ports 53, 80 and 443 are the test machine's
provisioning (decision 12); they touch only those addresses, are not
routed beyond the machine, and no BuildWarden user needs them.

## Tests

- **relay-core unit tests,** over an in-memory frame pair:
  - ARP is answered for the relay's address only (GUEST-3).
  - The MAC is learned (GUEST-4).
  - The gratuitous ARP schedule holds, on paused time (GUEST-5).
  - TCP to any address and port is accepted and dispatched by port
    (GUEST-6, decision 5), including a reused 4-tuple right after a close.
  - Only udp/53 and udp/67 are served, and other EtherTypes are dropped
    (GUEST-7).
  - The DHCP lease works over frames.
  - The refusal list holds (GUEST-46).
  - A connection past the bound gets a RST (decision 10).
  - These tests also run on the Hermit channel, as relay-core's tests do.
- **relay-native argument tests,** for each refusal and usage block above,
  per OS through cfg.
- **Conformance, Linux:** the five pinned suites against `relay-host.toml`,
  in CI's `conformance` job and on **linux-kvm** with `cargo xtask
  conformance run` as root, on the sandbox's frames link.
- **Parity, Linux:** the scenario on the host-mode pair (decision 14), in
  CI's `parity` job and on **linux-kvm**.
- **Conformance, macOS (macos-vz):** `cargo xtask conformance build` and
  `run` on the macbook. They build relay-native for `aarch64-apple-darwin`
  and run the five pinned suites against `relay-host.toml` through decision
  12's darwin start, unprivileged, with the launchd job of the `lo0`
  aliases and the `pf` redirect installed once by root, as the harness README says. Every case passes, the DHCP, DNS, HTTP and HTTPS ones included.
  That is use cases 2 and 3 on macOS. No VZ VM is booted: the harness's
  socket pair has the attachment's shape, and VZ itself is M6's.
- **buildwarden-specs:** the darwin start has its own `go test`, against
  the fixture relay as a host process. It is also run on the macbook by the
  relay's run above.
