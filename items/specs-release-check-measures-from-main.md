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
