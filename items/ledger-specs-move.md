# The ledger format's specification moves to buildwarden-specs

## What and why

The program planned seam 4's move with the Go relay's retirement; old-drivers-removal leaves it out, and
this item follows it at once. Plan, "What follows": https://claude.ai/artifact/HbdetbXF6UQSqZcQMLNXRD.

## Decided by Jeff

- 2026-12-28 12:32 PT: "We'll need to do the update to the location of the ledger specs too so we should
  ensure we have a fast-follow item for that work if we're not including it here".
- 2026-12-28 12:35 PT (card, "Schedule both specification moves right after the old drivers are
  removed?"): "Only the ledger format". The driver contract stays where it is.

## For the designer

- buildwarden-specs' README reserves the directory names. RELAY-05 says a schema's `$id` never changes.
- What reads specs/ today: specs/*_test.go, tier 1's schema-doc check, the book's specs pages and the
  relay's parity run, which takes the schemas from its pinned buildwarden commit.
- specs/README.md and driver-contract/ stay in buildwarden, so specs/ does not go away.
