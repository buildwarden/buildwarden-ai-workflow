# M3 part 2: the unikernel on firecracker and vz: design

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
8. **firecracker runs the unikernel on its default devices, virtio over MMIO,
   and Hermit is fixed for them** (Jeff, q1). The forks' commits are under "The
   forks". The harness works around nothing.
9. **firecracker has an image of its own**, `loader-firecracker` and
   `relay-firecracker`: Hermit chooses PCI or MMIO when the kernel is built, and
   firecracker starts a kernel by Linux's boot protocol, not multiboot.
10. **On x86_64 Hermit takes the date from KVM's clock where there is one, then
    from the RTC, and does not start without either.** firecracker has no RTC
    there and answers its ports with zeros, which Hermit read as 1999. FORM-34
    has the clock right when the relay starts, and certificates and the ledger's
    times rest on it, so a wrong date is never used silently.
11. **The firecracker binary is pinned**: release v1.17.0, the oldest our driver
    takes, by URL and sha256 in `pins.toml`. A run does not depend on what the
    machine has.
12. **firecracker's build link is a tap (`link = "ip"`) alone.** firecracker
    opens a tap by name and takes no descriptor, so it cannot be given a frame
    socket. The harness makes both taps persistent and lets them go before it
    starts firecracker, which cannot open one that is still held.
13. **The claim token is in a configuration file that only its owner reads**,
    not on firecracker's command line.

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

