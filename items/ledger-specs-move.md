# The ledger format's specification moves to buildwarden-specs

## What and why

The ledger format, its schemas and their rule (RELAY-05) are the last specification but the driver contract still
in buildwarden/buildwarden, so someone writing a relay or a ledger reader has to look in two places. They move to
buildwarden-specs, and `warden` and the relay each pin a version. Neither the format nor a schema changes, and a
ledger written before is still read and verified. This follows old-drivers-removal, which deleted the old,
pre-componentization copies of the drivers; the separate drivers, each in its own repository, name none of the
moved files and are not touched. Plan, "What follows": https://claude.ai/artifact/HbdetbXF6UQSqZcQMLNXRD.

## Decided by Jeff

- 2026-12-28 12:32 PT: "We'll need to do the update to the location of the ledger specs too so we should
  ensure we have a fast-follow item for that work if we're not including it here".
- 2026-12-28 12:35 PT (card, "Schedule both specification moves right after the old drivers are
  removed?"): "Only the ledger format". The driver contract stays where it is.
- 2026-12-29 10:23 PT (card, "Move the ledger format to buildwarden-specs as one directory or ten?"): "Ten
  directories, each versioned", over the recommended single directory. The first release takes ten tags.

## Decided without Jeff

The design's Decisions 2 to 9. Those he may want to know of:

- No tag between the merges: `warden` and the relay pin a commit of the specs repository until he tags the
  ledger specification. `warden`'s pin check refuses a commit on any pull request today; it will accept
  one to a program trunk, never to `main`.
- RELAY-05 keeps its number in its new home, because other documents cite it.
- The moved documents get no numbered requirements and no conformance suite here. Saved as `ledger-format-suite`.
- The book's ledger pages are not kept as copies; their addresses forward to buildwarden-specs.
- A relay release will list the ledger specification among those it implements.

## Merge order

1. buildwarden/buildwarden-specs, with a merge commit. 2. buildwarden/buildwarden-relay. 3. buildwarden/buildwarden.

## Known

- No working draft of the ledger format exists (checked at 00d6deb7): nothing is left to finalize for
  program-land's "no ledger working draft still marked unreleased".
- program-land and the relay's next release each need the ledger specification tagged, and both pins moved to
  the tag, first.
