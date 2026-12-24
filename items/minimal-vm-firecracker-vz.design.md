# minimal-vm-firecracker-vz: design

Refs: specs = buildwarden-specs@3dedbea, relay = buildwarden-relay@2303fb9 (each
`origin/program/componentization`, minimal-vm-vz merged), and the relay's branch
`feat/relay-vm-restart-without-power-off` at caf5ed9 (PR 23); firecracker v1.17.0's release
and CHANGELOG.md; the launcher of
`evidence/minimal-vm-firecracker-vz/m3-unikernel-firecracker-vz.design.md` ("the old design").

## Decisions

1. **The brief's approach.** A launcher `firecracker` in the conformance harness and a relay
   target for it. Of the old design's launcher, these carry over: the pinned firecracker,
   its taps and its token file (decisions 4 to 6). Nothing of Hermit does.
2. **firecracker boots the image's `vmlinuz` as it is**, with no unpacked copy (Jeff, q1):
   v1.17.0 boots a `bzImage` on x86_64 (its CHANGELOG, #6037), and Alpine's `vmlinuz-virt`
   is one, with the 64-bit entry. So this item changes nothing of the image, its manifest or
   CI's artifact. Why: one kernel file, the one qemu boots; shown on the Linux tester
   (firecracker 1.18.0, to the claim port in 3.2 s).
3. **The image's kernel and initramfs are relay-minimal-vm's, unchanged, and so is the init**
   but for relay-vm-restart-without-power-off (decision 9).
   Alpine's linux-virt has virtio over MMIO built in, with its command-line devices
   (`CONFIG_VIRTIO_MMIO=y`, `CONFIG_VIRTIO_MMIO_CMDLINE_DEVICES=y`), and the 8250 console;
   `virtio_net` and `virtio_rng`, which `appliance/modules` loads, are transport-neutral. The
   init's `eth0` is the build link by the NICs' order, which is firecracker's
   `network-interfaces` order. Why: the image is the common one (brief, use case 2).
4. **The firecracker binary is pinned**: release v1.17.0, the oldest the firecracker driver
   takes (its preflight's `minVersion`), by URL and sha256 in the relay's `pins.toml`. A run
   does not depend on what the machine has. Why: the old design's.
5. **firecracker's NICs are taps, so its relay is on an `ip` link alone.** firecracker opens a
   tap by name and takes no descriptor, so it cannot be given a frame socket. The harness
   makes each tap of the instance persistent and lets it go before it starts firecracker,
   which cannot open one that is still held. Why: the old design's, shown there on
   v1.17.0.
6. **The claim token is in firecracker's configuration file, which only its owner reads**,
   not on its command line, and the file goes with the instance. Why: firecracker takes the
   kernel command line from that file; the old design's.
7. **The VM is the qemu launcher's**: one CPU, the target's memory, the entropy device, the
   two NICs with the harness's fixed MAC addresses, the build link's first, and nothing
   else: no drive, no VM socket, no MMDS, no balloon. firecracker's API is off.
8. **KVM, and no emulation in its place.** A host whose `/dev/kvm` does not open is refused
   before anything is made.
9. **A guest that resets ends firecracker**, as `-no-reboot` ends qemu: the target's command
   line has `reboot=k`, and firecracker exits on the keyboard controller's reset. So a relay
   that exits, or a boot that stops, ends the instance and the harness says so, not a
   timeout. It rests on relay-vm-restart-without-power-off, whose init resets where the
   kernel has no power-off, as under firecracker; with the init of 2303fb9 the VM halts and
   stays up. That fix merges before this item's relay PR and before its linux-kvm round.
10. **firecracker writes its own log to standard error** (`--log-path /dev/stderr --level
    Warning`): by default it writes to standard output, among the guest's console bytes,
    where it could break the line that `ready` waits for. Why: the old design's.
11. **The launcher is the VM launchers' shared code (`conformance/launch/vm.go`, on the
    trunk since minimal-vm-vz) with a program of its own.** What firecracker needs that qemu
    and vz do not (the configuration file, the taps by name rather than inherited
    descriptors) is the launcher's; start, ready, log and stop are shared, not copied.
12. **`conformance run -smoke` on x86_64 runs the smoke set on firecracker too**, by its
    rule as it stands: the images of the host's architecture on their kernel link. It then
    needs `/dev/kvm` and the fetched firecracker; CI's x86_64 runner has both.

## How it works

**Merge order**: relay-vm-restart-without-power-off (relay PR 23) first; then
buildwarden-specs, then buildwarden-relay, whose pins move to the harness's next development
tags in its last commit, as in minimal-vm-vz.

### The launcher (buildwarden-specs, `conformance/`)

No `v1.md` changes.

```
on a target with launcher "firecracker":
  refuse a host other than linux on amd64, and one whose /dev/kvm does not open
  make the guest's links in the sandbox as the qemu launcher does, but with each tap
    persistent and closed; they go with the relay's network namespace
  write the configuration file, mode 0600, in a directory of the instance's:
    boot-source: the kernel, the initrd and the command line (the target's append,
      expanded); machine-config: 1 vCPU and the memory; network-interfaces: the two taps
      by name with sandbox.GuestMACs, the build link's first; entropy: {}; drives: []
  start, in the relay's namespace, standard input /dev/null:
    <binary> --no-api --config-file <file> --log-path /dev/stderr --level Warning
  the console is its standard output, its own log its standard error; both are in the
    instance's log
  ready: a console line matches firecracker.ready, then the claim endpoint accepts
  stop: SIGTERM, then SIGKILL after StopGrace; then the links and the file go
  the VM resets (decision 9): firecracker exits, and the instance's log says the VM exited
```

### The image and the tools (buildwarden-relay)

- **The image**: unchanged. The target boots `target/appliance/x86_64/vmlinuz` and
  `initramfs`, the files qemu boots (decision 2).
- `cargo xtask conformance build`, on Linux on x86_64 where a target of the host uses the
  launcher `firecracker`, fetches the pinned archive into `target/conformance/cache`,
  checks its sha256 before it opens it, as `appliance build` does its downloads, and writes
  its one program, `release-v1.17.0-x86_64/firecracker-v1.17.0-x86_64`, to
  `target/conformance/bin/firecracker`. On Linux on aarch64 it fetches nothing and says so.
- `conformance run` takes a firecracker target's image as it does a qemu target's: an
  appliance target, run only when named or by `-smoke`, refused when its files are not
  built or are of another architecture.
- `check-pins` holds `[firecracker]`'s form (below).

## What a user sees

- **Target files** (specs): `launcher = "firecracker"`, for `role = "relay"`, with the table
  `[firecracker]`, every key required, no default:

  | Key | Value |
  |---|---|
  | `binary` | the firecracker program, resolved as `qemu.binary` is |
  | `kernel` | the kernel, booted directly: a `bzImage` or an ELF, as firecracker takes |
  | `initrd` | the initramfs |
  | `memory_mib` | the guest's memory in MiB, above 0 |
  | `append` | the kernel command line, with `[qemu]`'s placeholders; firecracker adds words of its own |
  | `ready` | as `qemu.ready` |

  A firecracker relay declares what a qemu relay does: `build_link`, `pre_claim_address =
  false`, `no_resolver_config = true`, and `token_required` with `{token}`. New refusals,
  worded as the vz relay's:

  ```
  <file>: a firecracker relay's os is ["linux"] alone, the one system firecracker runs on, and this target's is <os>
  <file>: a firecracker relay's relay.link is "ip", firecracker opening its NICs as taps by name, and this relay's is <link>
  <file>: the firecracker launcher runs on linux on amd64 only, and this host is <os> on <arch>
  <file>: the firecracker launcher needs /dev/kvm: <why it does not open>
  ```

  The errors for a missing key, for the declarations and for running without root are
  `[qemu]`'s, with `firecracker`.
- **`conformance/targets/relay-appliance-x86_64-firecracker.toml`** (relay): `os =
  ["linux"]`, `binary = "../../target/conformance/bin/firecracker"`, `kernel =
  "../../target/appliance/x86_64/vmlinuz"`,
  `initrd = "../../target/appliance/x86_64/initramfs"`, `memory_mib = 512`, `ready` and
  `[relay]` as `relay-appliance-x86_64.toml`'s, and

  ```
  append = "console=ttyS0 reboot=k quiet panic=-1 warden.net=static warden.nat_ip={upstream_addr} warden.nat_prefix={upstream_prefix} warden.nat_gw={upstream_gw} warden.claim_token={token}"
  ```

  Run by `cargo xtask conformance run -target relay-appliance-x86_64-firecracker`, as root,
  and by `-smoke` on x86_64.
- **`pins.toml`**: a table `[firecracker]`, before the `[appliance]` tables, which stay the
  file's last:

  ```
  [firecracker]
  version = "1.17.0"
  x86_64 = { url = "https://github.com/firecracker-microvm/firecracker/releases/download/v1.17.0/firecracker-v1.17.0-x86_64.tgz", sha256 = "06094a1108ae9e82aa4c23a775aa92758f53f1175d422270d9d6162cb9ade558" }
  ```

  `check-pins` refuses another key, a version that is not `X.Y.Z`, a URL that is not the
  version's, and a sha256 that is not 64 lowercase hex digits, each by name.
- **`cargo xtask conformance build`** on Linux on x86_64 also prints `conformance: built
  target/conformance/bin/firecracker (firecracker v1.17.0)`, and needs the network the first
  time. A wrong sha256 is refused in the appliance's words: `<url> has sha256 <got>, and
  pins.toml names <want>: it was removed; the pin or the download is wrong`. On Linux on
  aarch64: `conformance: firecracker is pinned for x86_64 alone, so none is fetched`.
- **`cargo xtask conformance run -smoke`** on x86_64 needs `/dev/kvm` from now on: without it
  the firecracker target fails with the launcher's refusal above.
- **The appliance's console under firecracker**: `ttyS0`, on firecracker's standard output,
  with the lines `docs/running.md` gives. The image, its manifest and CI's artifact do not
  change.
- No exit code changes.
- **Docs in the same change**: the harness's changelog, README and package comments; the
  relay's `conformance/README.md`, `conformance/targets/README.md`, `CONTRIBUTING.md`
  (firecracker fetched by `conformance build`; `-smoke` needs KVM), `docs/running.md` ("The
  appliance": firecracker boots it too).

## Defaults and fallbacks

- No key of `[firecracker]` has a default, and there is no fallback from the pinned binary to
  one on `PATH`, nor from KVM to emulation.
- firecracker's own defaults, relied on: no CPU template, its default seccomp filter, no
  jailer, and the words it adds to the kernel command line (its MMIO devices and `pci=off`).
- The entropy device is always given (FORM-33).

## Security

- **No boundary of the relay or the image changes**: the image is relay-minimal-vm's, its
  files booted as they are.
- **The build link** is the qemu `ip` target's: the same bridge and namespace, and the image's
  firewall on the guest.
- **The token** is in firecracker's configuration file, mode 0600, removed with the instance:
  in neither the process list, the console nor the log.
- **firecracker** runs as root in the harness's sandbox, without its jailer, as qemu does
  there. It is contributor tooling, pinned by hash and checked before it is opened; nothing
  ships it.

## Tests

- **Unit** (specs, on every system): the `[firecracker]` table read and each refusal; the
  configuration file's content, its mode, and no token among firecracker's arguments; a
  stand-in program that starts, that exits before `ready`, and that ignores SIGTERM; the
  qemu and vz launchers' tests, unchanged.
- **Unit** (relay, xtask): the `[firecracker]` pin's form and each refusal; an archive with
  another sha256 refused and removed; a firecracker target is found, runs when named or by
  `-smoke`, and is refused when its image is not built or not the host's architecture.
- **CI**: the `images` job's smoke set, on its x86_64 runner with KVM, boots firecracker too;
  `qualification.yml` runs every suite on `relay-appliance-x86_64-firecracker` beside
  `relay-appliance-x86_64`.
- **linux-kvm**, as root but for the builds:
  1. `appliance build` and `conformance build`, at a relay head with
     relay-vm-restart-without-power-off; `target/conformance/bin/firecracker --version` says
     v1.17.0, and the target's `kernel` is the manifest's `vmlinuz`, by its sha256;
  2. every suite on `relay-appliance-x86_64-firecracker`: 0 failed;
  3. the start line's build link is the first of `sandbox.GuestMACs`, so `eth0` is the build
     link;
  4. a target whose command line has `warden.net=bogus`: the boot stops, firecracker exits
     within 10 s, and the harness says the VM exited, not that it timed out;
  5. a run's console, log and process list searched for the token: nothing; and no
     configuration file, tap or firecracker process left after the run;
  6. the smoke set on `relay-appliance-x86_64`, since the launchers share their code.

  The evidence gives the image's manifest sha256 and firecracker's version.
