# A tag releases a driver

## What and why

Each driver repository publishes its driver and the registry entries for it when a tag is pushed.
This item sets the pattern in the kit and qemu; container-release, firecracker-release,
hyperv-release and vz-release follow it. Row 7 of K5's plan.
Brief: https://claude.ai/artifact/596G8AzWTJfKttwEDsS7SV. Registry design: buildwarden's
docs/design/driver-registry.md, "The registry".

## Decided by Jeff

- 2026-12-26 (card): "Yes, starting at v1.0.0-dev.1": the five items at priority 4, with the relay's
  terms for the kernel's source. He said earlier that the relay's wording may change once other
  maintainers and a lawyer have seen it; the drivers follow any change.
- 2026-12-26 (card on K5's plan): no GitHub Mac runners; vz's releases are built on his Mac.
- 2026-12-27 (card, design review): the design is approved.
- 2026-12-27 (card, q1): "Yes, keep it like the relay": anyone with write access may push a driver's
  pre-release tag; the design's Security note and docs/releasing.md are corrected to say so.
- 2026-12-27 (cloud loop thread, on skarnet.org being unreachable and a backup source): "I don't want to
  bother doing a full file-by-file check and as I'm not familiar with skarnet, I'm not sure others would
  find it as trustworthy anyway even if it is the true source. I'd at *best* compare against alpine's
  offered source." So utmps and skalibs come from Alpine's own copy (distfiles.alpinelinux.org), in place
  of skarnet.org, held to the sums of Alpine's recipes; no second source, and no fallback.

## For the designer

- The pattern to follow is buildwarden-relay's release.yml, its hardening included, and its
  CONTRIBUTING.md, "Releasing".
- Alpine keeps only a branch's current package, so qemu's pinned kernel and BusyBox can be gone when a
  tag is pushed: say what a release does then.
- Check every program in the initramfs for its licence, not only the kernel and BusyBox.
- Native check: the dry run's file, installed alone, runs a build.

## Decided without Jeff

- linux/arm64 is released too, though no machine of ours has run a build with it: the guide names that
  host. GitHub's arm64 Linux runs the static checks on the file, and the notes and guide say the rest.
- A Mac file of a later release is not run on a Mac before it is published. The dry run's file is, in
  this item; after that a test in `make test`, and `warden`'s own check at install, hold it.
- When Alpine has removed a pinned package, the release fails, nothing is published, and that version
  number is left unused. There is no copy to fall back to. `docs/releasing.md` says how to look first.
- BusyBox has three more libraries linked into it: musl (MIT), utmps and skalibs (ISC). The source
  links, the offer and the copy Jeff keeps cover them.
- The release has a file of licence texts, `third-party-licenses.txt`, with the offer at its head. The
  relay's releases only link the GPL's text. Someone who installs through a registry gets the driver
  file alone, so they find the offer on the release's page, as with the relay's images.
- The source is pinned by the SHA-512s in Alpine's recipes, and the release downloads and checks all
  of it before it publishes. One script does that and makes Jeff's copy.
- A released driver links its installation page at its own tag, as `main` has no such page yet and an
  entry never changes.
- What the five releases share is a program in the kit, `driver-release`, not a shared workflow.
- A dry run is version `0.0.0-dryrun`, since an entry takes no `dev`, and builds the pull request's
  head, not its merge.
- Built: the driver no longer holds the builder's paths, and that took `-trimpath` in
  `build-initramfs.sh` too, for the `warden-io` inside the initramfs.
- Built: each recipe in `tools/build-vm/sources` is pinned at the commit that built its package, five
  commits and not one. Each also names its licence texts, which `fetch-sources.sh` takes out of the
  downloaded source for `third-party-licenses.txt`, so that they are always of the version released.
- Built: `fetch-sources.sh` takes the recipes with git, which checks them against their commit, and
  requires the recipe to give the version and the SHA-512s pinned.
- Built: `driver-release check` also refuses an entry whose bytes or name are not those `entry`
  writes, since registry-publish copies them as they are. `licenses` covers the modules of every
  system, and texts a module keeps beside code it took from elsewhere.
- Built: the kit's change to `describe` carries a `Tier1-Allow: GLOBAL-08` trailer: the driver contract
  does not change, by Decision 3.
- Built (f1, q1): the rule that reserves `vX.Y.Z` also lets one GitHub app by, not only an
  organization's admin, as in the relay's repository; the texts say so.
- Built (f2): `driver-release check` holds all that follows the location's first digest mark to the
  file's digest, not its end alone.
- Built: the qemu driver's kit pin now has driver-selection, so its guide says that `warden`'s old
  compiled-in copy of the driver boots VMs on arm64 hosts only.
- No build of a VM in the release workflow: the native hosts do that on the item.

## Needs Jeff

- After the merge: push the tag `v1.0.0-dev.1` on `program/componentization`.
- For each release: run `tools/build-vm/fetch-sources.sh` and keep the copy for three years.
- Optional: GitHub's "immutable releases" setting on the repository, which locks a published release's
  files and tag. The workflow already publishes the way it asks for.

## Merge order

buildwarden, then buildwarden-driver-qemu. The driver's `go.mod` names a commit of this item's
buildwarden branch, which its merge keeps.
