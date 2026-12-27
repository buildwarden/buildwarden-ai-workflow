# The container driver is one file: it embeds warden-io

## What and why

The registry installs one executable per driver, so the container driver must build with nothing
beside it. It now embeds `warden-io` when it is built, and never compiles it or looks for it. Built
without it, the driver says so and names the fix. This follows kit-lookups-outside-warden-tree and
its qemu driver.
Brief: https://claude.ai/artifact/PGjjeRVVgfHdGNNJbWibGL.

## Decided by Jeff

- 2026-12-26 (card): the brief. The two helper images stay images: a release names them by digest,
  and a development build still makes them from the driver's source.
- 2026-12-27 (card, design review): approved: the driver embeds its guest files and refuses to run
  without them.

## Decided without Jeff

- **A development driver does not run alone.** That follows from the brief: it still compiles the
  holder's program in its source tree. The brief's check therefore uses a driver built with its helper
  images named, as a release's is. No release of this driver exists yet (`container-release`).
- The same layout, build tag, error words and `make build`, `assets` and `test-assets` as qemu. A
  driver without the file also refuses its probe and `doctor`, before it asks the runtime anything.
- The helper images are readied before the relay's. A development driver outside its tree used to
  fail at `warden-io`, before any download; it now fails at the holder, and still before any.
- The static tier's test builds its driver with a stand-in for the file, or it would check only the
  refusal.
- CI runs the brief's check with Docker: a smoke build with the driver alone in a directory.
- qemu's test that no file names a lookup of the kit's is not copied: this driver never used them.
- The kit pin moves to 529d25b2, buildwarden's trunk with the item this follows.

Size: 12.8 MB before, 19.2 MB after on linux/amd64.

## Native cases

`container-any` owes its cases in the repository's AGENTS.md, as the code that every build runs
changed: `driver list` and `doctor`, a default build, the relay's cases, the interruptions and `make
driver-conformance`. It gains the one-file cases, written there with their commands:

1. The brief's check: the driver alone in an empty directory, its helper images named, no `go` on
   `PATH`: `doctor` ends with `ok` and a build passes with `warden inspect`.
2. The same build with a junk `warden-io` beside the driver passes.
3. `dist/`'s development driver copied alone is refused, naming the holder and the source tree.
4. A plain `go build` driver is refused by `doctor` and by a build, and no container is made.

`macos-any` is added by the repository's profile: `make build` and `make test`.
