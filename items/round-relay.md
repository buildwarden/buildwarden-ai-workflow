# round-relay

## What and why

The relay pinned its specifications at old pre-releases, and the ledger's ten
documents at a commit, from which no release can be made. Every suite, the
ledger's ten, `bench` and the parity driver now name the tags of the `-dev`
round, and `INTERIM` is empty, so `v1.0.0-dev.2` can be tagged at this item's
merge commit. `parity/gorelay` keeps its warden pseudo-version, as the design
says. The relay's code does not change.

## Decided by Jeff

- q1: the round's 22 specification tags are pushed, from Windows, at
  buildwarden-specs `a19f3ca25d7d5d3fa65365b2c30ceefc7fe57bfd`. Their release
  runs are green, and the pins here name 20 of them: the harness, nine suites and
  the ledger's ten. The other two, `executor-initialize` and `driver-registry`,
  are not a relay's.
- 2026-12-31 16:35 PT (card, "Approve the relay's move to the new versions, and its tag v1.0.0-dev.2?"): "Approve both".

## Decided without Jeff

- `docs/running.md`'s example runs `ghcr.io/buildwarden/relay:v1.0.0-dev.2`, not
  `dev.1`: the tagged commit's guide names its own release, as it did at `dev.1`.
  The design does not name this line. The image exists once the tag's run ends.
- The pull request has the label `release`, which the design asks of the drivers'
  alone: the dry run makes the whole release at this head but the tag's checks and
  the publishing.
