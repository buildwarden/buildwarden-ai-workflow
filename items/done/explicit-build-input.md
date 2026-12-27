# A build's input is named, never found

## What and why

`warden` builds what a project names and nothing it happens to find, so a project builds the same
thing on every machine. Third part of K5.
Brief: https://claude.ai/artifact/QtDcBH1wEEfffUqu6hT7th. Registry design: buildwarden's
docs/design/driver-registry.md, "The build input".

## Decided by Jeff

- 2026-12-26 (card): "Yes, with both recommendations": both items at priority 4; the relay image's
  variable becomes WARDEN_RELAY_IMAGE; `warden build` takes a directory only.
- 2026-12-27 (cloud loop thread, design review): "That is exactly right": the design is approved. Images
  named as `ubuntu:24.04`, prepared automatically by default, are a follow-up item (the idea
  vm-image-by-prepared-name), not this one.

## For the designer

- Without a rename, an existing WARDEN_IMAGE would silently make a relay image the build's image:
  say in the guide's breaks how someone who set it finds out.
- The container driver already takes a script and a base image from `warden` (`start.base_image`),
  since `warden` translates the Containerfile.
- examples/ holds two Windows directories that rely on finding build.ps1.
- driver/linuxguest's FROM lookup is also what `image prepare` uses to fetch cloud images.

## Decided without Jeff

"An old copy" is a driver built from buildwarden's own tree (qemu, firecracker, hyperv inside `warden`;
container, vz beside it); the others are the drivers from their own repositories.

- A script in a container needs an image: neither container driver, old or new, has a default one.
  `warden` refuses it before anything is made. The brief calls the image optional; it still is for a VM.
- Every build prints an `input:` line, which also names the levels it did not use. It is how someone
  whose old `WARDEN_IMAGE` meant the relay sees it, when the build does not stop.
- The old container copy cannot learn `WARDEN_RELAY_IMAGE`, so `warden` gives drivers that value under
  the old name as well, and never the user's `WARDEN_IMAGE`. This ends with the old copies (K3b).
- An image alone, or beside a Containerfile, is an error; so is an empty flag.
- A relative path is taken from the directory `warden` runs in, the rule the config file already has.
- For a VM, `--image` takes a file, not a catalog name such as `ubuntu:24.04`: the file that `warden
  image prepare` prints. Taking the name of a prepared image is saved as an idea.
- An image name for a container that is not a reference (it starts with `-`, or has a space) is refused,
  a `FROM` included. That is the second half of the held item workdir-in-context.
- The qemu driver's native build-link check loses its host-path `FROM` cases, as that form is gone;
  every other case stays, its cached image now given with `--image`.
- The contract keeps `image` and `base_image`, one per kind of guest, so the old container copy runs a
  script in an image unchanged. The kit still prints `containerfile` for the old copies; `warden`
  ignores it.
- Building it: the fixes name the config file in use when `--config` or `WARDEN_CONFIG` chose it, and
  say how a VM driver's name is dropped (`--driver`, `WARDEN_DRIVER` or `[runtime] driver`).
- A file that cannot be read, or a Containerfile instruction `warden` cannot translate, now stops the
  build before anything is made, as the design's errors do.
- `WARDEN_IMAGE` is in every driver's environment, empty when no relay image is set, so that a driver
  never meets the user's value.
- `dockerfile` joins the flag names a driver may not declare, as `script` and `image` are.
- The old container copy's errors still say `WARDEN_IMAGE`; the guide says so.
- The container driver's `make build-link` now names that driver: `warden` picks a VM where one fits.
- The test of a Containerfile's `FROM` as a VM's image (TestCharacterizeContainerfileImage) went with
  the lookup; another holds which image field each kind of guest gets.
- More tests went with what they tested, none of which exists any more: TestStageBuildBaseImage (a
  `FROM` for a VM), the six TestResolvePath_* (a file as the path) and the two TestResolveBuildInput*
  (the lookup). What still holds of them is in TestInputRefusals, TestBuildContext,
  TestBuildLooksForNoInput and the staging tests.
- A script whose image is `scratch` is refused with an error of its own, `scratch (--image) is no image
  to run build.sh in`: the design refuses it and gives no words for it.
- driver-release's trunk merged in: the qemu release's native case takes the file `image prepare`
  prints, not `FROM alpine:3.21`; its notes and installation page ask for a `warden` later than
  v0.7.0-dev.9, which refuses this driver, so the driver's first release needs a newer `warden` tag.

## Merge order

buildwarden first, then buildwarden-driver-container and buildwarden-driver-qemu in either order.
Both drivers pin the kit at 22f95f5b8d33, this item's tested head, which the merge brings into the trunk;
the pin moves on with the next kit tag.
