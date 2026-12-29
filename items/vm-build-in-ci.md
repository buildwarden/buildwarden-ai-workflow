# The Firecracker driver's CI boots real VMs with a pinned warden

## What and why

buildwarden's `firecracker.yml` is the only CI that boots a VM for a build, and old-drivers-removal deletes it.
The job moves to the driver's own repository, where a change to the driver runs it.

## Decided by Jeff

- 2026-12-28 16:13 PT: "We should file a follow-up item to add the CI job to the firecracker driver's testing which
  can use a pinned version of warden".

## Decided without Jeff

- Filed as a fix, as his sentence says what to build and the job exists already.
