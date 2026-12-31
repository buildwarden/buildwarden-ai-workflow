# land-ready

## What and why

The program branch is about to be tagged once more and then landed on `main` (`program-land.design.md`). `main`'s
rules refuse the pre-releases that brings, and `warden` has no Windows file. This makes both repositories ready
before the round, so that the landing touches no tagged directory of the specifications.

- **buildwarden.** `check-pins.sh`, and so the `pin` job of a pull request to `main` and its weekly run, accepts a
  release, a `-dev.N` or an `-rc.N`; still no commit and no `replace` line there. `make pin-specs SPECS=newest` works
  on `main`. `driver-release check-tag` accepts a pre-release on the program branch or on `main`. A release has
  `buildwarden_<version>_windows_amd64.zip` with `warden.exe`, and the installation page says how to use it.
- **buildwarden-specs.** `conformance/`, the ledger's index, `speccheck`, `ledgercheck` and the README say
  "pre-release branch", which is `main` until 1.0.0 and a program's branch, where they said "program trunk". The
  checks accept and refuse what they did; only their messages change. `make check` passes on this branch by the
  rules `main` will have (`PROGRAM=1 INTO=main`).

Left to the landing pull requests, as the design's table says: `ci.yml`, `release.yml` and the Makefile of the
specifications, and every clause of buildwarden that names the program branch.

## Decided without Jeff

- **`check-pins.sh` still takes a commit pin on a pull request to the program branch**, and there alone. The
  program branch is pinned at commits until `round-warden` moves them, so refusing now would fail this item's own CI.
- **`check-tag` passes when one of the two branches has the commit, even if the clone lacks the other.** The
  program's branch is deleted some day, and a driver's older kit pin must then still release from `main`. A tag that
  is on neither is refused, and a missing branch is named.
- **The ledger's working drafts stay off `main`.** The text tied them to this program; it now says a program's
  branch. The status block's "until the program lands" became "until it is finalized".
- **The program's name leaves the tests' made-up repositories too** (`program/next`), so that landing has nothing
  to change in `conformance/`. The changelogs' older entries stay, as history.
- **The installation page's Windows part is here**, since the file is; its version line and one-liner are
  `round-proof`'s, as the design's items say.
- **Two tests changed what they expect**, as decision 3 does: a pre-release pinned on `main` is accepted, and
  `SPECS=newest` runs there. What they protected, that `main` pins nothing that can move, is held by the tests that
  refuse a commit, a `replace` line and any other suffix.

## Decided by Jeff

- 2026-12-30 22:25 PT (card, "Approve the release rules that let main take pre-releases until 1.0.0?"): "Approve".

## Merge order

Either first: neither pull request needs the other. The specifications' first, since its tags come first.
