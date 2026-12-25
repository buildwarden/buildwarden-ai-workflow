# relay-shape-linux-vm: design

Refs: relay = buildwarden-relay at `origin/program/componentization` (b7975e6), specs =
buildwarden-specs at `origin/program/componentization` (7a2ad21).

## Decisions

1. **The brief's approach, unchanged.** A document for the shape in buildwarden-specs
   (FORM-15): its files' roles, its boot channel, the relay-claim mode it meets and how it
   meets the environment requirements. buildwarden-relay's release workflow then builds,
   tests and publishes the image's files, and the files it tested are the ones it publishes.
   A hypervisor's format joins the release once its own item has merged. The kernel is GPL,
   so the release says where its source is, in the way the licence asks (Decision 9).
2. **The shape is `linux-vm/v1`**, specified in `relay-shape-linux-vm/v1.md` with the
   requirement prefix `LINUXVM`. FORM-15 sets the directory name, and the shape is named
   after the directory.
3. **One shape for qemu and vz: the files relay-minimal-vm builds, as they are.** Both boot
   them as they are (relay-minimal-vm, minimal-vm-vz). The shape is a Linux direct kernel
   boot: a kernel, an initramfs and a command line, on any hypervisor that gives the
   devices the document lists. Firecracker's unpacked kernel and Hyper-V's UEFI disk are
   not specified here. Each one's item adds its files, as a role of this shape if it boots
   on this boot channel, or as a shape of its own if it does not. The brief's alternative
   leaves that open for Hyper-V's disk, whose item has yet to settle how the launch values
   reach the relay. This leaves Jeff's "a platform's own variant only where the common one
   cannot serve" in force.
4. **Roles**: `kernel` and `initramfs` are required. `contents` (the build's
   `manifest.json`) is optional and never read by a launcher. A mirror copies what the manifest names
   (FORM-1), so every file a release must carry is named in the manifest, and the
   project's release always carries `contents`, which holds Decision 9's offer.
5. **The boot channel is the kernel command line, and its `warden.` words are the
   appliance's, unchanged.** Those words are RELAY-08's pre-claim values and BOOT-06's
   channel: the relay's own address, prefix and gateway (`warden.net=static` and the
   `warden.nat_*` words), or `warden.net=dhcp` to take them from a lease, and the claim
   token. The image fixes the rest of the launch interface: `--mode=vm`,
   `--build-if=eth0`, and `--claim-addr=<upstream address>:8301`. Any word that does not
   start with `warden.` belongs to the kernel and is the launcher's choice (`console=`,
   `panic=`).
