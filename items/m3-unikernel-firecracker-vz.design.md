# M3 part 2: the unikernel on firecracker and vz: design

**Not complete: the firecracker half waits on q1.** What is below holds
whatever q1's answer is; "Firecracker" gives only facts, and decides nothing.

## Decisions

1. **New launchers in the conformance harness** (buildwarden-specs) for
   firecracker and vz, a relay target for each, and m3-relay-unikernel's
   throughput workload run on both. firecracker's virtio over MMIO, which the
   spike did not exercise, is proved first. vz gets a small launcher that
   starts from the spike's `vzrun`. (The brief.)
2. **The vz image is the aarch64 image with a second loader.** The unikernel
   itself, `relay`, is one file for qemu and vz. The carried loader already has
   the `aarch64-vz` target; Virtualization.framework (VZ) takes it as a flat
   arm64 Linux Image, not as an ELF. No fork commit is needed for vz.
3. **The aarch64 kernel gains Hermit's `virtio-console` feature.** VZ has no
   UART, so its console is a virtio one. Where there is no such device, as in
   the qemu target, the console stays the PL011.
4. **`vzrun` is one Swift program in the harness's module, run as a child
   process**, as qemu is. The harness stays Go without cgo, and only this
   program needs the virtualization entitlement. It is built on the Mac from
   the pinned harness and signed ad hoc there. It is not the vz driver's
   code, on which the harness must not depend.
5. **Both NICs of a vz guest are frame sockets**, one end of a datagram socket
   pair each, on the attachment the qemu launcher has on darwin: the build
   link's other end is the build environment's, the upstream's is the harness's
   own stack. No root, no NAT, no Local Network permission. The claim is TCP.
6. **The Mac's numbers are read against rows taken on the same Mac.** An
   absolute number does not compare across the two machines. The Mac's table
   has the unikernel on vz, the unikernel on qemu (HVF) and the Rust relay in
   host mode. qemu against vz is the hypervisor alone; the ratio of the
   unikernel to host mode is what compares with the Linux table's frames group.
7. **Nothing is released**, as in m3-relay-unikernel (FORM-15).

## How it works

buildwarden-specs merges first, with a merge commit, and buildwarden-relay
second, with its pins at that change.

### vz in the harness (buildwarden-specs, `conformance/`)

No `v1.md` changes.

```
on a target with launcher "vz":
  refuse a host other than darwin on arm64, and a link other than frames
  make the guest's links as the qemu launcher does on darwin
  start vzrun with the loader, the relay, the memory, the command line,
    and each NIC's descriptor with its MAC address (the build link's first)
  read the guest's console on vzrun's standard output, its own errors on
    standard error; both are in the instance's log
  ready: a console line matches vz.ready, then the claim endpoint accepts
  stop: SIGTERM, then SIGKILL after StopGrace; then the links are closed
```

vzrun gives the guest one CPU, a virtio console with no input, a virtio entropy
device and the two NICs, and nothing else: no NAT, socket, disk or shared
directory. It ends when the guest stops.

What the qemu and vz launchers share (the console, readiness, the instance's
life) is shared code, not a copy.

### The image and the tools (buildwarden-relay)

- `unikernel build` for aarch64 also builds the loader's `aarch64-vz` target,
  at `LOADER_LOG=warn` as the other, turns it into a flat binary with the
  `llvm-objcopy` of the toolchain component it already requires, and writes
  `loader-vz` beside `loader` and `relay`.
- `conformance build` on darwin on arm64 finds the harness's module at its pin,
  compiles its `vzrun` with `swiftc` and signs it with `codesign --sign -` and
  the entitlements file beside its source. A missing tool is an error.
- `conformance run` takes a vz target's image as it does a qemu target's: it
  runs only when named, and is refused when it is not built.

## Firecracker

What was found, at Firecracker v1.17.0 and v1.19.0 and the pinned forks:

- By default Firecracker's virtio is MMIO, and it names each device on the
  kernel command line. With `--enable-pci` it is PCI with MSI-X interrupts
  alone. The pinned Hermit kernel takes only PCI's legacy interrupts, so
  today's image cannot run on either.
- The pinned kernel with its MMIO drivers has no packet socket and no entropy
  device (both require its `pci` feature), keeps one NIC, and maps every device
  at one address. PCI or MMIO is chosen when the kernel is built.
- Firecracker has no real-time clock on x86_64. The kernel would read zeros
  and start in 1999: certificates and ledger times would be wrong (FORM-34).
- The loader's `x86_64-linux` target boots under Firecracker's protocol, but
  the pinned one gives the kernel Firecracker's reserved ranges as memory.
- Firecracker opens a NIC's tap by name and takes no descriptor, so its build
  link can be a tap only (`link = "ip"`), one the sandbox has let go of.

## What a user sees

