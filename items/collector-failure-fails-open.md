# A collector failure on build-script, bootstrap or cwd reaches the build as 404 (fails open)

## What and why

The brief is in the item's file. Brief: https://claude.ai/artifact/7UV81DhQPU3AwRGixy395x. The findings behind it: https://claude.ai/artifact/QE95yAgHyGMjryAAXMZgRD.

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
- 2026-12-27: the claim does not succeed until the relay has the bootstrap settings, so that it
  can answer with an error when the fetch fails (his idea). It fails closed.
- 2026-12-27: approved the brief as written, to start after the program lands.

## What the design starts from

Read at the `program/componentization` heads of 2026-12-27; check again.

- The Rust relay: `crates/relay/src/proxy/reserved.rs`, `serve_input` (404 for any failed fetch);
  `crates/relay/src/start.rs` runs the claim, and already contacts the collector before its 200.
- BOOTCFG-1 has the relay fetch for each request, and BOOTCFG-3 requires the 404. CLAIM-44 lists
  what precedes the 200, CLAIM-50 the failed start. GUEST-25, GUEST-26 and GUEST-34 are the
  build's side; N24 records the divergence in both specifications.
- The collector client waits up to 5 minutes for an input; `relaycfg.Claim` gives up at 60 s.
- `relay-vm-bootcfg-second-fetch-unrecorded` concerns the same request: check it against the kept copy.
