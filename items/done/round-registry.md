# round-registry

## What and why

The registry's files were checked by a pre-release of the driver-registry suite from
before the round. The suite is now `driver-registry/v0.1.0-dev.2` and its harness
`conformance/v0.3.0-dev.11`, both released from buildwarden-specs
`a19f3ca25d7d5d3fa65365b2c30ceefc7fe57bfd`. `conformance/README.md` names the new
release.

The suite's own code is the same in both releases: only its harness pin moved. So the
registry is held to the same nine checks as before, and no published file changes.

## Decided by Jeff

- 2027-01-01 (card, "Approve all, with the tags"): the tags of rows 6 and 7 of the
  program's tag table, the Hyper-V service's and the five drivers'. The brief has this
  item ask for them. They are not needed by this change, and not made by it.

## Decided without Jeff

- Left: the driver version `v1.0.0-dev.1` in `README.md`'s example of `registry add`, in
  an error message of `cmd/registry`, and in its tests. It is an example of a tag's
  form, not a pin, and the README's lists files that are in the registry.
- Left: the entries under `drivers/`. An entry is immutable, and those of `v1.0.0-dev.2`
  are added after this item merges, each from its driver's release.
- There is no other pin of the round here: the registry's own module has no dependency.
