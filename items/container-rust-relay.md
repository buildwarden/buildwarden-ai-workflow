# The container driver runs the Rust relay

## What and why

The driver's M6 adoption. Jeff, 2026-12-24: "So I do want it to be able to either
construct a container using the appropriate relay binary (i.e. not built from source during
its run) or use a named container."

## Decided by Jeff

- Stock drivers do not build the relay from source themselves.
- 2026-12-24: the brief, on a card ("Approve both"), at priority 4. With it: `relay_image`
  and `WARDEN_IMAGE` stay, `relay_image = "dev"` goes, and `relay_image` set together with
  `relay_source` stops the build.

## Decided without Jeff

- One rule for all three release keys: `relay_source`, `relay_shapes` or `relay_verify`
  set beside `relay_image` stops the build, not `relay_source` alone.
- A named image that the engine already has is used as it is, and pulled only when it is
  missing, as the runtimes' own `run` does. Today it is always pulled, so an image someone
  built locally and never pushed could not be used.
- The relay container loses every privilege it does not need (Decision 5).

## Tried (2026-12-24, linux amd64, a throwaway change to the driver)

- With docker 29.10 and podman 4.9 (rootful), the published binary (v0.1.0-dev.2) in the
  wrapped image, with the flags of Decision 5 and the resolvers read as in Decision 6,
  ran a whole build: HTTP, HTTPS, `apk add`, a refused private address and an artifact;
  `warden inspect` found all 40 signatures valid. The resolvers were 127.0.0.11 on docker
  and the network's own gateway on podman.
- podman's containers have `ip_unprivileged_port_start` at 1024; docker's have it at 0.
- Under podman a host's `HTTPS_PROXY` reaches the build container and broke `apk`
  (podman-proxy-env-in-build). It is not this item's.
- Not tried: finch, rootless podman and docker, arm64, Windows, `warden shell`.
