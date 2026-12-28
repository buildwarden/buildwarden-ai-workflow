# The firecracker driver takes no Containerfile

## What and why

The firecracker driver's part of explicit-build-input: a build names its script, and the image it runs
in when it has one. "The driver" is the one from its own repository; the old copy compiled into
`warden` is frozen and does not change. The driver no longer turns a Containerfile's `FROM` into a cloud
image, `describe` no longer states the containerfile capability, the kit is the one that has
explicit-build-input, and the guide says to name a script, with `--image` on a file it prepared.
Brief: https://claude.ai/artifact/QtDcBH1wEEfffUqu6hT7th.

## Decided by Jeff

- 2026-12-26 (card): the brief.

- q1 (card, 2026-12-28): this merges with one fault unexplained, which its diff does not touch: a kept relay VM's record was lost once on Linux. The fix, `firecracker-slot-record-dropped-silently`, goes in before the first Firecracker release tag.

## Decided without Jeff

- The file that `warden image prepare` prints is booted as it is. Until now a build given that file
  converted it once more, into a second raw copy of the same size. A file changed since it was prepared
  is judged and converted like any other, and so is one that another driver prepared. The old copy still
  converts it again.
- An image file that does not exist, as `--image ubuntu:24.04` names, is refused with a fix that names
  `warden image prepare`, and so is an image with no single root partition.
- The kit pin is buildwarden's trunk at b7545054, the merge of driver-install, which has
  explicit-build-input and the `driver-release` that firecracker-release uses. Its `warden` has no
  `--guest-os`, so the driver's one refusal that named that flag now says `--guest`.
- The driver needs a `warden` later than v0.7.0-dev.9: that one and older ones refuse a driver whose
  `describe` lacks the capability. The guide says so.
- `make build-link` keeps every case. Its disk-image builds now run a script in the prepared
  `ubuntu:24.04`, which it prepares first; if that fails, it stops there with a failed line.
- AGENTS.md's native cases 2, 4, 6 and 11 name a script and the prepared image where they had `FROM
  ubuntu:24.04`, a `COPY` or `--base-image`. Case 2 also gains the two refusals, `--dockerfile` and a
  build that names nothing, and checks that the build converts nothing.

- firecracker-release (PR 7) merged first, so this branch adapts it: the installation page and the
  release's notes ask for a `warden` later than v0.7.0-dev.9, and AGENTS.md's native case 12 names its
  script and its prepared image. The driver's first release therefore needs a `warden` tag newer than
  v0.7.0-dev.9, as qemu's does.
