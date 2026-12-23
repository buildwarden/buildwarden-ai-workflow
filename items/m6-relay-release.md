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
- 2026-12-22 (q1): the seven specification tags are pushed, at buildwarden-specs
  `64daf42`: the pins move to them.
- 2026-12-22: the design as written, in his final review: the version from the tag, the
  tested file is the published file, one publish job that runs no repository code, and
  the dry run on a pull request labelled `release`. The tag rulesets stay as they are.

## Decided without Jeff

- A third command, `cargo xtask release check-tag <tag>`: the design gives the tag's
  checks but not where they live, and asks for their unit tests. Only the workflow uses it.
- `cargo xtask release check` also takes an https base location: the design checks the
  published release by its URL after the first tag.
- A `-dev.N` or `-rc.N` tag must be on the program trunk itself; `N` starts at 1, as in
  buildwarden-specs.
- `RELAY_VERSION` is letters, digits and `.-+_`. Set but empty, it is refused rather than
  taken as `dev`, so a broken workflow expression cannot release an unnamed version.
- `release manifest` accepts fewer than the three binaries, for an operator's build of one
  platform. The workflow itself requires all three.
- `conformance build` also starts the staged relay and checks the version in its start
  line, so a release's version is checked on the bytes that are published.
- A draft that a failed publish left behind is deleted and made again. A published release
  is refused, as designed.
- The local OCI image's version label follows `RELAY_VERSION` too. It is never pushed.
- Tried, as the design asks: every suite passes in host mode on GitHub's `macos-15`
  runner with the README's `lo0` aliases and `pf` redirect, unprivileged. GitHub was short
  of those runners that day: five attempts got none within 15 minutes, the sixth passed.
- `INTERIM` is emptied, not deleted. Its comment in the relay asked for the list, its
  allowance and their tests to go when the pins reach tags; Decision 6 keeps an interim
  pin usable off a tag. Empty, it refuses every commit and `replace` line; a later item
  lists its commit in one line. The tests give the check a list of their own.
- The unikernel's start line gives `relay_core::VERSION` too, and `cargo xtask unikernel
  build` refuses a malformed `RELAY_VERSION` as the native build does. CI and
  qualification set none, so theirs says `dev`. No release carries the unikernel.
