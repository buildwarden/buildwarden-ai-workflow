# collector-outputs' ledgerFirst reads handler order as send order

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

A harness defect in buildwarden-specs, not a relay one. `collector-outputs/cases/relay_cases.go`
`ledgerFirst` compares `r.Begin`, which `conformance/collector/collector.go` `begin` numbers
when a request's handler starts. Over the claim tunnel (one HTTP/2 connection) the relay
writes the ledger's HEADERS first and meets COLLOUT-26, but Go's HTTP/2 server starts one
handler goroutine per stream, so handler-entry order is not send order. It fails now and
then: "PUT /v1/environment (event 1) began before PUT /v1/ledger (event 3)" (PR #125's relay
job, run 43968407619, 2026-11-16); locally about 1 in 220 sessions idle and 5 to 10 percent
under load, on relay-host, relay-vm and relay-container. TEST-04 allows no retry. An
`Expect: 100-continue` on the ledger request was measured and does not help.

The fix: number tunnel requests by the order their HEADERS frames arrive, or stop reading
handler-entry order across the streams of one connection as send order. Release it as
collector-outputs v0.1.1, with the conformance patch it needs, then move the pins:
buildwarden by `make pin-specs`, and buildwarden-relay's M1 pins. In the same change, rerun
under load once: a "connection refused" from the build environment was seen once each
under four busy-loop processes (COLLOUT-25, -27), never in CI or idle; file a finding only
if it recurs.

## Decided by Jeff

- 2026-12-09: inside the program, ahead of M2, which runs relay-core through collector-outputs:
  it blocks `m2-relay-core`.
