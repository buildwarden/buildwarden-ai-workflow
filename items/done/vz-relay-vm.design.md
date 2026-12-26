# vz-relay-vm: design

Refs: driver = buildwarden-driver-vz at `origin/program/componentization` (f7ade69),
kit = buildwarden at `origin/program/componentization` (88824a2, which has
relay-vm-footprint), relay release `v1.0.0-dev.1`, shape `relay-shape-linux-vm/v1.md` in buildwarden-specs.

## Decisions

1. **The brief's approach, unchanged.** This is the driver's M6 adoption, with the image in
   place of the binary. For each build the driver starts the relay VM with one end of the
   socket pair and a NAT interface, waits for its address, and reports the claim endpoint on
   it. The relay VM has the shared default CPUs of relay-vm-footprint and the socket pair
   larger buffers. The host relay process goes, with its signed copy and reap's search by
   process name. The driver's guide restates the build-link guarantee, buildwarden's
   bootstrap mapping follows, and the native build-link validation is run again.
2. **The relay comes from the kit's `relaysource.Get`**, which honours `relay_source`,
   `relay_shapes` and `relay_verify`, with one default source pinned in the driver: the URL
   of release `v1.0.0-dev.1` (q2), the one qemu-relay-vm pins, a constant moved by an ordinary
   change. Why: the image is the one qemu uses (the brief), and the relay a build gets does
   not depend on the day.
3. **One compatible entry, `linux-vm/v1`**, also the default of `relay_shapes`, with `Arch`
   `arm64`. Why: the relay VM runs the Mac's architecture, and a binary entry would need an
   image the driver builds itself.
4. **Nothing of the host relay stays**: no relay in `make build` or `dist/`, no `cmd/relay`
   tool in `go.mod`, no `relaySource`, `copyRelay`, `startHostRelay`, ad hoc `codesign` of a
   copy, `RelayProcess` or `relayName`. `go.mod` moves to a kit commit at or after 88824a2.
   Why: the brief removes the host relay, and the Go relay with it on this driver.
5. **The relay VM is made by the driver's Linux VM constructor**, the one idea
   vz-unused-linux-vm names, which loses its shared directory and its use of the driver's
   standard input and output. Exactly: the entry's kernel and initramfs, unchanged, from
   the build's work directory where `Get` copied them; `VZLinuxBootLoader` with the command
   line `console=hvc0 panic=0 warden.claim_token=<token>` and no other word; the CPUs and
   memory of Decision 14; two virtio NICs, the first on the relay's end of the build's
   socket pair, the second on `VZNATNetworkDeviceAttachment`; a virtio entropy device; a
   virtio console on a pipe the driver reads. No disk, shared directory, socket device,
   balloon, graphics or other device. Why: LINUXVM-7 to LINUXVM-12 and LINUXVM-25. The
   VM gets one boot, so that one token is never claimed twice. Virtualization.framework boots
   a VM that resets again and reports nothing of it (seen on the Mac, f10), so `panic=0`
   keeps a kernel that panicked where it is, and the driver stops the VM when its console
   says that the boot is over: a panic, a restart the kernel announces, or the kernel
   starting its init a second time.
6. **Both ends of the socket pair get `SO_SNDBUF` 256 KiB and `SO_RCVBUF` 1 MiB** before
   Virtualization.framework takes them. Both stay close-on-exec, and both are now the
   driver's alone, given to Virtualization.framework and to no process. Why: the brief's
   larger buffers, the values the spike measured.
7. **The claim endpoint is read from the console**: the relay's start line, which holds
   `mode vm` and `<address>:8301` (LINUXVM-20). The driver reports `<address>:8301`, an IPv4
   address, as the claim endpoint. It waits for the line until the VM stops or the kit's
   `ClaimTimeout` (90 s) passes. Why: the shape guarantees that line, and VZ's NAT tells the
   driver nothing of a lease.
