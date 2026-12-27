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

## Decided without Jeff

- The file that `warden image prepare` prints is booted as it is. Until now a build given that file
  converted it once more, into a second raw copy of the same size. A file changed since it was prepared
  is judged and converted like any other. The old copy still converts it again.
- The kit pin is buildwarden's trunk at 0bfc1cfd, the merge of explicit-build-input. Its `warden` has no
  `--guest-os`, so the driver's one refusal that named that flag now says `--guest`.
- The driver needs a `warden` later than v0.7.0-dev.9: that one and older ones refuse a driver whose
  `describe` lacks the capability. The guide says so.
- `make build-link` keeps every case. Its disk-image builds now run a script in the prepared
  `ubuntu:24.04`, which it prepares first; if that fails, it stops there with a failed line.
- AGENTS.md's native cases 2, 4, 6 and 11 name a script and the prepared image where they had `FROM
  ubuntu:24.04`, a `COPY` or `--base-image`. Case 2 also gains the two refusals, `--dockerfile` and a
  build that names nothing, and checks that the build converts nothing.

## Merge order

Independent of firecracker-release (PR 7 of the same repository). A trial merge of the two conflicts in
`go.mod` and `go.sum` alone, and builds and passes its tests once resolved. Whichever merges second:

- keeps this item's kit pin (0bfc1cfd or later) and firecracker-release's `driver-release` tool line;
- says `warden` later than v0.7.0-dev.9, not "v0.7.0-dev.9 or later", in `docs/installation.md` ("From a
  release") and in the notes `release.yml` writes;
- in AGENTS.md's case 12, has the Ubuntu 24.04 build name a script with `--script`, and with `--image`
  the file `warden image prepare --driver firecracker` prints.

So the driver's first release needs a `warden` tag newer than v0.7.0-dev.9, as qemu's does.
