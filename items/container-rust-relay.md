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
- Build: a named image that cannot be pulled, or whose entry point cannot be run, is
  reported with the setting to check. Without that, warden called either a bug in the driver.
- Build: the example in the "not an image reference" fix is `registry.example/relay:v1`; it
  was the Go relay's image, which is no longer supported.
- Build: the driver's tests of `clean` get a temporary directory of their own. They swept the
  machine's, and removed the work directory of a real build running beside them.
- Build: buildwarden's page also says "bundled drivers" where it describes, under
  `system_ca_bundle`, the relay that keeps its own trust roots.
- Build: the relay's image is named by the whole SHA-256 (review, f1). The holder's and the
  sidecar's keep 16 digits: their content is the driver's own source, not a configured one.
- finch exits 1, not 126 or 127, when an image's entry point cannot be run, so that failure
  is read there from the OCI runtime's own words in its standard error.
- The native cases remove only the relay's downloads and image before case 1, not warden's
  whole cache, which also holds the VM drivers' prepared images.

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

## Built (2026-12-24, linux amd64, docker 29.10 and podman 4.9, both rootful)

- On both: a default build twice (the second downloads and builds nothing), a local binary, a
  release directory with `relay_verify = "manifest"`, a named image, and every refusal. The
  driver contract's suite passes on both, `shell` and `exited` skipped as in CI.
- `make build-link` passes on both but for cases this sandbox cannot run: 1 and 1s fetch
  example.com, which it blocks, and three faults need IPv6, which its kernel lacks.
  CI runs them all with docker, none skipped, and passes.
- Not tried: finch, rootless podman and docker, arm64, Windows.

## Merge order

1. buildwarden-driver-container: the driver.
2. buildwarden: its configuration page, which links the driver's guide.
