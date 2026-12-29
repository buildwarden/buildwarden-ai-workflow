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
- 2026-12-29 13:42 PT (card, the finished design): "Approve".

## Decided without Jeff

The design's Decisions 2 to 9, 11 and 12. Those he may want to know of:

- No tag between the merges: `warden` and the relay pin a commit of the specs repository until he tags the
  ten directories. `warden`'s pin check refuses a commit on any pull request today; it will accept
  one to a program trunk, never to `main`.
- RELAY-05 keeps its number in its new home, because other documents cite it.
- The moved documents get no numbered requirements and no conformance suite here. Saved as `ledger-format-suite`.
- The book's ledger pages are not kept as copies; their addresses forward to buildwarden-specs.
- A relay release will list each of the ten among the specifications it implements.
- `warden` and the relay each keep their ten pins in one file, written by one command. A check refuses a file
  that lacks one, or that names two different commits.
- The ledger's documents name one another by directory and major version only, so a change to one directory
  makes a new version of that directory alone.
- The checks of the ledger's documents are a small module of their own in buildwarden-specs, never tagged.
- The ten tags of a round are pushed by one command, one push for each tag, because GitHub starts no release run
  for a push of more than three.

## Merge order

1. buildwarden/buildwarden-specs, with a merge commit. 2. buildwarden/buildwarden-relay. 3. buildwarden/buildwarden.

## Known

- No working draft of the ledger format exists (checked at 00d6deb7): nothing is left to finalize for
  program-land's "no ledger working draft still marked unreleased".
- There may be two rounds of ten tags. The relay's next release needs `v0.1.0-dev.1` of each, if it comes before
  the program lands; the landing needs `v0.1.0` of each, after buildwarden-specs is on `main` and before
  buildwarden is. Both pins move to the tags each time. The command is in the design, "The tags".
