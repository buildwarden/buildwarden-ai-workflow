# relay-release-hyperv-disk: design

Refs: specs = buildwarden-specs at `origin/program/componentization` (b4833ff), relay =
buildwarden-relay at `origin/program/componentization` (c78af92); the hyperv driver's
`internal/hyperv/{relayseed,provision}.go` and the kit's `driver/relaysource` at their
`origin/program/componentization`; Alpine 3.25.0's `systemd-efistub 262.2-r0`, whose
`.PKGINFO` gives `origin = systemd-boot` and `license = LGPL-2.1-or-later`.

## Decisions

1. **The brief's approach, unchanged.** The disk gets its own specification in
   buildwarden-specs, a new shape beside `linux-vm/v1`, whose boot channel is the relay
   seed CD and not the kernel command line. The release workflow builds the disk from the
   exact relay binary it tested, checks it and publishes it, and states the licence and
   source of the systemd boot stub inside it as it does for the kernel. GitHub's runners
   boot it under qemu as far as it goes without Hyper-V; hyperv-relay-vm proves the real
   boot of a released disk on windows-hyperv.
2. **The shape is `hyperv-vm/v1`**, in `relay-shape-hyperv-vm/v1.md`, requirement prefix
   `HYPERVVM`, with its own schema `v1.entry.schema.json`, suite, command
   `bw-conformance-relay-shape-hyperv-vm`, `not-machine-checked.txt` and `CHANGELOG.md`
   (first release `v0.1.0`). Why the name: the shape needs Hyper-V's own devices (VMBus,
   its SCSI controller, its synthetic NICs) and boots nowhere else, as `linux-vm` names
   what boots its files. `linux-vm/v1` and `relay-release-forms` are not changed.
3. **The entry**: `shape` `hyperv-vm/v1`, `os` `linux`, `arch` `amd64` (the one value of
   this version; another is a compatible change), `memory_mib`, and `files` with two
   roles: `disk`, required, and `contents`, optional, which a launcher MUST NOT need, as
   LINUXVM-6. At most one entry per `arch`. Why `disk`: it is the kit's provisional role
   for one boot disk (`relaysource.RelayDisk`), so the driver's adoption takes it as it is.
