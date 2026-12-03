# A collector failure on build-script, bootstrap or cwd reaches the build as 404 (fails open)

## What and why

Started over in the new loop (Jeff, 2026-12-02). It replaces the converted item
`relay-collector-failure-fails-open`, dropped the same day with its old design and
its unanswered questions q2 to q8.

## Decided by Jeff

- 2026-12-02: scope it once M1 (`m1-relay-foundation`) and the rest of wave 2
  (`s2-truststore-endpoints`, `s3-build-link-contract`, `m2-relay-core`) have
  merged; when it is scoped, its `after` names them. (2026-12-03: S2 was folded into M5,
  so wave 2 is `s3-build-link-contract` and `m2-relay-core`.) Its problem is designed
  against the relay as it stands then, not against the Go relay's `relay/relay.go`.
- Prior art only: the old loop's design, `docs/design/relay-collector-failure-fails-open.md`
  on `feat/relay-collector-failure-fails-open` of buildwarden/buildwarden (2026-11-17,
  never reviewed), and the source of the finding, seam-specs r2 divergence N24.
