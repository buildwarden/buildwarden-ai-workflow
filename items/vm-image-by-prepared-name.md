# A VM image by name, prepared when it is missing

## What and why

After explicit-build-input, building in an Ubuntu VM takes `warden image prepare`, then `--image` with
the file it printed. That path differs per machine, so a shared `warden.toml` cannot say "Ubuntu 24.04".

## Decided by Jeff

- 2026-12-27 (cloud loop thread): "I'd expect a prepare to happen automatically by default *unless*:"
  - "Explicitly turned off by configuration (i.e. something like '--no-auto-prepare')"
  - "The image name is fully specified by path"
  - "There is a cached image already prepared for the specified name (auto-updating the image should be a
    parameter)"
  - "The image name is unspecified and without a sane default for the driver (i.e. HyperV using the latest
    windows server edition is supports, mac using the latest available macos restore, defaulting to one
    already cached)"
  - "The image name is not specific enough to be valid for preparation"
  - "Preparing the image requires elevated privileges which aren't available"
- 2026-12-27, on the brief, including that only names of the driver's own list are fetched
  automatically: "Yes, that all makes sense and I imagined some drivers would simply not be able to
  auto-prepare the image, but should have actionable output on what the user needs to do."
- 2026-12-27: "most providers should effectively be the ones authoring the `warden.toml`": a build
  infrastructure provider may use its own cloud-based drivers per guest system, and controls the
  provisioning, the limits and the choice of drivers. The design and the guide must not assume that the
  file is the project author's.
- 2026-12-28 (q1): keep the wait of up to 10 s for the driver's own error, for every driver. A driver stops
  its relay before it speaks, so an error it sent after the claim, as "replaced under a build", was hidden
  behind `lost the connection to the relay`, with a bug link. The price: a build that has already failed may
  end up to 10 s later. The contract's DRV-54 has the row; design, decision 12.

## For the designer

- `image-prepare` in the driver contract takes a source and returns a path, so `warden` may be able to do
  most of this for every driver, the old copies included, with no change to them. Check it.
- Firecracker converts its default image on the first build today; qemu with no image is a direct boot.
- A driver whose own repository must change (firecracker, hyperv, vz) gets an item of its own, as
  explicit-build-input-firecracker is: no machine but the cloud has every driver's repository.

## Decided without Jeff

"An old copy" is a driver built from buildwarden's own tree; a "separate driver" is one from its own
repository.

- Checked, on "`warden` may be able to do most of this for every driver, the old copies included": it can
  do most, but a driver has to say which names it takes and whether one is prepared, which `image-prepare`
  cannot today. Both are added to the contract.
- The old copies therefore take no names. The refusal says that the driver is an old copy and gives the two
  ways on: the separate driver, or `warden image prepare` and the file.
- Each driver states its list of names. A name must match it exactly; any other value is a file. `ubuntu`
  and `ubuntu:latest` are refused as too vague, with the names they could mean.
- qemu's list is alpine:3.21, debian:bookworm, ubuntu:22.04 and ubuntu:24.04.
- The settings are `--no-auto-prepare` with `[vm] auto_prepare`, and `--auto-update` with `[vm]
  auto_update`. With both, at one level, the build is refused.
- An update that cannot be checked stops the build rather than using the older copy.
- `warden` prepares before the build starts, so preparing takes nothing from `--timeout`; the host is
  checked before the download.
- qemu states no default image: with none named, a Linux build stays a direct boot.

In the build, where it departs from the design's text or adds to it:

- The old qemu copy's fix offers `warden driver install qemu` as well as the repository, now that the trunk
  has it. It is not offered for a Windows guest, for which the separate driver has no names either.
- Preparing turned off by the key has its own words: `[vm] auto_prepare is false in <file>`, `pass
  --no-auto-prepare=false`. `--auto-update` over that key lets the build prepare.
- With automatic update, a line `looking for a newer one (<what turned it on>)` comes before the driver's,
  and the last line says `prepared`. The fix when it cannot look names the key too.
- "Newer" is the server's `Last-Modified` against the file's time; a server that gives none cannot be
  looked at, which stops the build.
- A value with characters a shell reads is never put into a suggested command. The path of a driver given by
  `--driver` is quoted there, or left as `<the driver's file>` where no quoting serves each shell.
- The download and the look for a newer image follow a redirect to `https` alone, a distribution's mirrors
  included. A name only `image prepare` takes, as `ubuntu`, keeps the old copies' download, which does not.
- A download that cannot be written says to check the disk's space and permissions, not the network.
- The refusals of a driver that takes files only also say `or correct the path`.
- `warden image prepare` of the four names takes the same new path in the qemu driver: one download at a
  time, through a partial file.
- A replaced image is looked for just before the build VM starts and about 1 s after its first output (10 s
  with none). One replaced within that second stops the build too, needlessly but safely. Files under a
  prepared Windows layer are covered as well.
- The guide says that preparing ahead has builds download no image, not nothing: every build reads its
  relay's release manifest, which is on GitHub by default.

## Merge order

buildwarden first, then buildwarden-driver-qemu.
