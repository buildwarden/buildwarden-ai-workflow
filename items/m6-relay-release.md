# M6: the relay's first release

## What and why

At M6 every driver moves from the Go relay to the Rust one, and none can yet: there is
no Rust relay to fetch. relay-release-forms (seam 8) says what a release is, and
buildwarden-relay has no workflow that makes one. This item adds it: a tag builds the
native binaries and their manifest, tests those exact files and publishes them.

## Decided by Jeff

- 2026-12-22: scope it now, first of wave 5.
- 2026-12-22: the stock drivers use the released relay and do not build it from source. A
  custom driver may build its own; it is simply not necessary.
- 2026-12-22: the brief as filed: no Windows binary, no images, no signing, no
  real-driver test before publishing; published by a tag, not by every merge.
- 2026-12-22: the design as written, in his final review: the version from the tag, the
  tested file is the published file, one publish job that runs no repository code, and
  the dry run on a pull request labelled `release`. The tag rulesets stay as they are.