8. **Before it reports the endpoint, the driver connects to it from its own process**, again
   until it accepts or the same bound passes; it sends nothing on the connection and closes
   it. When the VM still runs and the last error is `no route to host`, the build stops with
   the Local Network error ("What a user sees"); another last error stops it with that
   error. Should warden's own claim fail after the driver's connection succeeded, warden's
   error stands. Why: a claim that macOS's Local Network privacy refuses must end in a
   fixable error (Jeff's note), and warden's claim error cannot say why.
9. **The relay VM's console is kept** (LINUXVM-21) as `relay.log` in the build's output
   directory (`Start.DiagnosticsDir`), and echoed to standard error under `-v`, with every
   occurrence of the claim token replaced by `<claim token>`. Why: the kernel prints its
   command line, token included.
10. **A relay VM that stops before its claim ends the build with the console's last lines.**
    Before the endpoint is reported, that is the run's error. From then until the driver
    stops the VM, it sends `exited` with `which: relay` (DRV-48), and warden cancels the
    claim or fails the build (f10): a VM that is gone closes no connection.
    `capabilities.exited` stays false: the build VM is not watched here.
11. **The relay's resolvers drop loopback and link-local servers**: the rule becomes
    `resolvers.Rules(resolvers.Loopback, resolvers.LinkLocal, resolvers.BuildLink(link))`,
    for the Mac's `/etc/resolv.conf` and `[vm] dns` alike. With none left the build is
    refused, with the existing fix that names `[vm] dns`. No resolver stands in. Why: a
    loopback server on the Mac is not reachable from a VM, and the kit's other VM drivers
    already exclude both.
12. **reap kills the run process and removes the work directories, and nothing else**: the
    relay VM lives in the run process's Virtualization.framework session and ends with it.
13. **The build-link check follows the new parts** (`tools/build-link`): build B's relay is
    found from its `relay.log` (the start line), not from `ps`; through relay A, VZ's NAT
    gateway, build B's relay VM's NAT address and its claim port answer the relay's `502`,
    beside the targets of today; and the holders line becomes "each socket pair's two ends
    are held by its own driver and Virtualization.framework's processes for that build, and
    by no other process".
14. **The relay VM's size is the kit's to decide**, from `relay_memory_mb` and `relay_cpus`,
    which the driver lists for `run` and `doctor` (DRV-72). `relaysource.CheckVMSize` is
    called in the probe and `doctor` without a relay, and after `Get` with it, and the VM gets
    exactly what it returns: unset, the release's `memory_mib` (512 in the pinned release) and
    the kit's default CPUs (4, or half the Mac's, rounded up, whichever is lower). The driver
    has no default of its own. It gives the check two limits (DRV-86),
    Virtualization.framework's own: `VZVirtualMachineConfiguration.maximumAllowedCPUCount`
    and `maximumAllowedMemorySize` (in MiB, rounded down), each `Virtualization.framework
    allows on this Mac`. Why: they are what the framework's validation refuses, and nothing
    is cut to fit.

## How it works

buildwarden-driver-vz:

```
probe, doctor:
    as today (platform, image and its stamp, host link, resolvers by Decision 11)
    + the five keys read and checked (the kit's; no download), the size by
      CheckVMSize without a relay (Decision 14)

run:
    checks; state file; work dir; describe the build environment; disk clones
    r := relaysource.Get(source, shapes, Compatible [linux-vm/v1], Arch arm64,
                         check, Dir work dir, CacheDir, Log -> "[warden] ...")
    size := relaysource.CheckVMSize(the two values, VZ's two limits, r)   # before any VM
    the socket pair, both ends with Decision 6's buffers
    the relay VM (Decision 5): console -> relay.log, token redacted (Decision 9)
    wait for the start line -> <address>:8301 (Decision 7); VM stops -> error (Decision 10)
    connect to it from the driver (Decision 8)
    watch := driver.WatchExit(host, ExitedRelay, the relay VM's stop, last console lines)
    host.ClaimRelay(claim tcp <address>:8301, claim_values as today, guest darwin)
    the build VM, as today, on the build's end; Started; Wait
    stop the build VM; watch(); stop the relay VM; close both ends

reap <id>: the run process (as today), then the work directories
```

`docs/how-it-works.md` gets this flow in place of the host relay's. The guide's "Network
Architecture" and "The build link" describe the relay VM; the latter's parts are the socket
pair, the build VM (unchanged), the relay VM of Decision 5 and the clones, and it says what
keeps builds apart on VZ's NAT, which every vz relay VM shares: the build VM has no NAT
device; a relay refuses private addresses (GUEST-46), so no build reaches another's relay VM
or the Mac's NAT gateway through its own; a relay VM's firewall answers nothing on the NAT
but its claim endpoint (LINUXVM-15); and that endpoint takes one claim, with a token that is
on no command line of the Mac and not in `relay.log`. AGENTS.md's native cases follow
(Tests).

