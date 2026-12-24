# minimal-vm-vz: design

Refs: specs = buildwarden-specs@7a2ad21, relay = buildwarden-relay@b7975e6 (each
`origin/program/componentization`), spike = `spike/vzlinux/` at relay 1c229bf.

**Not finished.** What the relay VM's upstream NIC is attached to while the suites run waits
for q1, and so do the target's boot keys, the check on VZ's NAT and its place in the native
cases. The parts below hold whichever way q1 goes.

## Decisions

1. **The brief's approach.** A vz launcher in the conformance harness and a relay target for
   it, starting from the spike's Swift runner, with the build link as a socket pair. The
   upstream interface: q1.
2. **The files are CI's arm64 artifact, as they are**: `vmlinuz`, `initramfs` and
   `manifest.json` of the run at the head that is tested, held to the manifest before a boot.
   Nothing is added for vz: `console=hvc0` works on the kernel's built-in `virtio_console`,
   and the spike's ARP announcement and its boot key stay out. Why: the image is the
   common one, and the spike booted the appliance before it on the same kernel.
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
8. **No loop profile changes.** A full run on this Mac takes about two minutes under qemu, so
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
stop:
    SIGTERM; the runner ends its VM and exits; killed after StopGrace
the VM stops by itself, or VZ refuses it:
    the runner says which on standard error and exits; the instance's log has it
```

**Merge order**: buildwarden-specs, then buildwarden-relay. The harness's change goes under
its unreleased v0.3.0, and until Jeff makes the next development tags the relay pins the
merged commit through `INTERIM`. The relay's last commit moves the pins to the tags.

## What a user sees

- **Target files** (specs, `conformance/`): `launcher = "vz"` with the table `[vz]`, every
  key required: `runner`, `kernel`, `initrd`, `memory_mib`, `append`, `ready`, each as
  `[qemu]`'s key of the same meaning. `append`'s placeholders: q1. Refused: an `os` other
  than `["darwin"]`; a link other than `frames`; no `kernel_interface = true`; and what a
  qemu target is refused for (`build_link`, `pre_claim_address`, `no_resolver_config`,
  `token_required`).
- **`conformance/targets/relay-appliance-aarch64-vz.toml`** (relay), run by `conformance run
  -target relay-appliance-aarch64-vz`, only when named, as every image's target is.
- **`cargo xtask conformance build` on a Mac** needs `swiftc` and `codesign`. Without them it
  stops: `conformance: swiftc is not here: run xcode-select --install`.
- No exit code changes.
- **Docs in the same change**: the harness's changelog, README and package comments; the
  relay's `conformance/README.md`, `conformance/targets/README.md`, `CONTRIBUTING.md`,
  `docs/running.md` (the appliance boots on vz, its console `hvc0`).

## Defaults and fallbacks

None: every key of `[vz]` is required, and a runner that is missing or not signed is an
error. More may follow from q1.

## Security

No boundary of the relay or the image changes. The runner is a test program that no release
carries. Its entitlement lets it make VMs; it gives them no disk, directory or VM socket.
What q1 opens on the Mac's network is written here with its answer.

## Tests

- **Unit** (specs, on every system): the `[vz]` table read and each refusal; the runner's
  command line; a stand-in runner that starts, that exits before `ready`, and that ignores
  SIGTERM; and the qemu launcher's tests, unchanged.
- **Unit** (relay, xtask): a vz target's image is found, runs only when named, and is refused
  when it is not built or the host is not its own.
- No CI job runs on a Mac, so the runner is compiled and run on macos-vz alone.
- **macos-vz**, unprivileged: the artifact `appliance-aarch64` of CI's run at the head;
  `appliance check`; `conformance build`; `conformance run -target
  relay-appliance-aarch64-vz`: five suites, 0 failed, GUEST-4 to GUEST-7 not applicable. Then
  `-target relay-appliance-aarch64-frames` the same, since the launchers share their code. The
  evidence gives the run and the manifest's sha256. The NAT's case: q1.
