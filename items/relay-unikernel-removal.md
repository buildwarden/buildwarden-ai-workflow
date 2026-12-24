# The Hermit unikernel leaves the relay

## What and why

No driver would use the unikernel once the minimal Linux VM is there.

## Decided by Jeff

- 2026-12-23: retire it once the new appliance has merged; he archives the forks
  after that.

## Decided without Jeff

- `rust-version` and `incompatible_msrv` go with Hermit's nightly: the nine
  denied lints become eight (design, Decision 3).
- relay-core's feature-gate scan goes, the pinned stable rejecting a feature
  gate itself; the init's stays (Decision 4).
- The `clippy::msrv` scan row stays, as a suppression still (Decision 5).
- `spike/` stays unchanged, the M0 record (Decision 9).
- CI's weekly schedule stays; only the `pins-online` job goes (Decision 10).
