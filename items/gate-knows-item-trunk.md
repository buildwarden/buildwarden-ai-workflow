# gate-knows-item-trunk

## What and why

The build mark ran a profile's gate commands with only `GOOS` added, so a
gate could not know the trunk its item targets: buildwarden's `make lint`
measured tier 1 from `origin/main` while CI measures from the pull request's
base. On a program trunk the two differ, and a build pass was recorded that
CI's tier1 refused (k2-vz-binary), costing a review and a build round. Now
`wf` sets the work entry's trunk in the environment of every gate command,
and buildwarden's Makefile takes it as tier 1's default base when it is set.
What it saves: that repeated round on every item on a program trunk that
touches a seam path.

## Decided by Jeff

- The fix in two parts (2026-12-11): the loop adds the item's trunk to each
  gate command's environment, as it adds `GOOS`, saying only which trunk;
  buildwarden's Makefile takes it as tier 1's default base when set,
  `origin/main` otherwise.

## Decided without Jeff

- The variable is `WF_TRUNK`, and its value is the trunk's name as
  `config.yaml` has it (`program/componentization`), not a ref: the Makefile
  prefixes `origin/`. The brief names neither.
- A gate's name in a failed mark carries `WF_TRUNK=<trunk>` before its words,
  as it carries `GOOS`, so the line can be run as it is printed.
- `WF_TRUNK` only changes the default: an explicit `TIER1_BASE` still wins.
- The build agent's procedure runs the gates with `WF_TRUNK=<trunk>` too, so
  the builder sees what the mark will.

## Merge order

Either first: each part is harmless without the other.
