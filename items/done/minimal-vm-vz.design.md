# minimal-vm-vz: design

Refs: specs = buildwarden-specs@7a2ad21, relay = buildwarden-relay@b7975e6 (each
`origin/program/componentization`), spike = `spike/vzlinux/` at relay 1c229bf.

## Decisions

1. **The brief's approach.** A vz launcher in the conformance harness and a relay target for
   it, starting from the spike's Swift runner, with the build link as a socket pair.
   **For the suites the upstream interface is a socket pair too; VZ's NAT has one check of its
   own** (Jeff, q1). Why: the suites need servers on ports 53, 80 and 443 of made-up public
   addresses, which the harness gives over a socket with no root and nothing changed on the
   Mac. Behind the NAT they would be the Mac's own.
2. **The files are CI's arm64 artifact, as they are**: `vmlinuz`, `initramfs` and
   `manifest.json` of the run at the head that is tested, held to the manifest before a boot.
   Nothing is added for vz: `console=hvc0` works on the kernel's built-in `virtio_console`,
   and the spike's ARP announcement and its boot key stay out. The init does not change
   either: its DHCP client gets a lease from VZ's NAT as it is. Why: the image is the common
   one, and the Mac probe booted it with both kinds of upstream interface.
3. **The runner is a program of its own that the harness starts**, as it starts qemu: one
   process for each VM, the build link's socket an inherited descriptor, the console on
   standard output. The harness stays plain Go, with no cgo. Why: only the process that
   makes the VM needs the virtualization entitlement, and the qemu launcher's start, ready,
   log and stop then serve both.
4. **The runner's source is in the harness's module**, `conformance/vzrun/`, with its
   entitlements file. Why: its command line is a private matter between it and the launcher,
   so both must be of one commit. The spike's build VM, tap, host relay and socket-buffer
   choice do not come along.
5. **The relay's `cargo xtask conformance build` compiles and signs it** on a Mac, from the
   source in the harness module that the pins resolve to, never from a copy. The signature is
   ad hoc, with `com.apple.security.virtualization` and nothing else: no certificate, no
   sudo.
6. **The VM is what the qemu launcher's is**: one CPU, the target's memory, an entropy
   device, two virtio NICs with the harness's fixed MAC addresses, the build link's first. No
   disk, no shared directory, no VM socket.
7. **A vz target is on a `frames` link with `kernel_interface = true`, on `darwin` alone.**
   GUEST-4 to GUEST-7 are then not applicable, as for the same image under qemu on the Mac.
8. **The NAT's check is `cargo xtask appliance check-vz`** (relay), beside `appliance check`,
   which proves the same under qemu. It boots the image with `warden.net=dhcp` on VZ's NAT and
   connects to the claim port from its own process, over the Mac's network, as the vz driver
   will. It has no harness target. Why: it needs no upstream servers, so no suite, and
   `appliance check` already has the manifest check, the console and the request it uses.
9. **A refusal that looks like macOS's Local Network privacy says so.** When the VM has its
   lease and the last connection error is `no route to host`, the check fails and names that
   permission as the likely cause and what to do. It never skips or passes. Why: that is what
   a launchd agent gets on this Mac today, and the bare error points at the VM.
10. **The macos-vz round is an attended session's** (`/native attended macbook`), as every
   round of the relay's on this Mac has been. This item widens no permission of the scheduled
   runs. Why: they allow neither `cargo` nor `gh`, so they cannot run any of these cases,
   whatever the network permission.
11. **No loop profile changes.** A full run on this Mac takes about two minutes under qemu, so
   a list of paths that spare it saves nothing worth a rule.

## How it works

```
conformance build (relay, on a Mac, where a target of the host uses launcher "vz"):
    dir = the harness module's directory, by `go list -m` in a pin module
    swiftc dir/vzrun/main.swift -> target/conformance/bin/vzrun
    codesign it ad hoc with dir/vzrun/vzrun.entitlements

each start (harness):
    make the VM's links, as the qemu launcher does
    start the runner with the kernel, initramfs, command line, memory and NICs
    wait for a console line that matches `ready`, then for the claim endpoint
check-vz (relay, on a Mac):
    hold the image to its manifest, as `appliance check` does
    start the runner: the build link's NIC on a socket nobody reads, the upstream NIC on
        VZ's NAT, warden.net=dhcp
    read the address from the console's line `init: nat-if=eth1 <address> (dhcp)`
    connect to <address>:8301, again until it answers or 40 s have passed; send GET /;
        any HTTP status line passes
    stop the runner, whatever happened
stop:
    SIGTERM; the runner ends its VM and exits; killed after StopGrace
the VM stops by itself, or VZ refuses it:
    the runner says which on standard error and exits; the instance's log has it
```

