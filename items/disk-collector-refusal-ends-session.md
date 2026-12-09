# A disk collector refusal ends the session

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

Observation N32: `collector/collector.go` answers a refused capture (401 from `auth`, 400
"invalid capture name") before reading its body, so the `Warden-Hash` trailer arrives on an
answered stream and x/net/http2 ends the claim tunnel (`relaycfg/tunnel.go`), with the open
ledger PUT and the session (COLLOUT-18, -25, -28). The harness collector was fixed to read
first (buildwarden-specs 45176fd); the disk collector was not. Today the Go relay's
unbounded capture names (N15) can trigger it; once the Rust relay bounds them (M2), 401
and other 400s still can.

## Decided by Jeff

- seam-specs r2: a new disk-collector item after the freeze, since it can end a session.
- 2026-12-09: a post-program idea.