buildwarden, docs only: `docs/development/bootstrap.md`'s vz row (the build's own relay VM,
which alone holds the other end), `configuration.md` (the five keys on vz, the "Until a
driver has" paragraph, vz's resolvers), `drivers.md` (the VZ section's "relay as a host
process"), and `output.md` (`relay.log` on vz is the relay VM's console). The frozen copy
and its pages' description of it are unchanged.

**Merge order**: the driver first, then buildwarden. Jeff's two tags are made (q2): the relay
release `v1.0.0-dev.1`, and the kit's `v0.7.0-dev.8`.

## What a user sees

- **`relay_source`, `relay_shapes`, `relay_verify`** under `[driver.vz]` and `[driver]`, for
  `run` and `doctor`, as the driver contract has them. Defaults: the pinned release's URL,
  `["linux-vm/v1"]`, `none`. `describe` lists all three, with each default in its help, and
  `capabilities.relay_shapes: ["linux-vm/v1"]`.
- **`relay_memory_mb`, `relay_cpus`** in the same tables, for `run` and `doctor`, integers,
  with the kit's defaults and floors (Decision 14); `describe` lists both. No flag and no
  variable. A `warden` older than the kit pin refuses the driver for them: the guide names
  the version it needs, and `make build` builds one.
- Lines: `[warden] Downloading relay 1.0.0-dev.1 from <source>` (the kit's, on a download
  only).
- **`relay.log`** in the build's output directory: the relay VM's console, the token
  replaced by `<claim token>`. With `-v` it is also on standard error, as today.
- New errors, through warden's `ERROR:` and `To fix:` lines:
  - `the relay VM stopped before its relay started (<how>): <the console's last lines,
    joined by " / ">; its console is in <output>/relay.log`, where `<how>` is `it powered
    off`, `Virtualization.framework stopped it: <error>`, `its kernel panicked`, `its
    kernel restarted it` or `it was reset and booted again`;
  - after the endpoint is reported, warden's `the relay exited before it was claimed: the
    relay VM stopped (<how>): ...`, the same detail;
  - `the relay VM printed no start line within 90 s; its console is in <output>/relay.log`;
  - `the relay VM has the address <address> on VZ's NAT, and this Mac refuses a connection
    to it: no route to host. The likely cause is macOS's Local Network privacy` / `To fix:
    allow the app that started warden in System Settings > Privacy & Security > Local
    Network, or run warden from Terminal, which macOS exempts`;
  - `cannot connect to the relay VM's claim endpoint <address>:8301: <last error>; its
    console is in <output>/relay.log`;
  - the resolvers' refusal, unchanged in form, now also for a Mac whose only resolvers are
    loopback ones: `... the Mac has only resolvers ... : 127.0.0.1 (loopback)`;
  - the kit's refusals of the five keys, of the size and of the release, unchanged. With
    this driver's limits: `<place>: 64 is more than the 10 CPUs that Virtualization.framework
    allows on this Mac` / `set it to 10 or less`, and the same for memory in MiB.
- **Gone**: `dist/warden-relay-darwin-arm64` and its row in "Building from source", the
  process `warden-relay-<id>`, the errors `starting relay: ...`, and the guide's "the relay
  runs on the Mac, so a loopback resolver is reachable".
- **Requirements**: unchanged (no sudo, no new entitlement); the guide adds that an app
  other than Terminal that starts warden needs Local Network access, and that `--driver vz`
  downloads the relay release on its first build.
- **The relay's limit** in the guide: the relay VM refuses loopback, private, link-local and
  the metadata addresses (GUEST-46), except `[vm] upstream_allow`'s, and has no IPv6; a CGNAT
  or public address of the Mac (a VPN's) is still reached through VZ's NAT and recorded.
- No exit code changes.
- **Docs in the same change**: the guide (Requirements, Building from source, Network
  Architecture, The build link, the relay, its keys and its VM's size, `relay.log`),
  `how-it-works.md`, AGENTS.md; and buildwarden's pages above.

## Defaults and fallbacks

- The default source is the pinned release, the default entry `linux-vm/v1`, the default
  check none. A source that cannot be read is an error: nothing else is tried (the kit),
  and there is no fallback to a host relay.
- The relay VM's memory: the release's figure, which is also the floor; a release that states
  none and no `relay_memory_mb` is refused (the kit).
- The relay VM's CPUs: the kit's default, 4 on a Mac with 7 or more CPUs; floor 1.
- The limits: Virtualization.framework's maximums, with no override. Nothing is raised or
  lowered to fit, a default included.
- The build VM's defaults (4 CPUs, 8192 MiB) are unchanged.
- The socket pair's buffers: 256 KiB and 1 MiB, no override.
- The waits for the start line and for the connection: 90 s each, the kit's `ClaimTimeout`,
  no override.
- The NAT is VZ's shared network as macOS configures it; the driver sets no address on it.
- Resolvers: loopback and link-local servers are left out (Decision 11); none left is
  refused; no public resolver stands in. `[vm] dns` is used alone when set, as today.
- `relay.log` goes to the output directory warden gives; none other.

## Security

- **The build link** keeps its class, by construction: the build VM's only network device
  is its end of the pair, and the relay VM holds the other. The relay VM's NAT device is its
  upstream, and the build VM has none; the constructor's guard against a socket pair beside
  NAT on the macOS VM stays.
- **What a build reaches** does not widen: the relay refuses the Mac's loopback, its LAN,
  VZ's NAT gateway, other relay VMs on the NAT and the metadata addresses, except what
  `[vm] upstream_allow` lists, which warden puts in the claim. It loses the Mac's global IPv6
  addresses, which the host relay reached. A CGNAT or public address of the Mac is reached as
  today, and is the idea relay-reaches-host-public-address's.
- **The shared NAT**: any process on the Mac, and any VM on VZ's NAT, can connect to a relay
  VM's claim port, and nothing else of it. A claim needs the build's token, which is on no
  process's command line (Virtualization.framework takes it in the driver's process) and is
  kept out of `relay.log` and every error.
- **The relay**: no check by default, as the driver contract says; `relay_verify` turns one
  on. `Get` copies the files into the build's directory before it checks them, and the VM
  boots the copies, so what was checked is what runs.
- **The Local Network permission** is macOS's, and the guide names it; the driver asks for
  no other permission or entitlement, and nothing runs as root.
- **Fewer moving parts on the Mac**: no relay binary is copied, signed or run there.

## Tests

- **Unit**: the relay VM's configuration as the constructor receives it (the files, the
  command line's words exactly, the two NICs in order, entropy, console, and no shared
  directory, disk or socket device); both ends' buffer sizes; the request given to `Get`;
  the five keys from each place they can be set, and `describe`; the size the constructor
  receives, unset and set, and what the check is given (both limits; no relay in the probe
  and `doctor`, the relay in `run`), with a refusal before any VM starts; the start line read from
  console chunks, and a console with none; the redaction, across chunks; the connection's
  verdicts, with the Local Network error for `no route to host` alone; the watch: a stop
  before the claim or after it sends one `exited` with the last lines, none for the driver's
  own stop; each way a boot ends (f10); the resolver rule (a loopback-only Mac refused, a
  link-local one dropped);
  reap with no relay search; `tools/build-link`'s new verdicts. The contract's static
  tier covers the keys.
- **CI**: `make lint` for Linux, macOS and Windows, `make test`, `go mod tidy`.
- **`macos-vz`** (an Apple Silicon Mac, no sudo but case 3's). Before the round, Jeff tries
  the Local Network permission at the Mac: `probe.sh agent`, then `rebuild` and `agent` again.
  When macOS lets him give it to the background job and it holds after the rebuild, the round
  is the machine's scheduled one and case 7 must pass; otherwise the round is an attended
  session's, as minimal-vm-vz's, and case 7 accepts either of its outcomes. The trial and its
  outcome are in the round's evidence.
  1. AGENTS.md's cases 1 to 7, with case 4's leftovers being no `warden-driver-vz run` and
     no Virtualization.framework VM process of the build, and case 6's comparison allowing
     the relay's download line, its version in `relay.log` and the loopback resolvers'
     exclusion;
  2. a default build twice: the first downloads the release, the second does not; `warden
     inspect` passes, and `relay.log` has `relay 1.0.0-dev.1 started: mode vm` and no token;
  3. `relay_source` as a local copy of the release with `relay_verify = "manifest"`, then a
     `relay_verify` naming a wrong digest, which fails before any VM boots;
  4. `relay_source` as a release directory whose initramfs is an empty file: the build stops
     within seconds with the console's last lines and the path of `relay.log`, and the
     console shows one boot;
  5. throughput: one script that fetches one fixed payload over 8 HTTPS connections at once,
     run by this driver and by buildwarden's frozen copy at the pin (case 6's), five times
     each; the medians are in the evidence, and the round fails when this driver's is more
     than 1.5 times the frozen copy's;
  6. `[vm] upstream_allow` listing the Mac's LAN address: a listener there is reached and
     recorded; without it, the relay's `502`;
  7. a build started from a launchd agent: it passes where the permission was given; else it
     either passes or ends with the Local Network error. Any other end fails the case;
  8. the relay VM's size, read from `relay.log`'s kernel lines (its memory and the CPUs it
     brought up): with nothing set, 512 MiB and the default CPUs; with `relay_memory_mb =
     1024` and `relay_cpus = 2`, those, and the build passes; `relay_memory_mb = 256` and a
     `relay_cpus` above Virtualization.framework's maximum each refused with no VM started,
     and `relay_cpus = 0` by `doctor`.