What the qemu, vz and firecracker launchers share (the console, readiness, the
instance's life) is shared code, not a copy.

### firecracker in the harness (buildwarden-specs, `conformance/`)

```
on a target with launcher "firecracker":
  refuse a host other than linux on amd64, a link other than ip, and a host
    whose /dev/kvm does not open
  make the guest's links in the sandbox as the qemu launcher does, but with
    each tap persistent and closed; they go with the network namespace
  write the configuration file, mode 0600, in a directory of the instance's:
    the loader, the relay and the command line; no drives (the key is
    required); one CPU and the memory; the two NICs by tap name and MAC
    address, the build link's first; the entropy device
  start, in the relay's namespace: <binary> --no-api --config-file <file>
    --log-path /dev/stderr --level Warning
  read the guest's console on its standard output, and its own log on standard
    error; both are in the instance's log
  ready: a console line matches firecracker.ready, then the claim endpoint accepts
  stop: SIGTERM, then SIGKILL after StopGrace; then the links and the file go
```

By default firecracker writes its log to standard output, among the guest's
bytes, where it could break the line that `ready` waits for. Hence
`--log-path`.

### The image and the tools (buildwarden-relay)

- `unikernel build` for x86_64 also builds the firecracker image:

  ```
  loader-firecracker: the loader fork's x86_64-linux target, LOADER_LOG=warn
  relay-firecracker:  relay-hermit linked with the kernel built with
                      acpi kernel-stack virtio-net net-packet virtio-rng tcp
                      udp fsgsbase: the qemu kernel's features without pci
  ```

  Both kernels come out of one checkout at one path, so each relay is linked
  before the next kernel is built, or the library is copied. The other image
  keeps its features.
- `unikernel build` for aarch64 also builds the loader's `aarch64-vz` target,
  at `LOADER_LOG=warn` as the other, turns it into a flat binary with the
  `llvm-objcopy` of the toolchain component it already requires, and writes
  `loader-vz` beside `loader` and `relay`.
- `conformance build` on darwin on arm64 finds the harness's module at its pin,
  compiles its `vzrun` with `swiftc` and signs it with `codesign --sign -` and
  the entitlements file beside its source. A missing tool is an error.
- `conformance build` on Linux on x86_64 fetches firecracker's release archive,
  checks its sha256 before it opens it, as `appliance build` does its
  downloads, and writes the one program to `target/conformance/firecracker`.
- `conformance run` takes a vz or firecracker target's image as it does a qemu
  target's: it runs only when asked for, and is refused when a file it names is
  not built. `-smoke` on x86_64 runs the smoke set on firecracker too.

### The forks

Each line is a commit of its own on the fork's `bw/` branch, with a line in its
CARRIED.md. Upstream's keep their author and name the commit they come from.
Working patches for all of them are in the project's files,
`patches/unikernel-firecracker/`, whose README says how each was tried.

hermit-kernel, `bw/v0.13.2`, for tag `v0.13.2-bw.4`:

| Commit | From |
|---|---|
| Map virtio-mmio devices in one function | upstream `c87872d26` |
| Give each guessed device its own interrupt | upstream `0d156dec5`; the next commit's code rests on it |
| Map each MMIO device at its own address, not all at one | upstream `4fbf00e41`, adapted |
| Without `pci`: packet sockets, the entropy device, and a role for each NIC as with PCI. Includes the carried `d4c0f8c`, which did not compile without `pci` | ours |
| Take `pci=off`, which firecracker adds, without an error line | ours |
| The date from KVM's clock, else the RTC, else stop (decision 10) | ours; the RTC's time limit is upstream `084bedfb2`'s, which then starts in 1970 |

hermit-loader, `bw/v0.5.7`, for tag `v0.5.7-bw.2`: upstream `ea4490f`, "only
hand free RAM to the kernel". Without it the kernel is given addresses that
firecracker reserves, and does not come up.

KVM's clock is read once, at boot, and turned off; from then on the time is the
processor's counter, as after an RTC. The clock counts only where CPUID names
KVM and offers it.

`pins.toml` names the two commits, and the tags that Jeff makes at them once
linux-kvm has passed (q1). Until then `check-pins --online` fails, and nothing
else does. If linux-kvm finds a fault in a fork, its fix is a commit more and the
pin moves before the tag.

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

`launcher` may also be `"firecracker"`, for `role = "relay"`, every key
required:

| Key | Value |
|---|---|
| `firecracker.binary` | the firecracker program, resolved as `qemu.binary` is |
| `firecracker.kernel` | the loader, an x86_64 ELF of Linux's boot protocol |
| `firecracker.initrd` | the relay's image |
| `firecracker.memory_mib` | as `vz.memory_mib` |
| `firecracker.append` | as `vz.append`; firecracker adds words of its own |
| `firecracker.ready` | as `qemu.ready` |

It declares what a vz relay does, and its `relay.link` is `ip`. New errors:

```
<file>: the firecracker launcher runs on linux on amd64 only, and this host is <os> on <arch>
<file>: the firecracker launcher starts a relay on an ip link only
<file>: the firecracker launcher needs /dev/kvm: <why it does not open>
```

The errors for a missing key and for the declarations are `qemu`'s, with `vz`
or `firecracker`; so is the refusal to run without root, for firecracker.

**vzrun**: `vzrun -kernel F -initrd F -memory-mib N -append S -nic <fd>,<mac>
-nic <fd>,<mac>`. Exit 0 when the guest stopped, 1 when VZ refused the
configuration or the guest ended in an error, 2 for wrong usage. Its own lines
are `vzrun: <what>` on standard error.

**Target file**: `conformance/targets/relay-unikernel-aarch64-vz.toml`, os
`darwin`, mode `vm`, `frames`, 512 MiB, the command line of
`relay-unikernel-aarch64.toml`. And
`conformance/targets/relay-unikernel-x86_64-firecracker.toml`, os `linux`, mode
`vm`, `ip`, 512 MiB, the command line of `relay-unikernel-x86_64.toml`, and
`firecracker.binary = "../../target/conformance/firecracker"`.

**pins.toml**: a table `[firecracker]`, with `version = "1.17.0"` and an
`x86_64` of `url` and `sha256`:
`https://github.com/firecracker-microvm/firecracker/releases/download/v1.17.0/firecracker-v1.17.0-x86_64.tgz`,
`06094a1108ae9e82aa4c23a775aa92758f53f1175d422270d9d6162cb9ade558`. `check-pins`
holds its form, and that the URL is the version's.

**Commands** (buildwarden-relay):

- `cargo xtask unikernel build -arch aarch64` also writes `loader-vz`, and
  `-arch x86_64` `loader-firecracker` and `relay-firecracker`.
- `cargo xtask conformance build` on Linux on x86_64 also writes
  `target/conformance/firecracker`, which needs the network the first time. A
  wrong sha256 is an error, worded as the appliance's.
- `cargo xtask conformance run -target relay-unikernel-x86_64-firecracker`.
- `cargo xtask conformance run -smoke` on x86_64 needs `/dev/kvm` from now on.
- `cargo xtask conformance build` on an Apple silicon Mac also builds
  `target/conformance/vzrun`. Without the tools it fails with
  `vzrun needs swiftc and codesign: run xcode-select --install`.
- `cargo xtask conformance run -target relay-unikernel-aarch64-vz`.
- `cargo xtask bench build` and `bench run` also run on darwin on arm64, `run`
  unprivileged there. The table's header names the machine, the CPU, the macOS
  version and qemu's. Another host is refused: `bench runs on Linux on x86_64
  and on macOS on arm64, and this host is <os> on <arch>`.

**Console on firecracker**: its serial port, `ttyS0`, on firecracker's standard
output, with the lines docs/running.md gives. The kernel ends with `exit status
<n>` and resets the VM, and firecracker's own status is then 1, whatever `<n>`
is: docs/running.md says to read the console's line.

**No clock**, on x86_64 on any hypervisor: the kernel prints `no clock: neither
KVM's clock nor a CMOS RTC gives the date` and ends with exit status 1. There is
no start line. docs/running.md gives it beside the line for no entropy source.

**Console on vz**: the virtio console, with the lines docs/running.md gives for
the serial port. What fails before the kernel has found the console, the loader
included, prints nothing.

**Documents**: docs/running.md "The unikernel", CONTRIBUTING.md, bench/README.md,
the targets' README, and the harness's README, changelog and package comments.

## Defaults and fallbacks

- No key of `[vz]` or `[firecracker]` has a default.
- The entropy device is always given. VZ's processor has no random
  instruction, so without the device the relay does not start.
- VZ is the only accelerator, and KVM firecracker's; there is no emulation in
  their place.
- The clock is the RTC in VZ's device tree. On x86_64 it is KVM's, then the RTC,
  then none, which stops the boot. The qemu target under KVM thus moves to KVM's
  clock too; under emulation it keeps the RTC.
- firecracker always gets the entropy device. The kernel takes `RDSEED` first,
  as on qemu, and with neither the relay does not start (FORM-33).
- firecracker's CPU template is none, its API is off, and its seccomp filter is
  its own default.

## Security

- **The build link** keeps m3-relay-unikernel's posture: the kernel gives that
  NIC to the packet socket alone, and `vzrun` gives the guest no other path
  than its two sockets.
- **vzrun** holds the virtualization entitlement and no other, and is contributor
  tooling: nothing ships it.
- **The token** is on `vzrun`'s command line, in the host's process list, as
  qemu's is. It is not on the console. firecracker's is in its configuration file, mode 0600, removed with the
  instance; it is in neither the process list, the console nor the log.
- **The kernel** gains the virtio console driver, whose peer is the hypervisor.
- **The clock's trust does not change**: the RTC and KVM's clock are both the
  host's word, and the host runs the VM. The host writes KVM's to two structures
  the kernel names, and the clock is turned off before anything else runs.
- **The build link on firecracker** is the qemu `ip` target's: the same bridge
  and namespace, and the kernel gives that NIC to the packet socket alone.
- **firecracker** runs as root in the harness's sandbox, without its jailer, as
  qemu does. It is contributor tooling, pinned by hash; nothing ships it.
- **`unsafe`**: relay-hermit gains none. Of our kernel commits only the clock's
  has any, for the MSRs and what the host writes.

## Tests

- **buildwarden-specs**, `go test`: the `[vz]` and `[firecracker]` tables and
  each error; vzrun's command line; firecracker's configuration, its file's mode,
  and no token among its arguments; an instance started, ready, stopped and
  failed on a stand-in program.
- **buildwarden-relay**, xtask: the files of each architecture's image; a vz
  target is selected by name alone, a firecracker one by name or `-smoke`; the
  `[firecracker]` pin's form, and an archive with another hash refused; the
  hosts bench takes.
- **CI**: every loader and kernel is built, and the `images` job's smoke set, on
  its x86_64 runner with KVM, boots firecracker; `qualification.yml` runs every
  suite on it. GitHub's Macs run no nested VM, so no VZ guest boots there; the
  macOS job compiles and signs `vzrun`.
- **macos-vz**, unprivileged: `unikernel build` and `conformance build`; every
  suite on `relay-unikernel-aarch64-vz`; every suite on
  `relay-unikernel-aarch64`, whose kernel changed; a VM with no entropy device,
  which must not reach the start line; a search of a run's console for the
  token, which must find nothing; then the throughput table.
- **linux-kvm**, as root but for the builds:
  1. `unikernel build` and `conformance build`; firecracker says v1.17.0;
  2. every suite on `relay-unikernel-x86_64-firecracker`;
  3. every suite on `relay-unikernel-x86_64` and `-frames`, whose kernel and
     loader changed;
  4. on firecracker, the start line's time is within 2 s of the host's;
  5. firecracker with no entropy device and a CPU template that masks `RDSEED`
     and `RDRAND`: the no-entropy line, and no start line in 30 s;
  6. firecracker with a CPU template that clears KVM's clock (CPUID
     `0x40000001`, `eax` bit 3): the no-clock line, and firecracker ends;
  7. a run's console, log and process list searched for the token: nothing;
  8. the throughput table.

  The templates for 5 and 6, and a configuration to start from, are in
  `evidence/m3-unikernel-firecracker-vz/firecracker/`. Both cases start
  firecracker by hand, with two persistent taps.

Shown while designing, on real firecracker v1.17.0, on KVM inside an emulated
AMD machine, with the forks as above and a script in the launcher's place: a
boot with both NICs, the entropy device and the right date; the two refusals of
cases 5 and 6; no token on the console or in the log; the pinned loader failing
without its commit; and every suite, with 137 cases passed and one failed. That
one is GUEST-38's 256 MiB of output: the machine moved 1 MiB/s, and the data was
still moving at the case's time limit, so linux-kvm is the first to show it. The
qemu image with this kernel boots under emulation, and the aarch64 kernel builds.
Not shown: Intel or bare-metal KVM, any throughput, and all of vz.

### Throughput

The workload, the runs and the checks are m3-relay-unikernel's (bench/README.md),
unchanged. On linux-kvm the whole table is taken again, since the kernel changed,
with a row more in the group "Linux's stack (`ip`)": `unikernel, firecracker`, 1
CPU. The existing row there becomes `unikernel, qemu`; the two differ in the
hypervisor and in MMIO against PCI. The header names firecracker's version too,
and `bench build` fetches the program as `conformance build` does. It is compared
with m3-relay-unikernel's table when it was taken on the same machine. On the
Mac there is one group, "The harness's stack (`frames`)":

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
