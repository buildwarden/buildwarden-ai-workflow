# A tag releases the finch, podman and docker drivers

## What and why

The container drivers have no release, so a registry has nothing to point to. A pushed tag now publishes
one file for each host, which serves the three names, a registry entry for each name and host, and the two
helper images the drivers run and name by digest. It follows the pattern of driver-release.
Brief: https://claude.ai/artifact/596G8AzWTJfKttwEDsS7SV.

## Decided by Jeff

- 2026-12-26 (card): the brief: driver-release's pattern, the images published with the drivers, first tag
  `v1.0.0-dev.1`.
- From driver-release, and binding here too (2026-12-27): anyone with write access may push a pre-release
  tag, and `vX.Y.Z` is reserved by the repository's rule; the source comes from Alpine's own copy, held to
  its recipes' sums, with no second source; it is offered in writing for three years.

## Decided without Jeff

- Five hosts: the four `buildwarden` releases its old copy for (macOS and Linux, x86-64 and arm64), and
  Windows on x86-64, whose machine validates the driver. No build has been run on an Intel Mac, and the
  notes and guide say so. That is 21 files: 5 drivers, 15 entries, 1 file of licence texts.
- The images are built first and pushed last. An image's digest is known without a push, so the drivers
  name the images, and are tried with them, before anything is public. So the dry run does everything but
  the push, with no access to the packages, and a release that fails a check has pushed nothing.
- GitHub's Linux, x86-64 and arm64, builds with podman from the release's own file and images, which it
  pulls by digest from a registry on that machine. No other driver's release runs a build; here it is the
  only proof, before a tag, that the exact images work.
- Run again after a failure, the publish job goes on past an image already pushed and refuses a tag that
  names another. So only the failed jobs can be run again, for 14 days; after that, a new version.
- Each image's tag is the release's own. `buildwarden` pushes its old copy's images to the same packages under
  `v0` tags; no release here can have one.
- The macOS files are built on Linux, which cannot run them: their entries come from the source
  (`tools/statement`), and `make test` on a Mac holds that to `describe`.
- The network isolation image holds programs under the GPL and LGPL (iptables, nftables, BusyBox, readline,
  gmp and others). The release pins the source of all 18 recipes its packages come from, and of the two
  libraries in its BusyBox, not only of the GPL's; the drivers and the holder hold none under the GPL.
- Its Containerfile does not change: it pins no package version, as a driver built from source makes the
  image too, and would break whenever Alpine moves one. A release compares what the image holds with the
  pins instead, and stops when Alpine has moved a package.
- `make build` compiles without cgo, so that a Linux file needs no C library, and with `-trimpath`. It takes the
  version and the two images together or not at all.
- A release's `describe` links the guide's "Requirements" at its own tag; a dev build links `main`, as before.
- The kit pin stays: 66397fb5 is container-micro-drivers' own commit, which `buildwarden`'s trunk has by its
  merge daeedd2e with the same files. It needs no tag. `warden` v0.7.0-dev.10 runs a driver that is named, but
  does not pick one by itself (tried); the guide and the notes say so.
- The repository got the label `release`, as the other drivers' have.
- finch finds no image by `<name>@<digest>`, so a released driver pulled its helper images in every build there. It
  is now asked again by the digest alone, and the image counts only when its `RepoDigests` hold that very name, so
  that one from another repository is not taken for it. docker and podman keep their one lookup.

## Native round

Every host runs its whole suite by AGENTS.md, as the profile has no list of checks. All of it runs
unattended, with no `sudo`. The dry run at the head gives the files.

- `macos-finch`: its cases, and the new "A release's file", 1 to 4, with `darwin-arm64` and finch. Only the
  Mac shows that the entries made on Linux are what the file says, that the file runs there with its ad-hoc
  signature, and that finch pulls an image for two architectures by its digest (case 4).
- `container-any`: its cases, and "A release's file", 1 to 4, for the machine's own file and each runtime it
  has; on Windows, `windows-amd64` with podman machine.
- `macos-any`, which the profile adds: `make build` and `make test`.

Not proved before the first tag: the push to `ghcr.io` itself. Its steps were run against a registry on the
builder's machine: a first run, a second, one resumed after one image, and a tag that names another image.

## Needs Jeff

- Before the first tag, once: give this repository write access to the two packages. On the settings page of
  https://github.com/orgs/buildwarden/packages/container/holder/settings and of
  https://github.com/orgs/buildwarden/packages/container/netns/settings, "Manage Actions access", "Add
  repository", `buildwarden-driver-container`, role Write. The builder could see that both packages are public and
  that neither has a `v1.0.0-dev.1`, but not who has access. Without it the release stops at the first push with
  nothing published, and "Re-run failed jobs" finishes it once the access is there.
- After the merge: push the tag `v1.0.0-dev.1` on `program/componentization`, alone.
- For each release: run `tools/netns-image/fetch-sources.sh` and keep the copy for three years.
- Optional: GitHub's "immutable releases" setting on the repository.
