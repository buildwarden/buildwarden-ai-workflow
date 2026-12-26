# The driver registry design and its specification on the program trunks

## What and why

The approved driver registry design (`docs/design/driver-registry.md`,
buildwarden/buildwarden) and the `driver-registry` specification
(buildwarden/buildwarden-specs) were on `main` only, so work on the program
trunks could neither read them nor build on them. This merges `main` into the
program trunk of each. The kit's side also brings `github.com/klauspost/compress`
1.20.2, a routine update.

## Decided by Jeff

- The brief, approved on a card on 2026-12-26: a merge of `main` and nothing else.

## Decided without Jeff

- The specs' `Makefile` conflicted as well as the README the trial merge
  showed: both add to the list of specifications. The trunk's ten stay and
  `driver-registry` is added, so the counts in the two files say eleven.
- The README's count of the suites that share the harness is dropped, as
  `main` dropped it: `driver-registry` has no suite.
- `driver-registry/go.mod` requires the harness at `v0.3.0-dev.9`, not `main`'s
  `v0.2.1`, with the `go.mod` and `go.sum` `make tidy` writes for it. Every
  specification on this trunk names that version, and `make check` refuses
  another. It is the only change to the specification's directory; the
  document, its schemas and its version are `main`'s.
