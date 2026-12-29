# The Firecracker driver's CI boots real VMs with a pinned warden

## What and why

buildwarden's `firecracker.yml` is the only CI that boots a VM for a build, and old-drivers-removal deletes it.
The job moves to the driver's own repository, where a change to the driver runs it.

## Decided by Jeff

- 2026-12-28 16:13 PT: "We should file a follow-up item to add the CI job to the firecracker driver's testing which
  can use a pinned version of warden".
- 2026-12-28 19:43 PT (card): "Approve", the job is required for every merge there.

## Decided without Jeff

- Filed as a fix, as his sentence says what to build and the job exists already.
- The job `vm-build` runs the driver the `build` job made, passed on as an artifact, so that the kernel is compiled
  once. Every command names that file (`--driver <path>`), which leaves warden no other driver to pick, and the
  first build's `driver.json` is checked to hold its digest.
- warden v0.7.0-dev.10 and Firecracker v1.17.0 are pinned by version and by digest in the workflow. The old job
  checked Firecracker against a checksum downloaded beside it.
- It is in `ci-ok`, the one check the rulesets require, so a driver that cannot build in a VM cannot merge. It ran
  steadily in buildwarden (94 of its last 100 runs passed) and adds a bit over a minute after `build`. The cost: an outage of
  GitHub's releases, Ubuntu's image server or example.com holds a merge until the job is run again.
- It has no path filter: like every job of `ci.yml`, it runs on every pull request and every push to a trunk.
- The old job's check that nothing is left could not fail inside its loop (`! pgrep` does not stop a shell under
  `set -e`), and looked only in the cache, where a direct-boot build puts nothing. This one also looks in `/tmp`,
  fails each time, and first sees a running build's directory there.
