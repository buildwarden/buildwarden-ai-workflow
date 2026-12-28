# The separate firecracker driver's release attaches the source it offers

## What and why

A release links the source of the GPL programs it carries and offers it for three years, so whoever pushed
the tag had to keep a copy. The release workflow already downloads and checks that source; it now attaches it.

## Decided by Jeff

- 2026-12-28, to the coordinator's proposal that the workflow attach the sources to each GitHub release as an
  archive, so that there is nothing for him to run or store, for the container, QEMU and Firecracker drivers and
  the container release already out: "I think that makes sense."

## Decided without Jeff

- One file, `warden-driver-firecracker-sources.tar`, uncompressed, as what it holds is compressed already.
