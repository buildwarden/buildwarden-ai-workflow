# Simplify the relay: no unikernel, no host mode, one crate

## What and why

No driver will use the unikernel once the minimal Linux VM is there, and host
mode was only for vz, which moves to that VM too. Both, and the crate split
that let the unikernel share the relay's logic, go in one change. This item
replaces `relay-unikernel-removal` and the idea `relay-host-mode-removal`.

## Decided by Jeff

- 2026-12-23: retire the unikernel once the new appliance has merged; he
  archives the forks after that.
- 2026-12-24: remove host mode fully, since it exists only for vz.
- 2026-12-24: one change, not two items: "Simplify Relay to remove unnecessary
  unikernel/host-mode support", and one crate if that simplifies the code.
- 2026-12-24: the brief, approved on a card.
- 2026-12-24: the Go relay goes entirely in the migration, so what is left of
  host mode to remove is in the specifications and the test harness.
- Design review, 2026-12-25 (card): "Approve" (seam, security, surface; the release check's start of the binary outside the sandbox included).

## Decided without Jeff

- The crate keeps a small library beside its `main.rs`, for the keytool test in
  xtask (design, Decision 2).
- One lint table for every member, at `forbid` (Decision 5).
- `rust-version`, `incompatible_msrv` and the relay's feature-gate scan go with
  Hermit's nightly; the `clippy::msrv` scan row stays (Decision 9).
- The release check starts the binary in container mode on `lo` (Decision 11).
- `spike/` stays unchanged, the M0 record (Decision 13); CI's weekly schedule
  stays, and only its `pins-online` job goes.
- Checked against `relay-shape-linux-vm` as merged: the sandbox stays in the
  release attachment for the image's boots, and only the binary's start
  leaves it, so that start runs with the check's privileges, root in the
  `verify` job (Decision 11, Security).
- The release attachment's host-named methods, field and case are renamed
  for what they start (Decision 14).

## For the designer

- The design was written on 2026-12-24, before `relay-shape-linux-vm` merged.
  Check it against that item's changes to `relay-release-forms`, the harness's
  release launcher and the release workflow, then complete the step.
- `evidence/relay-simplify/trial-one-crate.diff` is the trial merge: it compiled,
  167 tests passed, with the nine lints and `unsafe_code` at `forbid`. No
  conformance suite was run on it.
