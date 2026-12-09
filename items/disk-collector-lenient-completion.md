# The disk collector reads the completion leniently

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

Observation N16: `collector/signals.go` `handleComplete` decodes the completion with no
check for unknown or duplicate members or trailing data, accepts a null body, members in
any case and 4294967296, and reads a missing `exit_code` as 0, success (COLLIN-23;
GLOBAL-10; a21). seam-specs r2 put it, with the divergences D1 to D4, D16 and N27 that
buildwarden-specs records, after the freeze or with the first alternative collector, and
componentization.md has collectors under "Later, not scheduled". Once the disk collector
reads strictly, COLLIN-23's MAY can narrow (a21). It is not `relay-exit-code-unreadable`,
the relay's side (N21).

## Decided by Jeff

- 2026-12-09: a post-program idea.
