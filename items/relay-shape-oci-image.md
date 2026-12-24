# Each relay release publishes the relay's container image

## What and why

The container driver will run a named relay image (container-rust-relay), but no release
publishes one that holds the Rust relay. Jeff, 2026-12-24: "We likely didn't include the
container build/publishing as a part of the VM image releases, but we certainly could as
we do have a container package in the github organization for the relay today and could
reuse it".

## Decided by Jeff

- 2026-12-24: the brief, on a card ("Approve both"), at priority 4, after the VM image's
  release work. He was told that `latest` stays the Go relay's until that is retired, that
  v0.1.0 to v0.6.0 are taken, and that he gives the relay repository write access to the
  package.

## For the designer

- buildwarden-relay's `image/Dockerfile` already makes the image, and its conformance has
  an `oci` target. CI never pushes it.
- The kit refuses a shape published as an image when `relay_verify` asks for a check,
  since the manifest states no digest for it.
- `release.yml`'s publish job is the only one that can write, and runs nothing of the
  repository. Pushing the image needs `packages: write`: keep it to that job.
- podman sets no `net.ipv4.ip_unprivileged_port_start`, so the non-root image cannot bind
  53, 80 and 443 there unless its launcher sets it (container-rust-relay, Decision 5).
