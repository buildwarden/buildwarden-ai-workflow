# The pins move to collector-outputs v0.2.0-dev.1

## What and why

Split from `ledgerfirst-handler-order` on 2026-12-10 (its q1), as a fix. That item narrows
COLLOUT-26 in buildwarden-specs; this one moves the two consumers' pins to its pre-release,
so that M2's relay-core runs a `ledgerFirst` that does not fail a conforming relay.

It is built once `ledgerfirst-handler-order` has merged and Jeff has pushed
`collector-outputs/v0.2.0-dev.1` on buildwarden-specs' program trunk: buildwarden by
`make pin-specs`, buildwarden-relay by its `conformance/collector-outputs` module. Nothing
else changes.

## Decided by Jeff

- 2026-12-10: the pin moves are their own item, after `ledgerfirst-handler-order`, and
  block `m2-relay-core`.
- 2026-12-10: the tag is his to push, on the program trunk, after the specs PR has merged.
