# M3 part 2: the relay as a Hermit unikernel, on qemu: design

## Decisions

1. **relay-hermit runs relay-core** on M3 part 1's frame path over the raw
   build-link NIC (Hermit's packet socket). Upstream and the claim are TCP on
   Hermit's own stack and NIC. The images, for x86_64 and aarch64, are built
   from the pinned Hermit forks and are not reproducible yet (q1). Each
   architecture has a qemu conformance target. TLS stays on graviola; a
   run-time failure under Hermit stops the work and goes to Jeff. Throughput
   is measured with one repeatable workload and recorded as evidence. (The
   brief.)
2. **It is a vm-mode relay.** The unikernel is a VM with a build NIC and an
   upstream NIC, as the appliance is, so it follows CLAIM-36 to CLAIM-38 and
   refuses upstream only what vm mode refuses, the build link's own prefix
   (GUEST-46). The host-mode refusals of private addresses guard a relay on
   the host's own network, which this one is not on. relay-core's
   `Segment::frames` is therefore false here, though the link carries frames.
3. **The build interface holds no address before the claim.** A claim without
   a `build_link` is refused (CLAIM-38), and so is one whose prefix holds the
   upstream address or gateway, or equals or lies inside the upstream network
   (CLAIM-36).
4. **The async runtime is tokio with timers only, and a reactor of
   relay-hermit's own on mio.** tokio 1.54's `net` does not compile for Hermit
   (socket2 has no Hermit support), and Hermit's patched forks of both are git
   sources, which `deny.toml` refuses. mio 1.2 supports Hermit from
   crates.io. relay-hermit implements relay-core's `io` traits on it;
   relay-core does not change for this.
5. **No deadline rests on a Hermit `poll` timeout.** The reactor waits
   without one and is woken; every deadline is tokio's. The kernel fork is at
   `v0.13.2-bw.3` (Jeff, q2 and q3): it fixes the event descriptor's lost
   wake-ups, without which the reactor hangs, the timeout that never ended an
   idle `poll`, and the panic of a timed wait woken as it expires. Its connect
   on a non-blocking socket does not wait: the relay connects through its
   reactor, and closes an attempt not answered within relay-core's
   `CONNECT_TIME`, so that its place among the upstream connections comes back.
6. **One function in relay-hermit holds `unsafe`** (Jeff, q1): it opens the
   packet socket (`hermit_abi::socket`) and adopts the descriptor
   (`OwnedFd::from_raw_fd`), once, before the reactor starts. Reads and writes
   then go through safe std and mio types. No safe API opens a packet socket
   on Hermit. `docs/invariants.md` names the site, and the source scan and
   `check-pins` allow exactly it, as they do host mode's.
7. **The kernel is linked by xtask, not through the `hermit` crate.** That
   crate would be a git source, has `cc` in its graph and builds the kernel
   from a build script. xtask builds `libhermit.a` from the pinned fork and
   links it with rustc flags, so `deny.toml` and "No build scripts" stand
   unchanged.
8. **Upstream addressing is static**, from the kernel command line. Hermit
   chooses DHCP or static when the kernel is built, and the harness gives
   static addresses. An image that takes DHCP is left to the item whose
   launcher needs one.
9. **An entropy source is required** (Jeff, q1): the processor's `RDSEED` or
   the virtio entropy device. With neither, the kernel fails closed and the
   relay does not start. This is FORM-33's rule. The harness always gives the
   device.
10. **The token stays out of the console.** The kernel and the loader print
    the command line at their default log level, so both are built at `warn`.
11. **The harness's `qemu` launcher also takes a `frames` build link, and runs
    on darwin with that link only.** The guest's build NIC is then one end of
    a datagram socket pair, as a host-mode relay's descriptor is. On darwin
    the upstream NIC is a second such pair, to the harness's own network stack,
    which holds every documentation address. No root, `lo0` alias or `pf` rule
    is needed, and qemu's user networking, which reaches the host's loopback,
    is not used.
12. **The throughput table groups rows by the build side's network stack.**
    Host mode's client is the harness's in-process stack; the kernel path's and
    the appliance's is the Linux kernel's. A number compares only within a
    group. The unikernel runs in both groups and so relates them.
13. **Nothing is released.** A released unikernel is a shape with a
    specification of its own (FORM-15), which this item does not write.

## How it works

buildwarden-specs merges first and buildwarden-relay second, with its pins
moved to that change.

### The harness (buildwarden-specs, `conformance/`)

No `v1.md` changes.

- The target format gains what "What a user sees" lists.
- Every virtio device of the `qemu` launcher is modern only
  (`disable-legacy=on`), which Hermit requires: it skips transitional ones.
  This applies to the appliance targets too.
- The launcher's command line hides no weakness of a guest's kernel: qemu
  chooses the devices' slots, and the CPU under TCG is `max`, for every target
  (Jeff, q3). What Hermit could not work on there is fixed in its fork: vector
  registers are switched with the thread on x86_64, PCI interrupt lines are
  level-triggered, and aarch64's `interrupt-map-mask` is applied.
- A `frames` build link is `-netdev dgram` on an inherited descriptor (qemu
  7.2 or later). On Linux the upstream NIC stays the sandbox's tap.
- On darwin the accelerator is `hvf`, with no emulation in its place. The
  upstream frame links of all instances meet in one harness stack, which is
  the attachment's Claim and Upstream network.

### The image (buildwarden-relay)

`cargo xtask unikernel build`, for one architecture:

```
fetch the three forks at pins.toml's commits, refuse any other
loader:  the fork's xtask, on toolchains.hermit-loader
         x86_64: x86_64-multiboot     aarch64: aarch64-elf
kernel:  the fork's xtask, on toolchains.hermit, no default features, with
         acpi pci kernel-stack virtio-net net-packet virtio-rng tcp udp
         (and fsgsbase on x86_64)
relay:   relay-hermit, release, -Zbuild-std, linked with libhermit.a
         aarch64 with +aes,+sha2, as the gate builds it
write target/unikernel/<arch>/{loader,relay}
```

Every cargo command uses the lock file as committed, and the environment
variables the kernel would compile in as addresses (`HERMIT_IP` and its like)
are cleared.

Two builds of the same source differ, because the kernel embeds its build
time (Jeff, q1). The kernel fork moves to `v0.13.2-bw.3` (Jeff, q3), the other
forks stay at the commits `pins.toml` has, xtask changes
nothing in their checkouts, and no check compares two builds.
docs/running.md says that the image is not reproducible.

### relay-hermit

```
read the environment; refuse to start on any missing or malformed value
open the packet socket: the build link's frames
start the reactor thread; start tokio with timers
start relay-core's frames::Link; its frames are dropped until the claim
listen on <HERMIT_IP>:8301 and serve the claim endpoint, mode vm
on a claim with a build_link:
  refuse it if the upstream network uses it (CLAIM-36)
  start the link on it: ARP, lease, DNS, TCP by port, as in host mode
  answer 200 and close the listener (CLAIM-47)
serve until the VM is stopped
```

The code that serves the link's ports, now relay-native's (`platform.rs`), is
shared, not copied. The builder chooses its home.

## What a user sees

**Kernel command line** of the unikernel, each value required:

| Word | Value |
|---|---|
| `env=HERMIT_RAW_MAC=` | the MAC address of the build link's NIC |
| `env=HERMIT_IP=` | the upstream address, a dotted quad |
| `env=HERMIT_MASK=` | its netmask, a dotted quad |
| `env=HERMIT_GATEWAY=` | its gateway, a dotted quad |
| `env=WARDEN_CLAIM_TOKEN=` | the claim token, RFC 6750 b64token characters |

The claim address is `<HERMIT_IP>:8301`. The NICs may come in any order.

**Refusals**, on the console, every problem on its own line, then status 2:

```
relay: <NAME> is not set: the launcher gives <what> in it
relay: HERMIT_RAW_MAC=<v> is not a MAC address
relay: <NAME>=<v> is not an IPv4 address
relay: HERMIT_MASK=<v> is not a netmask
relay: WARDEN_CLAIM_TOKEN is empty
relay: WARDEN_CLAIM_TOKEN holds characters a bearer token may not
relay: unknown argument "<arg>"
```

`<what>` is the value's description in the table above. The kernel reads the
addresses before the relay does: on a malformed one it may panic first, and
the relay's line is then not printed.

Status 1:

```
relay: no build link: no network device has the MAC address <mac>
relay: no upstream link: no network device but the build link's
```

A frame link or a listener that dies, and `500 relay start failed: `, exit 1
as in the other forms.

**Console**: the serial port, `ttyS0`'s on x86_64 and the PL011 on aarch64.
It carries the relay's log in the format docs/running.md gives, and the
kernel's and loader's lines from `warn` up. The start line is
`relay <version> started: mode vm, claim address <address>:8301, build link <mac>`.
The kernel ends with `exit status <n>` and the VM powers off. There is no
signal: a relay that has completed serves until its VM is stopped.

**Claim refusals**: `400 claim refused: the build link holds no IPv4 address
and the claim has no build_link`, and `400 claim refused: build_link
<prefix> is in use: the upstream link holds <address>/<len>`.

**Commands** (buildwarden-relay):

- `cargo xtask unikernel build [-arch x86_64|aarch64]`, by default the host's.
  Linux and macOS.
- `cargo xtask conformance run -target relay-unikernel-...`. A unikernel
  target runs only when named or by `-smoke`, as an appliance's does, and is
  refused when it is not built. `-smoke` gains the x86_64 unikernel.
- `cargo xtask bench build` and `cargo xtask bench run`, Linux, `run` as root.

**pins.toml**: `toolchains.hermit-loader = "nightly-2026-08-15"`. The loader
needs a newer nightly than the kernel, and a later one built a loader that
hangs (spike report).

**Target files** (`conformance/targets/`), each `launcher = "qemu"`, mode
`vm`, with `pre_claim_address = false`, `no_resolver_config` and
`token_required`:

| File | `os` | Machine | `link` |
|---|---|---|---|
| `relay-unikernel-x86_64.toml` | linux | `q35` | `ip` |
| `relay-unikernel-x86_64-frames.toml` | linux | `q35` | `frames` |
| `relay-unikernel-aarch64.toml` | darwin | `virt,gic-version=3` | `frames` |

**Target format** (buildwarden-specs):

- `qemu.append` takes `{upstream_mask}`, the netmask, and `{build_mac}`, the
  build NIC's MAC address.
- `qemu.initrd_addr`, optional, is the guest address at which qemu's
  `guest-loader` places `initrd`. aarch64 needs it: qemu ignores `-initrd` for
  a kernel that is not Linux's.
- A `qemu` relay's `relay.link` may be `frames`, and it then declares
  `pre_claim_address = false`, as on an `ip` link. For the other launchers
  that key stays an `ip` link's.
- On darwin a `qemu` relay on an `ip` link is an error: `<file>: on darwin the
  qemu launcher starts a relay on a frames link only`. The existing darwin
  error for the `exec` launcher keeps its words for `exec` and `oci`.

**Documents**: docs/running.md gains "The unikernel"; docs/invariants.md,
CONTRIBUTING.md, SECURITY.md's scope, both README files, `AGENTS.md` and the
harness's package comments change with what they describe.

## Defaults and fallbacks

- `xtask unikernel build` builds the host's architecture without `-arch`.
- `qemu.initrd_addr` absent: `-initrd`, as today.
- The claim port is 8301, fixed, as the appliance's.
- The entropy source is `RDSEED` first, then the device (decision 9).
- Hermit has built-in addresses for a missing `HERMIT_IP`, `HERMIT_MASK` or
  `HERMIT_GATEWAY`. The relay does not rely on them: it refuses to start.
- On Linux the harness still falls back from KVM to emulation and says which.
  `bench run` does not: without `/dev/kvm` it is an error.

## Security

- **The build link.** The kernel gives the build NIC to the packet socket and
  never to its own stack, so only relay-core moves a byte between the two
  NICs. Without `HERMIT_RAW_MAC` the kernel could take the build NIC as its
  own; the relay then exits before it listens or serves anything.
- **The upstream side** has one listener, the claim's, closed at the `200`
  (GUEST-57). There is no firewall in the image: nothing else listens there.
- **Private upstream addresses are reachable**, as in every vm-mode form. A
  driver that gives the VM a network reaching the host's own services must
  account for it; no driver adopts the image here.
- **Memory safety.** Hermit has one address space, so the relay's `unsafe`
  and the kernel's are not isolated from each other. The relay's is decision
  6's one function.
- **Entropy and time.** Decision 9; the clock is the machine's RTC, which qemu
  gives on both architectures (FORM-34).
- **The token** is on the command line, as the appliance's, visible in the
  host's process list. It is not on the console (decision 10).
- **Supply chain.** The kernel's and loader's dependencies are linked into the
  image and are outside `deny.toml`'s graph. What holds them is the forks'
  commits in `pins.toml` and the lock files in those commits.
  docs/invariants.md says so. Since the image is not reproducible, nobody can
  confirm one by rebuilding it; none is released (decision 13).
- mio and hermit-abi become direct dependencies of relay-hermit, from
  crates.io.

## Tests

Shown while designing, by a small program on the pinned forks under qemu's
emulation, on both architectures (`-cpu max` for x86_64, `cortex-a72` for
aarch64): graviola's random source, P-256 key generation, AES-GCM and all four
key-exchange groups; frames both ways on the packet socket; an accepted TCP
connection. On x86_64 also: frames and connections after an idle spell,
tokio's timers beside the reactor, an outbound connection, and the refusal
with no entropy source. Not shown: KVM, HVF, and a TLS handshake.

- **relay-hermit unit tests**, on the host: the environment's parsing and each
  refusal; CLAIM-36's check against the upstream network. What can only
  compile for Hermit is held by the suites.
- **relay-core**: a frame link in vm mode allows a private upstream address
  and refuses the build link's prefix.
- **xtask**: fixtures for a second `unsafe` beside the packet socket's, and
  for relay-hermit's lint table; an unpinned fork commit is refused.
- **buildwarden-specs**: `go test` of the new keys and placeholders, the qemu
  command line for each link and system, and the shared darwin upstream
  network, with two instances on it at once.
- **CI** (relay): one job builds both images and runs the smoke cases on
  x86_64 under KVM. `qualification.yml` runs every suite against both x86_64
  targets.
- **linux-kvm**: `conformance run` of every suite on both x86_64 targets and,
  since the launcher's devices changed, on the x86_64 appliance; a boot with
  no entropy device and `RDSEED` masked, which must not reach the start line;
  a search of a run's console for the token, which must find nothing; then the
  throughput table.
- **macos-qemu**: `unikernel build`, then every suite on
  `relay-unikernel-aarch64`, under HVF and unprivileged.

### Throughput

`bench/` holds a Go driver on the conformance harness, as `parity/driver` is.
It claims each form with capture mode `none`, so bodies are hashed into the
ledger and not stored, and checks after each run that the ledger holds every
byte. The workload, against the harness's origin:

| Case | What |
|---|---|
| HTTP | one connection, one 256 MiB body |
| HTTPS | the same, intercepted |
| HTTPS x 8 | eight connections, 32 MiB each |
| Small | 1,000 HTTPS requests of 1 KiB on one connection, in requests per second |

Each case runs once to warm up and then five times. The rows, on linux-kvm:

| Build side | Forms |
|---|---|
| Linux's stack (`ip`) | unikernel, appliance, Rust relay in vm mode, Go relay in vm mode |
| The harness's stack (`frames`) | unikernel, Rust relay in host mode, Go relay in host mode |

The table gives the median, lowest and highest of the five, and above it the
machine, CPU, kernel, qemu version, the commits of both relays, the forks and
the harness, and each form's CPUs: a VM has one, a process all of the host's.
It goes to stdout and to `target/bench/`, and the native session records it
under `evidence/m3-relay-unikernel/`. No number passes or fails anything; a
case that errors does. CI does not run it, and aarch64 is not measured: the
other forms do not run beside it on the Mac.