6. **Vm mode, with no pre-claim address on the build link** (FORM-32's first case). Every
   claim carries a `build_link`. The relay in the image meets CLAIM-36 to CLAIM-38 and
   CLAIM-41, and refuses a claim without a `build_link` (CLAIM-38).
7. **Each environment requirement is met by the image or required of the launcher**, in
   the document's own numbered requirements:
   - Entropy (FORM-33): the launcher MUST give the VM a virtio entropy device. The image
     loads `virtio_rng`, and the kernel's `getrandom` blocks until it is seeded.
   - Time (FORM-34): the launcher MUST give the VM the host's wall-clock time through a
     clock device the image's kernel reads at boot. The document names those devices for
     each architecture, taken from the pinned kernel's configuration. The image sets no
     time itself.
   - Network (FORM-35, FORM-32): two virtio network devices over PCI, the build link
     first (`eth0`) and the upstream link second (`eth1`). Another transport is listed
     only once a hypervisor's item has shown the image booting on it.
   - Privileges, storage (FORM-36, FORM-37): met by the image. The relay runs as root, and
     there is no disk: the root file system is the initramfs, in memory.
   - Memory (FORM-38): the shape entry's `memory_mib`, required. Its value is 512, the
     memory every relay target boots the image with today. The release's tests boot it
     with that value, so the published number is a tested one.
   - Output (FORM-39): the relay's log goes to the kernel's console, which the launcher
     keeps.
   - Power-off (q2; no requirement of relay-release-forms): the launcher MUST give a machine
     that can power itself off, by ACPI's S5 state on amd64 and by PSCI 0.2 or later on
     arm64. A machine that can only be reset is not the shape's; firecracker's item adds
     its rule. The image's reset on such a machine is the appliance's own.
8. **The relay in the image is the release's binary of its architecture, byte for byte.**
   `release manifest` refuses an image whose `contents` gives `sbin/relay` another
   digest. A driver that fetches the image therefore runs the binary the release
   describes, and that binary was tested in both forms.
9. **The kernel's source: links and a written offer** (Jeff, q1). The release carries no
   source file and its manifest has no `source` role. The release notes and `contents`
   both say that the kernel and its modules are Alpine's `linux-virt`, unchanged, under
   GPLv2; link Alpine's build recipe at the pinned release's tag and each upstream file it
   names, with its sha256; and make GPLv2 section 3(b)'s offer: for three years from the
   release, the complete corresponding source to anyone who asks by an issue in
   buildwarden-relay, at no more than the cost of sending it. `contents` has it too, so
   that a mirror's copy keeps it. The links are derived from the pinned Alpine release,
   and their sha256 are pins beside the netboot tarball's, which `appliance update` moves.
   The offer must hold after a link dies, so CONTRIBUTING's "Releasing" has the releaser
   keep a copy of those files for the three years. Jeff is taking advice on the wording:
   it has one home, a text file in `appliance/`.
10. **Full suites in the release, on the files it publishes.** On each architecture's
    runner the release boots the image built in that job, with that job's binary in it,
    and runs `appliance check` and every pinned suite against it. Then it runs the shape's
    own suite on the assembled release. `qualification.yml` is unchanged.
11. **Not reproducible.** relay-minimal-vm showed that two builds of the same head can
    differ, because the binaries hold the builder's cargo path and a cross build uses
    another linker. Making them identical would change the released binary's build, so
    this is not free and is not done here. An operator's own build is the same shape
    (FORM-15), not the same bytes.

## How it works

**buildwarden-specs**: a new directory, `relay-shape-linux-vm/`, laid out as the others are
(`v1.md`, its schema for the shape entry, `cases/`, `cmd/bw-conformance-relay-shape-linux-vm`,
`CHANGELOG.md`, `not-machine-checked.txt`, the root package). It gets its row in the
README, its place in `go.work` and its place in CI and the release workflow. `v1.md` has
the convention's sections:

```
Scope and roles     the shape linux-vm/v1; roles release (the entry and its files) and
                    launcher (the VM it boots); what is out: other hypervisors' formats
Transport           FORM-1's: the files are a release's, at its base location
Messages and fields the shape entry: shape "linux-vm/v1", os "linux", arch amd64|arm64,
                    memory_mib, files {kernel, initramfs[, contents]};
                    kernel: x86 boot protocol bzImage (amd64), the arm64 Image (arm64);
                    initramfs: newc cpio, gzip; contents: free form, never read;
                    the VM: direct kernel boot, devices, NIC order, the command line,
                    its warden. words, the launch values the image fixes
Ordering            the launcher reads, checks (FORM-40), boots; the image brings up
                    its links and firewall and starts the relay; claim on <eth1>:8301
                    with a build_link; the launcher stops the VM from outside
Errors              a missing or malformed warden. word, or a failed step: the VM powers
                    off and serves nothing; a relay that exits: the VM powers off, never
                    claimable again; a failed announcement of the upstream address is not
                    such a step and does not stop the boot (q2)
Limits              the command line within the kernel's limit, which the builder takes
                    from the pinned kernel for each architecture
Versioning          v0.x.y edited in place; an incompatible change is linux-vm/v2
Conformance         which LINUXVM- requirements are the release's, the image's, the
                    launcher's
Known divergences   none
```

Its suite takes a `release` target, as relay-release-forms' does. Static cases run for
every `linux-vm/v1` entry: its members, each file against the manifest, the kernel's header
for its architecture, and the initramfs as a gzip newc archive holding an executable
`init`. Boot cases run for the entry of the harness's own architecture, under qemu in the
Linux sandbox, booted only as the document says. With the static words, a claim with a
`build_link` gets its 200 and the console carries the relay's start line. With no
`warden.claim_token`, the VM powers off, by the kernel's own last line and not a reset, and
its claim port never answers. A release with no
`linux-vm/v1` entry has every case reported not applicable. The requirements of the
launcher, and those of the image that one boot cannot reach, are listed in
`not-machine-checked.txt`.

**buildwarden-relay**:

```
release.yml
  build (per arch runner)   as today, then: appliance build (same job, same RELAY_VERSION,
                            so sbin/relay is this job's binary); appliance check;
                            conformance run -target relay-appliance-<arch> (every suite);
                            copy vmlinuz, initramfs, manifest.json as linux-vm_<arch>_*
                            beside relay_linux_<arch>; upload
  assemble                  release manifest: binaries as today, and one linux-vm/v1 entry
                            per architecture whose files it finds
  verify (per arch runner)  release check: relay-release-forms and relay-shape-linux-vm
  publish                   every file of the manifest, binaries and shapes, checked by
                            sha256 and uploaded; the notes name the image and the source
conformance/relay-shape-linux-vm/go.mod
                            pins the shape's specification, so the manifest's specs name it
```

`release manifest` takes the image files from the directory by name, as it takes the
binaries. An architecture with only some of its required roles is refused, and so is an
image without a binary of its architecture, or whose `sbin/relay` differs from that binary.
A directory with no image files gives a manifest with no `shapes`, as today, so an
operator's binary-only release is unchanged. CI's `images` job also puts its own image and
relay together as an operator's release and runs `release check` on it, so the operator's
path is exercised on every pull request.

**Merge order**: buildwarden-specs first. Jeff then makes `relay-shape-linux-vm/v0.1.0-dev.1`,
and a `conformance/` development tag first if the harness changed. Then buildwarden-relay,
whose pin names the specs commit until that tag exists. The answer to q2 repeats both steps
with `relay-shape-linux-vm/v0.1.0-dev.2` and no harness tag. Until it is moved to the tag,
`check-tag` refuses a release, as it does for any pin at a commit.

## What a user sees

- **The shape `linux-vm/v1`** and its document, `relay-shape-linux-vm/v1.md`, with the
  command `bw-conformance-relay-shape-linux-vm` (`run -target`, `requirements`,
  `version`), as every suite has.
- **A relay release's new files**, flat as GitHub release assets must be:
  `linux-vm_amd64_kernel`, `linux-vm_amd64_initramfs`, `linux-vm_amd64_contents.json`, the
  same three for `arm64`.
- **`relay-release.json`** gains `shapes`:

  ```json
  "shapes": [
    {
      "shape": "linux-vm/v1",
      "os": "linux",
      "arch": "amd64",
      "memory_mib": 512,
      "files": {
        "kernel": {"name": "linux-vm_amd64_kernel", "size": 0, "sha256": "..."},
        "initramfs": {"name": "linux-vm_amd64_initramfs", "size": 0, "sha256": "..."},
        "contents": {"name": "linux-vm_amd64_contents.json", "size": 0, "sha256": "..."}
      }
    }
  ]
  ```

  `specs` gains `relay-shape-linux-vm/vX.Y.Z`.
- **`cargo xtask release manifest <dir>`**, new refusals, each followed by what fixes it:
  - `release: <dir> holds linux-vm_<arch>_<role> but not linux-vm_<arch>_<role>: an image has a kernel and an initramfs`
  - `release: <dir> holds the linux-vm image for <arch> but no relay_linux_<arch>: an image ships with its binary`
  - `release: linux-vm_<arch>_contents.json gives sbin/relay sha256 <a>, and relay_linux_<arch> is <b>: build the image from that binary`
  - a file named `linux-vm_` that is none of these is refused as any unknown file is today.

  Its success line also names the shapes it wrote.
- **`cargo xtask release check <dir|url>`** runs both suites, and needs qemu for the
  host's architecture and root for the boot cases. A missing qemu is refused, with the
  install command.
- **The release notes**: one more paragraph naming the image, its document, and the kernel's
  licence, source links and written offer (Decision 9), and the check command covering the shapes' files
  too.
- **Docs in the same change**: `docs/running.md` ("The appliance": the release carries it
  as `linux-vm/v1`), `CONTRIBUTING.md` ("Releasing": the release's files, and the
  operator's recipe with the image), `conformance/README.md`; in specs, the README's
  tables and `relay-release-forms`' pointer to its first shape.

## Defaults and fallbacks

- `warden.net` defaults to `dhcp`: the appliance's own default, which the document
  states and does not change.
- `release manifest` writes no `shapes` for a directory with no image files, as today.
  A partial image is refused, never left out.
- The boot cases use KVM when `/dev/kvm` opens and emulation otherwise, and say which,
  as `appliance check` does.
- None other. The document defines no default for a launcher. The memory, the devices and
  the console are its choices within what the document requires.

## Security

- **No trust root** (FORM-15): the document defines no check of its own. A launcher checks
  the image's files as it checks the binary, by FORM-24 to FORM-27, and only as its
  operator configures.
- **The release workflow** (a security path) keeps its posture. It restores no cache, its
  checkouts persist no credentials, its actions are pinned by SHA, and the publish job
  alone can write and runs nothing of the repository. The new input, the netboot
  tarball, is fetched against the sha256 `pins.toml` gives. A mismatch fails the run.
- **The image's boundary is unchanged**: the same init, firewall and boot words as
  relay-minimal-vm. The claim token stays on the command line (BOOT-06), and the
  document says where that makes it visible.
- **What is published is what was tested**: Decision 8's refusal, and the publish job's
  sha256 check of every file the manifest names.

## Tests

- **Use case 1 (a driver finds, fetches, checks and starts the image)**: the shape's
  suite against the assembled release, in `verify` on both architectures. It reads the
  manifest, checks the files and boots the entry only as the document says, without the
  relay's target files. Before the item is ready, the same suite runs against a release
  of the pull request's dry run (label `release`), with `release check` on it, and the
  evidence gives the run.
- **Use case 2 (an operator's build serves the same launchers)**: CI's `images` job
  assembles a release from its own image and binary, by CONTRIBUTING's recipe with another
  `RELAY_VERSION`, and `release check` passes on it.
- **The tested files are the published ones**: in the dry run, the digests of the
  `verify` job's files equal the digests of the `build` job's files, and the image's
  `sbin/relay` equals the binary. The publish job's sha256 check holds that at release.
- **Unit (xtask)**: `release manifest`'s shape entries from a directory, and each
  refusal above; the publish job's check list, taken from both binaries and shapes.
- **The offer**: `release check`'s dry run shows the notes and each architecture's
  `contents` with the offer, and links for the kernel version `contents` names; a unit test
  refuses a source pin whose version is not the pinned Alpine release's.
- **Unit (specs)**: each static case against good and bad entries (a missing role, a
  kernel of the other architecture, an initramfs that is not gzip or not newc, no
  `init`); the schema's examples; a release without the shape reports not applicable.
- **Native**: the item names no host. The vz and Mac qemu boots of these files are
  minimal-vm-vz's and relay-minimal-vm's, and each driver's M6 adoption validates on its
  own host.
