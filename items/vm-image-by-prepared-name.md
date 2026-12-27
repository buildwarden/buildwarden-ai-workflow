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

## For the designer

- `image-prepare` in the driver contract takes a source and returns a path, so `warden` may be able to do
  most of this for every driver, the old copies included, with no change to them. Check it.
- Firecracker converts its default image on the first build today; qemu with no image is a direct boot.
- A driver whose own repository must change (firecracker, hyperv, vz) gets an item of its own, as
  explicit-build-input-firecracker is: no machine but the cloud has every driver's repository.