**Merge order**: buildwarden-specs, then buildwarden-relay. The harness's change goes under
its unreleased v0.3.0, and until Jeff makes the next development tags the relay pins the
merged commit through `INTERIM`. The relay's last commit moves the pins to the tags.

## What a user sees

- **Target files** (specs, `conformance/`): `launcher = "vz"` with the table `[vz]`, every key
  required: `runner`, `kernel`, `initrd`, `memory_mib`, `append`, `ready`, each as `[qemu]`'s
  key of the same meaning. `runner` is the program, as `binary` is; `append` takes `[qemu]`'s
  placeholders. Refused: an `os` other than `["darwin"]`; a link other than `frames`; no
  `kernel_interface = true`; and what a qemu target is refused for (`build_link`,
  `pre_claim_address`, `no_resolver_config`, `token_required`).
- **`conformance/targets/relay-appliance-aarch64-vz.toml`** (relay), run by `conformance run
  -target relay-appliance-aarch64-vz`, only when named, as every image's target is. Its
  `[relay]` table and `ready` are `relay-appliance-aarch64-frames`'s, `runner` is
  `../../target/conformance/bin/vzrun`, `memory_mib` 512, and `append` that target's with
  `console=hvc0`: the upstream address is static, as the harness gives it.
- **`cargo xtask appliance check-vz`**, on a Mac, unprivileged. It exits 0 after
  ```
  appliance check-vz: ok: the files are the ones manifest.json describes; its sha256 is <sum>
  appliance check-vz: ok: a DHCP lease from VZ's NAT: <address>
  appliance check-vz: ok: `<status line>` on the claim port, <address>:8301
  ```
  (the status line of an unclaimed relay is `HTTP/1.1 404 Not Found`) and 1 otherwise, as every xtask command does, with one of:
  - `appliance check-vz boots the appliance under Apple's Virtualization framework: run it on
    a Mac with Apple silicon`;
  - `target/conformance/bin/vzrun is not built: run cargo xtask conformance build first`;
  - `the VM has the lease <address>, and this program cannot reach it: no route to host. The
    likely cause is macOS's Local Network privacy. Allow the program that started this check
    in System Settings > Privacy & Security > Local Network, or run it from Terminal, which
    macOS exempts`, then the console;
  - any other failure (no lease, another connection error, no HTTP answer, a VM that
    stopped): what was awaited, the last error, and the console.
- **`cargo xtask conformance build` on a Mac** needs `swiftc` and `codesign`. Without them it
  stops: `conformance: swiftc is not here: run xcode-select --install`.
- No exit code changes.
- **Docs in the same change**: the harness's changelog, README and package comments; the
  relay's `conformance/README.md`, `conformance/targets/README.md`, `CONTRIBUTING.md` (with
  `check-vz` and the permission it needs), xtask's usage text,
  `docs/running.md` (the appliance boots on vz, its console `hvc0`).

## Defaults and fallbacks

None: every key of `[vz]` is required, and a runner that is missing or not signed is an
error. `check-vz` has no option, and nothing it cannot reach is skipped.

## Security

No boundary of the relay or the image changes. The runner is a test program that no release
carries. Its entitlement lets it make VMs; it gives them no disk, directory or VM socket. The
suites open nothing on the Mac's network: both NICs are sockets to the harness. `check-vz` puts
one VM on VZ's shared NAT network for well under a minute. The Mac and other VMs on that network
can reach its claim port and, by the image's firewall, nothing else of it. The relay there is
never claimed and holds no secret, its token being the check's fixed word. No firewall rule,
root step or stored permission is added to the Mac.

## Tests

- **Unit** (specs, on every system): the `[vz]` table read and each refusal; the runner's
  command line; a stand-in runner that starts, that exits before `ready`, and that ignores
  SIGTERM; and the qemu launcher's tests, unchanged.
- **Unit** (relay, xtask): a vz target's image is found, runs only when named, and is refused
  when it is not built or the host is not its own; `check-vz`'s runner arguments, its refusals,
  the address read from the console, and that `no route to host` alone gives the permission's
  message.
- No CI job runs on a Mac, so the runner is compiled and run on macos-vz alone.
- **macos-vz**, unprivileged: the artifact `appliance-aarch64` of CI's run at the head;
  `conformance build`; `appliance check`; `appliance check-vz`; `conformance run -target
  relay-appliance-aarch64-vz`: five suites, 0 failed, GUEST-4 to GUEST-7 not applicable. Then
  `-target relay-appliance-aarch64-frames` the same, since the launchers share their code. The
  evidence gives the run, the manifest's sha256 and how the session was started.
- **How that round is run**: attended (decision 10); Jeff need not be at the machine. The Mac
  probe's NAT case connected from such a session, so there any failure of `check-vz` is a
  fail. A scheduled session cannot run the round: it gives the step back and says it needs an
  attended one.
