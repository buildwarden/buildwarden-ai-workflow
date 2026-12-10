# COLLOUT-26 asks for an order nobody needs, and ledgerFirst misreads it

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word. Scoped with Jeff on 2026-12-10, as a fix.

COLLOUT-26 requires `PUT /v1/ledger` before every other output of the session, the
environment included, which the relay sends at the same moment. `collector-outputs/cases/relay_cases.go`
`ledgerFirst` compares `r.Begin`, which `conformance/collector/collector.go` `begin` numbers
when a request's handler starts. Over the claim tunnel (one HTTP/2 connection) Go's server
starts one handler goroutine per stream, so handler-entry order is not send order, and the
case fails a conforming relay now and then: "PUT /v1/environment (event 1) began before
PUT /v1/ledger (event 3)" (buildwarden PR #125's relay job, run 43968407619, 2026-11-16);
recorded locally at about 1 in 220 sessions idle and 5 to 10 percent under load, on
relay-host, relay-vm and relay-container. TEST-04 allows no retry. An `Expect: 100-continue`
on the ledger request was measured and does not help.

The fix narrows the requirement instead of measuring the order more precisely:

1. buildwarden-specs, `collector-outputs` only. COLLOUT-26: the relay opens
   `PUT /v1/ledger` before it sends any output of the build (an artifact, a capture, the
   console); "exactly one ledger request in a session" stays. `ledgerFirst` compares the
   ledger against those outputs only, no longer against `PUT /v1/environment`. A new
   version at the head of its `CHANGELOG.md` and in the README's index, by the repository's
   versioning rule (the PR says which, v0.1.1 or v0.2.0, and why). No harness change, so no
   harness release.
2. Jeff pushes the pre-release tag on the program trunk once that PR has merged
   (`collector-outputs/<version>-dev.1`): `LOOP.md` gives a development tag to him alone.
3. buildwarden (`make pin-specs`) and buildwarden-relay (`conformance/collector-outputs`)
   move their pins to it: since q1, in the item `ledgerfirst-pins`, not here.

In the same change, rerun under load once: a "connection refused" from the build
environment was seen once each under four busy-loop processes (COLLOUT-25, -27), never in
CI or idle; file a finding only if it recurs.

Left alone: COLLOUT-27 and COLLOUT-29; the harness's collector, where `Begin` stays
numbered at handler start, and the other cases that read it; the disk collector and both
relays, which need no code change.

## Decided by Jeff

- 2026-12-09: inside the program, ahead of M2, which runs relay-core through collector-outputs:
  it blocks `m2-relay-core`.
- 2026-12-10: a fix. It is enough that the ledger is open before anything the build
  produces: no output or artifact is posted before the ledger is opened, which holds in
  any case, since the relay is not responsive to the build environment until the ledger
  stream is opened as a part of collector initialization. The ledger-before-environment
  order is not kept as a requirement; the environment is COLLOUT-27's.
- 2026-12-10: so the requirement is narrowed, and the harness is not given a wire-order
  numbering of arrivals (the approach first proposed, turned down with the order itself).
- 2026-12-10: released as a pre-release on the program trunk, not from `main`, so that M2
  does not wait on a `main` merge; the real release follows when the trunk lands.
- 2026-12-10: priority 3.
- 2026-12-10 (q1): split it. This item keeps buildwarden-specs only; the pin moves of
  buildwarden and buildwarden-relay (step 3 above) are the item `ledgerfirst-pins`, after
  this one, built once Jeff has pushed `collector-outputs/v0.2.0-dev.1` on the program trunk.
- 2026-12-10: the new wording of COLLOUT-26, its last sentence included ("it may be sent
  before the ledger request is opened"), is what he meant; shown to him in the sitting,
  since buildwarden-specs has no profile and the loop raised no design review. Publish it.

## Decided without Jeff

- The version is `v0.2.0`, not `v0.1.1`: the repository's rule gives a program trunk's
  change the next minor after the directory's newest release (`make check-release
  PROGRAM=1` refuses any other), so the pre-release is `collector-outputs/v0.2.0-dev.1`.
- `collector-outputs/go.mod` now requires the harness at `conformance v0.3.0-dev.2`, not
  `v0.1.0`: the same check asks it of a specification changed on the program trunk, and
  the trunk's own harness change (buildwarden-specs#14) moved it on from `-dev.1`. This
  item does not change the harness, but the pins that move to this pre-release run the
  suite on that one, so `conformance/v0.3.0-dev.2` has to be tagged on the trunk too
  (it was not yet on 2026-12-10).
- The README's index names the version as "`v0.2.0` is next" beside the `v0.1.0` link:
  the column is the newest release, and `v0.2.0` has none yet.
- The order comparison is a function of its own, `beforeLedger`, with a unit test: the
  case itself can only be run against relays that do send the ledger first.
- The rerun under load recurred (2 of 30 runs; `evidence/ledgerfirst-handler-order/`),
  with no failure on the ledger's order. It is filed as the idea
  `conformance-build-connection-refused-under-load`, not fixed here.
- Left as they are, and filed as the idea `ledger-first-wording-leftovers`:
  `collector-inputs`' Ordering prose and a comment in the harness's relay, which still
  say the ledger request comes first (the brief: `collector-outputs` only, no harness
  change).