4. **What the document holds the `disk` to**: a fixed VHDX holding a GPT disk with an
   EFI system partition, FAT, whose file `\EFI\BOOT\BOOTX64.EFI` is a PE32+ EFI
   application for x86-64, which a generation 2 VM's firmware boots from its default
   boot path with Secure Boot off; and the relay in it, byte for byte, the release's
   binary for `linux/amd64` (as LINUXVM-5). How that file carries the kernel, the
   initramfs and the command line (this release's: a UKI) is the release's own. Why:
   that is what a launcher relies on, and no more.
5. **The launcher's machine**, each a numbered requirement: a generation 2 VM with Secure
   Boot off; the `disk` its first boot device, unchanged, which it may boot through a
   differencing disk whose parent is the file, as the hyperv driver does; two network
   adapters, the first the build link (`eth0` in the image), the second the upstream link
   (`eth1`); the relay seed on a DVD drive of its SCSI controller, attached before the
   machine starts; the Time Synchronization integration service on (FORM-34; the image
   loads `hv_utils` before the relay starts); COM1 kept as the console (FORM-39, as
   LINUXVM-21); at least `memory_mib` of startup memory; and the machine stopped by the
   launcher (as LINUXVM-17). Entropy (FORM-33) is the processor's random instructions,
   which a generation 2 VM on x86-64 has and the image's kernel seeds from; power-off is
   ACPI S5, which a generation 2 VM has. Hyper-V opens a disk by its file name's
   extension: the document says, as a note and no requirement, that a launcher gives
   its copy a name ending in `.vhdx`.
6. **The boot channel is the relay seed, as the hyperv driver writes it**: an ISO 9660
   image with Joliet, which carries the file's name exactly, with the volume label `WARDENRELAY`, holding one file `warden-relay.conf` of
   ASCII lines `warden.<key>=<value>`, each ending in LF, at most 4 KiB. Its words are
   `warden.seed=1`, always, and `linux-vm/v1`'s command-line words with their values and
   rules, restated in this document (`warden.net`, `warden.nat_ip`, `warden.nat_prefix`,
   `warden.nat_gw`, `warden.claim_token`). A launcher gives those and no other `warden.`
   word. The image's own requirements are `linux-vm/v1`'s, restated: vm mode on
   `--build-if=eth0` and `<address>:8301`, the links and firewall before the relay, no
   claim endpoint on the build link, no IPv6, the log on the console with its start line,
   and power-off on every stop, its reason given without the token, and on the relay's
   exit, never a reset. Why: the driver's seed (`relayseed.go`) is unchanged by its M6
   move (minimal-vm-hyperv, decision 5), and the document is whole without the other.
7. **The suite checks a release by its files and boots nothing**: the entry against the
   schema, one per `arch`; each file's size and digest; the disk read back to its boot
   file (a fixed VHDX, a GPT, an EFI system partition, `\EFI\BOOT\BOOTX64.EFI` a PE32+
   x86-64 EFI application). Every requirement of the launcher and of the booted image is
   in `not-machine-checked.txt`, as is the relay byte for byte (the release's builder
   holds it: `release manifest` and `appliance check -platform hyperv`). A release with no
   `hyperv-vm/v1` entry has every case not applicable. Why no boot: a harness host has no
   Hyper-V, and under qemu the image stops at its first VMBus module, which is this
   image's and not the shape's.
8. **The release carries, for amd64, `hyperv-vm_amd64_disk.vhdx` and
   `hyperv-vm_amd64_contents.json`**: the variant's `appliance.vhdx` and `manifest.json`.
   Not its `BOOTX64.EFI` or `initramfs`, which a launcher does not use and `contents`
   describes. The `.vhdx` is for whoever downloads it by hand; the kit names its copy by
   role whatever the name.
9. **Built in the release's `build` job, amd64 leg, after the common image's files are
   copied into `release/`**: `appliance build -platform hyperv`, then `appliance check
   -platform hyperv` (its read-back and its qemu boot under OVMF to `init: stopped:
   loading hv_utils: `), then the two files copied in. "The exact binary it tested" is held
   by digest: `release manifest` refuses a disk whose `contents` gives another
   `sbin/relay` than the release's `relay_linux_amd64`, or another disk than the one
   beside it. The `verify` job's `release check` runs the new suite with the other two.
10. **The stub's licence and source as the kernel's**: the variant's `manifest.json`
    gains, in `uki.stub`, `license` (`LGPL-2.1-or-later`) and `source_offer`, a text
    whose one home is `appliance/stub-source-offer.txt`, filled in by the build as
    `appliance/source-offer.txt` is: the licence, Alpine's recipe `main/systemd-boot` at
    the commit the package itself names, the upstream files it names with their sha256,
    and the same written three-year offer. The build reads `origin`, `license` and
    `commit` from the pinned apk's `.PKGINFO` and refuses a stub that is not
    `systemd-boot`'s or not `LGPL-2.1-or-later`, naming the file to update: the text
    would no longer be true; and one that names no whole commit, which has no recipe to
    link. Why the commit and not the release's tag (Jeff, q1): Alpine keeps only a
    package's newest build and may make one between two releases, whose recipe no tag
    has; the disk must still build. The text says the package is from Alpine's branch
    (`3.25`), as it may be newer than the release.
    The release's notes give it under its own heading, and whoever pushes the tag keeps
    its copy, as for the kernel.
11. **The stub's upstream files are pinned beside it**: `pins.toml` `[appliance.x86_64]`
    gains `efistub_source`, a list of `{ url, sha256 }` as `source` is (today systemd's
    `v262.2` tarball). The build fetches none of them; `appliance update` moves it with
    `efistub`, from that recipe at the commit the new package names, so that a package
    built again since the release never stops an update; it refuses a recipe that takes an
    upstream file it does not know, as the kernel's does. The recipe's own files
    (`ukify.hook`, `ukify.conf`) are in the recipe's directory, which the offer links.

## How it works

**buildwarden-specs**, `feat/relay-release-hyperv-disk`:

```
relay-shape-hyperv-vm/
    v1.md                    the document, in the README's sections (decisions 2 to 7)
    v1.entry.schema.json     the entry (decision 3)
    cases/                   entry valid; files as stated; disk reads back to its boot file
    cmd/bw-conformance-relay-shape-hyperv-vm/
    spec.go, doc.go, go.mod, CHANGELOG.md (v0.1.0), not-machine-checked.txt
README.md                    the table's row, "nine suites", Implementations
go.work, CI                  the new module, as each other's
```

The harness (`conformance/`) gains only what the suite needs to read its files; if it
changes, its own CHANGELOG and tag follow, as for any change of it.

**buildwarden-relay**, `feat/relay-release-hyperv-disk`, after the specs:

```
appliance build -platform hyperv:
    as today, and: read .PKGINFO from the pinned apk; origin systemd-boot and
    license LGPL-2.1-or-later, or stop
    uki.stub += license, source_offer (appliance/stub-source-offer.txt, filled in)

release.yml build, amd64 leg (after the common files are in release/):
    apt-get install ... ovmf
    cargo xtask appliance build -platform hyperv
    cargo xtask appliance check -platform hyperv
    cp target/appliance/x86_64-hyperv/appliance.vhdx release/hyperv-vm_amd64_disk.vhdx
    cp target/appliance/x86_64-hyperv/manifest.json  release/hyperv-vm_amd64_contents.json

release manifest <dir>:
    as today, and for hyperv-vm_amd64_{disk.vhdx,contents.json}:
        contents without disk, or a disk without relay_linux_amd64: refuse
        contents' sbin/relay != the binary's sha256: refuse
        contents' disk (size, sha256) != the disk's: refuse
        the entry {shape hyperv-vm/v1, os linux, arch amd64, memory_mib 512,
                   files {disk, contents?}}
assemble:  notes as below, the kernel's offer from every *_contents.json
verify:    release check runs relay-release-forms, relay-shape-linux-vm and
           relay-shape-hyperv-vm
```

`conformance/relay-shape-hyperv-vm/go.mod` pins the new specification, so the
manifest's `specs` names it and `release check-tag` holds it to a release.

**Merge order.** 1. buildwarden-specs' PR into `program/componentization`. 2. Jeff tags
`relay-shape-hyperv-vm/v0.1.0` (and `conformance/` if it changed). 3. The relay's branch
moves its pin from the specs commit to that tag; its PR, with a `release` dry run green,
merges. 4. Jeff tags a relay pre-release, which carries the disk; hyperv-relay-vm adopts
it. relay-shape-oci-image and relay-simplify change `release.yml`, `release.rs` and the
specs README too: whichever merges later takes the trunk in.

## What a user sees

- **A relay release's files** gain, beside the others:

  | File | What |
  |---|---|
  | `hyperv-vm_amd64_disk.vhdx` | The Hyper-V variant's `appliance.vhdx`, as the shape `hyperv-vm/v1` |
  | `hyperv-vm_amd64_contents.json` | Its `manifest.json`, with the offers of its kernel's and its stub's source |

- **`relay-release.json`** gains the entry

  ```json
  {
    "shape": "hyperv-vm/v1",
    "os": "linux",
    "arch": "amd64",
    "memory_mib": 512,
    "files": {
      "disk": {"name": "hyperv-vm_amd64_disk.vhdx", "size": <n>, "sha256": "<hex>"},
      "contents": {"name": "hyperv-vm_amd64_contents.json", "size": <n>, "sha256": "<hex>"}
    }
  }
  ```

  after the `linux-vm/v1` entries, and `specs` names `relay-shape-hyperv-vm/v<x.y.z>`.
- **The release's notes**: the first paragraph adds, after the Linux VM image's sentence,
  "and for amd64 the Hyper-V boot disk `hyperv-vm/v1`, the same kernel and relay in one
  UEFI file on a fixed VHDX, read back and booted under qemu as far as it goes without
  Hyper-V", with a link to the document at its tag as for `relay-shape-linux-vm`. After
  "## The image's kernel and its source" comes "## The Hyper-V disk's boot stub and its
  source", the stub's `source_offer`. The kernel's offer is still given once when the
  texts are the same.
- **`manifest.json` of the variant**: `uki.stub` gains `license` and `source_offer`.
- **`appliance build -platform hyperv`**, new refusals:
  - `appliance build: <url> is systemd-efistub of <origin>, not systemd-boot: appliance/stub-source-offer.txt names systemd-boot's recipe; update it and this check`
  - `appliance build: <url> is licensed <license>, not LGPL-2.1-or-later: appliance/stub-source-offer.txt says LGPL-2.1-or-later; update it and this check`
  - `<url> gives "<commit>" as the commit of its recipe, not 40 lowercase hex digits: appliance/stub-source-offer.txt cannot link the stub's source`
  - `pins.toml [appliance.x86_64] has no efistub_source`
- **`release manifest`**, new refusals, and its line `release: wrote ...` lists `the
  shape hyperv-vm/v1 for amd64`:
  - `release: <dir> holds hyperv-vm_amd64_contents.json but not hyperv-vm_amd64_disk.vhdx: the Hyper-V disk ships with its contents or alone`
  - `release: <dir> holds the hyperv-vm disk for amd64 but no relay_linux_amd64: a disk ships with its binary`
  - `release: hyperv-vm_amd64_contents.json gives sbin/relay sha256 <a>, and relay_linux_amd64 is <b>: build the disk from that binary`
  - `release: hyperv-vm_amd64_contents.json does not describe the hyperv-vm_amd64_disk.vhdx beside it: take the two files of one build`
  - the "no file of a release" refusal lists `hyperv-vm_amd64_disk.vhdx` and
    `hyperv-vm_amd64_contents.json` among a release's files.
- **`pins.toml`** `[appliance.x86_64]` gains `efistub_source = [ { url = "...", sha256 =
  "..." } ]`; `[appliance.aarch64]` is unchanged.
- **`appliance/stub-source-offer.txt`**, the stub's offer, with `{version}`, `{alpine}`,
  `{recipe}` and `{files}` filled in, held to the same form as `source-offer.txt`.
- **buildwarden-specs**: the document `relay-shape-hyperv-vm/v1.md`, its schema, and
  `bw-conformance-relay-shape-hyperv-vm` with the README's `run`, `requirements` and
  `version`, exit codes as every suite's.
- No exit code changes.
- **Docs in the same change**: relay `docs/running.md` ("The Hyper-V variant": a release
  carries it as `hyperv-vm/v1`, the two files, the stub's licence and offer; the sentence
  that no release carries it goes), `CONTRIBUTING.md` ("Releasing": the two files, the
  operator's two `cp` lines and `appliance build -platform hyperv`, and the stub's source
  in "Keep the kernel's source", with its own download lines), `conformance/README.md`
  where it lists the suites; specs `README.md`.

## Defaults and fallbacks

- A release directory without the disk's files has no `hyperv-vm/v1` entry, as one
  without an image has no `linux-vm/v1` entry; the release workflow always builds it.
- `memory_mib` is 512, the memory every test boots it with (`release.rs`' `MEMORY_MIB`).
- `contents` is optional in the shape and carried by this project's releases.
- No fallback: a stub whose `.PKGINFO` does not match the offer stops the build; a disk
  of another build or another relay stops `release manifest`.

## Security

The release workflow's hardening is unchanged: no cache, a read-only token outside
`publish`, which uploads what the manifest names and nothing else. New in it:

- **One more file from the build into a published release**, built in the same job from
  the binary the suites tested, and tied to it by digest (decision 9); the disk's own
  inputs are pinned by sha256 already (minimal-vm-hyperv).
- **No trust root**: the document defines no check, as FORM-15 asks; a launcher checks
  the disk as any file, by its operator's `relay_verify` (GLOBAL-12).
- **Secure Boot off and the UKI unsigned**, as today; the shape states it, so a launcher
  knows it boots an unsigned file it has checked by its own configuration.
- **The token** is in the seed, never on a command line: the document says who can read
  it (the host's file, the guest's init and relay).
- **The stub's `.PKGINFO`** is read from the apk whose sha256 is pinned (by `appliance
  update`, from the one it pins), to refuse, and for the commit the offer's link and
  `update`'s recipe are at (Jeff, q1). The commit is taken only as 40 hex digits, into a
  URL of Alpine's own tree, so the metadata chooses a commit and no other place.

## Tests

- **Unit** (relay xtask): `release manifest` writes the `hyperv-vm/v1` entry from a
  directory with the two files, and each refusal above (contents alone, no binary,
  another relay, another disk); a directory without them writes today's manifest; the
  stub's offer filled in and refused as `source-offer.txt`'s is; `.PKGINFO`'s origin and
  licence read, and each refused; `efistub_source` read, moved by `update` from a recipe,
  and a recipe with an unknown upstream file refused.
- **Unit** (specs suite): the cases against fixture releases: a whole entry passes; a
  second amd64 entry, an `arm64` entry, a missing `disk`, a wrong digest, a dynamic VHDX,
  a disk with no EFI system partition, and a boot file that is not PE32+ x86-64 each fail;
  a release without the shape is not applicable. Every requirement cited or listed.
- **CI** (relay): the `release` label's dry run on the PR runs everything but publish,
  green: the amd64 leg builds and checks the disk, `assemble` writes the entry and the
  notes with both offers, and `verify`'s `release check` passes all three suites.
- **The common images**: the `linux-vm/v1` entries, files and suite are as before.
- **The real boot** of a released disk on windows-hyperv is hyperv-relay-vm's; this item
  names no host.
