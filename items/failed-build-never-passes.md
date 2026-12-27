# A failed build is never reported as success

## What and why

The brief is in the item's file. It replaces three saved items, dropped the same day; their
files are in this branch's history: `containerfile-run-chain-failure-ignored`,
`relay-exit-code-unreadable` and `disk-collector-lenient-completion`.
Brief: https://claude.ai/artifact/7UV81DhQPU3AwRGixy395x. The findings behind it: https://claude.ai/artifact/QE95yAgHyGMjryAAXMZgRD.

## Decided by Jeff

- 2026-12-27: approved the brief as written, to start after the program lands.
- 2026-12-27: this comes first in the wave, and the exit code gaps go with the RUN fix.
- 2026-12-27: RUN matches Docker exactly, with no `set -e` inside a step.

## What the design starts from

Read at the `program/componentization` heads of 2026-12-27; check again.

- RUN: `driver/script/translate.go` in buildwarden puts every step in one `set -e` script. A
  one-line prototype (2026-12-24) writing each RUN as `/bin/sh -c '<quoted>'` matched real
  `docker build` on Debian and Alpine but for a backslash line break inside single quotes,
  which today's translator also gets wrong. The `cmd/warden` end-to-end tests use
  `RUN # stub: ...`, which the stub relay reads by line, so that fixture changes.
- Unreadable code: GUEST-22 leaves it undefined and makes a missing or empty code 0. The Rust
  relay (`crates/relay/src/guest.rs`, `exit_code`) follows it: unreadable is a failure, missing is 0.
- Collector: `collector/signals.go`, `handleComplete`. `null`, `{}` and `{"exit_code":null}`
  were each recorded as success. It also takes unknown and duplicate members, trailing data and
  4294967296 (observation N16). COLLIN-23's MAY can narrow once it reads strictly.
- Exit status: `reportBuild` in `cmd/warden/buildseq.go`, then `os.Exit` in `main.go`. Code 256
  printed "build FAILED (exit code 256)" and exited 0. `warden shell` passes its code on too.