**Target format** (buildwarden-specs): `launcher` may be `"vz"`, for
`role = "relay"`, with this table, every key required:

| Key | Value |
|---|---|
| `vz.binary` | the `vzrun` program, resolved as `qemu.binary` is |
| `vz.kernel` | the loader, a flat arm64 Image |
| `vz.initrd` | the relay's image |
| `vz.memory_mib` | the guest's memory in MiB, above 0 |
| `vz.append` | the kernel command line, with `qemu.append`'s placeholders |
| `vz.ready` | as `qemu.ready` |

A vz relay declares what a qemu relay does: `build_link`,
`pre_claim_address = false`, `no_resolver_config = true`, and
`token_required` with `{token}`. Its `relay.link` is `frames`. New errors:

```
<file>: the vz launcher runs on darwin on arm64 only, and this host is <os> on <arch>
<file>: the vz launcher starts a relay on a frames link only
```

The errors for a missing key and for the declarations are `qemu`'s, with `vz`.

**vzrun**: `vzrun -kernel F -initrd F -memory-mib N -append S -nic <fd>,<mac>
-nic <fd>,<mac>`. Exit 0 when the guest stopped, 1 when VZ refused the
configuration or the guest ended in an error, 2 for wrong usage. Its own lines
are `vzrun: <what>` on standard error.

**Target file**: `conformance/targets/relay-unikernel-aarch64-vz.toml`, os
`darwin`, mode `vm`, `frames`, 512 MiB, the command line of
`relay-unikernel-aarch64.toml`.

**Commands** (buildwarden-relay):

- `cargo xtask unikernel build -arch aarch64` also writes `loader-vz`.
- `cargo xtask conformance build` on an Apple silicon Mac also builds
  `target/conformance/vzrun`. Without the tools it fails with
  `vzrun needs swiftc and codesign: run xcode-select --install`.
- `cargo xtask conformance run -target relay-unikernel-aarch64-vz`.
- `cargo xtask bench build` and `bench run` also run on darwin on arm64, `run`
  unprivileged there. The table's header names the machine, the CPU, the macOS
  version and qemu's. Another host is refused: `bench runs on Linux on x86_64
  and on macOS on arm64, and this host is <os> on <arch>`.

**Console on vz**: the virtio console, with the lines docs/running.md gives for
the serial port. What fails before the kernel has found the console, the loader
included, prints nothing.

**Documents**: docs/running.md "The unikernel", CONTRIBUTING.md, bench/README.md,
the targets' README, and the harness's README, changelog and package comments.

## Defaults and fallbacks

- No key of `[vz]` has a default.
- The entropy device is always given. VZ's processor has no random
  instruction, so without the device the relay does not start.
- VZ is the only accelerator; there is no emulation in its place.
- The clock is the RTC in VZ's device tree.

## Security

- **The build link** keeps m3-relay-unikernel's posture: the kernel gives that
  NIC to the packet socket alone, and `vzrun` gives the guest no other path
  than its two sockets.
- **vzrun** holds the virtualization entitlement and no other, and is contributor
  tooling: nothing ships it.
- **The token** is on `vzrun`'s command line, in the host's process list, as
  qemu's is. It is not on the console.
- **The kernel** gains the virtio console driver, whose peer is the hypervisor.
- Firecracker's part waits on q1.

## Tests

- **buildwarden-specs**, `go test`: the `[vz]` table and each error; vzrun's
  command line; an instance started, ready, stopped and failed on a stand-in
  program.
- **buildwarden-relay**, xtask: the aarch64 image has three files; a vz target
  is selected by name alone; the hosts bench takes.
- **CI**: both loaders are built. GitHub's Macs run no nested VM, so no VZ guest
  boots there; the macOS job compiles and signs `vzrun`.
- **macos-vz**, unprivileged: `unikernel build` and `conformance build`; every
  suite on `relay-unikernel-aarch64-vz`; every suite on
  `relay-unikernel-aarch64`, whose kernel changed; a VM with no entropy device,
  which must not reach the start line; a search of a run's console for the
  token, which must find nothing; then the throughput table.
- **linux-kvm**: waits on q1.

### Throughput

The workload, the runs and the checks are m3-relay-unikernel's (bench/README.md),
unchanged. On the Mac there is one group, "The harness's stack (`frames`)":

| Form | CPUs |
|---|---|
| unikernel, vz | 1 |
| unikernel, qemu | 1 |
| Rust relay, host mode | all of the host's |

The two unikernel rows differ in the hypervisor alone. The host-mode row's
upstream is the Mac's loopback and the VMs' is the harness's own stack, and
bench/README.md says so. Host mode needs the `lo0` addresses the harness's
README gives. The run is made awake (`caffeinate`) and recorded under
`evidence/m3-unikernel-firecracker-vz/`. No number passes or fails anything.
