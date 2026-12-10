# The release check counts the trunk's harness work as every change's own

## What and why

Filed 2026-12-10 by the builder of `ledgerfirst-handler-order`, whose pull request
(buildwarden-specs#13) it turns red; scoped with Jeff the same day, as a fix.

buildwarden-specs' release check (`speccheck release`, `make check-release` with `PROGRAM`)
measures a program trunk's change from the merge base with `main`. The trunk's earlier
harness work therefore counts as changed by every pull request into it. Since
`conformance/v0.3.0-dev.1` was tagged at the trunk's head (efe65d0), the check asks each
changed specification's `go.mod` for the next pre-release, `v0.3.0-dev.2`, which does not
exist. Every pull request into the trunk that leaves the harness alone fails, and the
trunk's own head fails when the check is run on it (`relay-claim/go.mod` and
`relay-release-forms/go.mod`); its last CI run is green only because it predates the tag.

The fix: on a program trunk the harness counts as changed only when the tree's
`conformance/` differs from its newest pre-release tag of the head version. Unchanged, a
specification names that newest pre-release; changed, the next `-dev` tag, as now. The
check's tests cover both cases.

Left alone: `main`'s rules, the tag check (`speccheck tag`), and who pushes a tag.

## Decided by Jeff

- 2026-12-10: a fix, at priority 3; it blocks `ledgerfirst-handler-order`.
- 2026-12-10: the shape above (the harness is compared with its newest pre-release tag),
  not the smaller one of having CI measure a pull request from the trunk, which leaves a
  push to the trunk itself measured from `main`.
- 2026-12-10 (f1, accepted as built): a harness head with no pre-release tag is still
  measured from the merge base with `main`. Everything the trunk did to the harness is
  then unreleased, so it counts as changed and a specification names its first `-dev` tag.

## Decided without Jeff

- The brief gives the rule for a harness whose head has a pre-release tag. A head with
  none (the trunk just raised it, or it is released) has nothing tagged to compare with:
  it is still measured from the merge base with `main`, as before and as every
  specification is.
- The check lives under `conformance/`, so this change itself touches the harness: by the
  rule it keeps ("changed, the next `-dev` tag"), `relay-claim/go.mod`,
  `relay-release-forms/go.mod` and `go.work`'s replace line move from
  `conformance v0.3.0-dev.1` to `v0.3.0-dev.2`, the tag `wf tag-next` pushes at this
  merge. Run on the trunk's own tree (efe65d0), the fixed check passes.
