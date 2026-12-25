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
- q1, 2026-12-25 (card): keep the weekly check that the appliance kernel's source can be
  downloaded (`check-pins --online`), without its Hermit parts.

## Decided without Jeff

- The crate keeps a small library beside its `main.rs`, for the keytool test in
  xtask (design, Decision 2).
- One lint table for every member, at `forbid` (Decision 5).
- `rust-version`, `incompatible_msrv` and the relay's feature-gate scan go with
  Hermit's nightly; the `clippy::msrv` scan row stays (Decision 9).
- The release check starts the binary in container mode on `lo` (Decision 11).
- `spike/` stays unchanged, the M0 record (Decision 13).
- Checked against `relay-shape-linux-vm` as merged: the sandbox stays in the
  release attachment for the image's boots, and only the binary's start
  leaves it, so that start runs with the check's privileges, root in the
  `verify` job (Decision 11, Security).
- The release attachment's host-named methods, field and case are renamed
  for what they start (Decision 14).

Taken while building:

- The harness's own test of its host-mode start uses the test binary as the
  relay, since the fixture release has no host mode any more; the harness
  keeps the mode (Decision 12). `Declared.Launches` goes: every host can start
  its own platform's binary. FORM-36 lost its host wording too.
- The socket scan also names `nix::sys::socket`, `netlink_sys` and
  `std::os::*::net`: in one crate every file can name what only the entry
  crate depended on (Decision 4, f1). The last is new: relay-core could name it.
- The commits come in another order than the design's: the pins with the
  unikernel, the lint table before the merge into one crate.
- `check-pins` requires the held lints at `forbid`; `deny` no longer passes.
- `NETWORKING`, the directory that may open a socket, is `crates/relay/src/unix`.
- `args` and `claim` share one `Mode`. Off Linux the library allows dead code,
  since the binary there only refuses to run.
- A chunked body's end is a type of its own (`http::End`), and some `map_or`
  calls changed: lints that apply now that the crate's modules are private and
  `rust-version` is gone. No behaviour changed.
- `bench` compares the forms in one table: there is one TCP/IP stack left.

## Merge order

1. buildwarden-specs#30.
2. Jeff's tags on its merge: `conformance/v0.3.0-dev.8`,
   `relay-release-forms/v0.1.0-dev.6`, `relay-shape-linux-vm/v0.1.0-dev.3`.
3. buildwarden-relay#31, kept a draft (not published) until it is pinned to the tags: both suites' `go.mod`
   without the `replace`, `INTERIM` empty, `conformance/README.md`'s table.

`trailing-download-timeout` changed the harness on the trunk under the same
untagged `conformance/v0.3.0-dev.8`. One tag on the merge of #30 carries both;
if dev.8 is tagged before that, #30 moves to dev.9 first (`make check` says so).
Until the tags, #31 pins the branch's commit `6dcb22fa23a4`, from before the
trunk was merged in: the two release suites are the same in both.

`relay-release-hyperv-disk` (relay#29) extends the same `check-pins --online`
to the stub's source. The command, its job and its loop over the pins keep the
trunk's shape here, so in a trial merge that code joins by itself and only the
text that describes it conflicts: whichever merges second takes the trunk in.

## For the designer

- The design was written on 2026-12-24, before `relay-shape-linux-vm` merged.
  Check it against that item's changes to `relay-release-forms`, the harness's
  release launcher and the release workflow, then complete the step.
- `evidence/relay-simplify/trial-one-crate.diff` is the trial merge: it compiled,
  167 tests passed, with the nine lints and `unsafe_code` at `forbid`. No
  conformance suite was run on it.
